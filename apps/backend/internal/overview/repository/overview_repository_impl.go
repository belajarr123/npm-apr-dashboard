package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/opensearch-project/opensearch-go/v2/opensearchapi"

	"backend/internal/overview/model"
)

type overviewRepositoryImpl struct {
	client    *opensearch.Client
	timeRange time.Duration
}

func NewOverviewRepositoryImpl(client *opensearch.Client) OverviewRepository {
	return &overviewRepositoryImpl{
		client:    client,
		timeRange: 24 * time.Hour,
	}
}

func NewOverviewRepositoryWithTimeRange(client *opensearch.Client, timeRange time.Duration) OverviewRepository {
	return &overviewRepositoryImpl{
		client:    client,
		timeRange: timeRange,
	}
}

// crossEngineData menampung data mentah dari kedua engine.
//
// PERUBAHAN vs versi lama:
//   - dihapus: zeekTactics (tidak diperlukan setelah ThreatCategories hanya dari Suricata)
type crossEngineData struct {
	suricataAggs map[string]interface{}
	suricataHits []interface{}
	zeekAggs     map[string]interface{}

	// Enrichment bonus: community_id → zeek flow detail (untuk RecentThreats context)
	zeekFlowIndex map[string]map[string]interface{}

	// Enrichment bonus: source IP → alert count Suricata (untuk anotasi risk di TopTalkers)
	talkerAlertCount map[string]int64
}

func (r *overviewRepositoryImpl) GetOverviewData(ctx context.Context) (*model.Overview, error) {
	ced := &crossEngineData{
		zeekFlowIndex:    make(map[string]map[string]interface{}),
		talkerAlertCount: make(map[string]int64),
	}

	var err error

	// Step 1: Query Suricata → TotalThreats, Severity, Categories, Countries, RecentThreats
	ced.suricataAggs, ced.suricataHits, err = r.querySuricata(ctx)
	if err != nil {
		return nil, fmt.Errorf("s1-engine2 query error: %w", err)
	}

	// Step 2: Query Zeek → UniqueIPs, Protocol, Throughput, AvgResponseTime, TopTalkers
	ced.zeekAggs, err = r.queryZeek(ctx)
	if err != nil {
		return nil, fmt.Errorf("s1-engine1 query error: %w", err)
	}

	// Step 3: Enrichment bonus — Zeek flow detail via community_id untuk RecentThreats
	alertCommunityIDs := r.extractCommunityIDs(ced.suricataHits)
	if len(alertCommunityIDs) > 0 {
		ced.zeekFlowIndex, err = r.queryZeekByCommunityID(ctx, alertCommunityIDs)
		if err != nil {
			ced.zeekFlowIndex = make(map[string]map[string]interface{})
		}
	}

	// Step 4: Enrichment bonus — alert count Suricata per IP untuk anotasi risk TopTalkers
	topTalkerIPs := r.extractTopTalkerIPs(ced.zeekAggs)
	if len(topTalkerIPs) > 0 {
		ced.talkerAlertCount, err = r.queryAlertCountByIPs(ctx, topTalkerIPs)
		if err != nil {
			ced.talkerAlertCount = make(map[string]int64)
		}
	}

	// DIHAPUS: Step 5 extractZeekTactics — ThreatCategories sekarang murni Suricata

	return &model.Overview{
		LastUpdate:            time.Now().Format(time.RFC3339),
		Stats:                 r.extractStats(ced),
		Timeline:              r.extractTimeline(ced.suricataAggs, ced.zeekAggs),
		ThreatCategories:      r.extractCategories(ced.suricataAggs),   // Suricata ONLY
		RecentCriticalThreats: r.extractRecentThreats(ced),
		TopCountries:          r.extractCountries(ced.suricataAggs),    // Suricata ONLY
		ProtocolDistribution:  r.extractProtocols(ced.zeekAggs),        // Zeek ONLY
		TopTalkers:            r.extractTopTalkers(ced),
	}, nil
}

// ─────────────────────────────────────────────
// QUERY FUNCTIONS
// ─────────────────────────────────────────────

// querySuricata: query ndr-s1-engine2-* untuk data alert-centric.
//
// PERUBAHAN vs versi lama — agg yang DIHAPUS:
//   - "unique_ips"      (cardinality destination.ip) → dipindah ke Zeek
//   - "unique_src_ips"  (cardinality source.ip)      → dipindah ke Zeek
//   - "avg_duration"    (avg event.duration)          → dipindah ke Zeek
//   - "suricata_tactics"(terms threat.tactic.name)   → tidak digunakan lagi
//   - sub-agg "total_bytes" di top_countries          → tidak digunakan lagi
func (r *overviewRepositoryImpl) querySuricata(ctx context.Context) (map[string]interface{}, []interface{}, error) {
	query := map[string]interface{}{
		"size": 10,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-24h/h",
								"lte": "now/h",
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			// total_events: semua dokumen Suricata → untuk combined TotalEvents
			"total_events": map[string]interface{}{
				"value_count": map[string]interface{}{
					"field": "@timestamp",
				},
			},

			// total_threats: MURNI alert Suricata
			// Sesuai ulasan.txt: "Angka ini murni dari log peringatan (alerts) Suricata"
			"total_threats": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{"event.kind": "alert"},
				},
				"aggs": map[string]interface{}{
					"count": map[string]interface{}{
						"value_count": map[string]interface{}{
							"field": "rule.name", // ✓ ada di mapping engine2
						},
					},
				},
			},

			// Severity breakdown dari Suricata
			// Sesuai ulasan.txt: "Berdasarkan kategori severity yang ditentukan oleh rules Suricata"
			"critical_incidents": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"filter": []map[string]interface{}{
							{"term": map[string]interface{}{"event.kind": "alert"}},
							{"term": map[string]interface{}{"event.severity": 1}},
						},
					},
				},
			},
			"high_incidents": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"filter": []map[string]interface{}{
							{"term": map[string]interface{}{"event.kind": "alert"}},
							{"term": map[string]interface{}{"event.severity": 2}},
						},
					},
				},
			},
			"medium_incidents": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"filter": []map[string]interface{}{
							{"term": map[string]interface{}{"event.kind": "alert"}},
							{"term": map[string]interface{}{"event.severity": 3}},
						},
					},
				},
			},

			// timeline: alert count per jam dari Suricata
			// Sesuai ulasan.txt: "Grafik fluktuasi kapan alert Suricata muncul"
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": "1h",
					"min_doc_count":     0,
					"format":            "strict_date_optional_time",
				},
				"aggs": map[string]interface{}{
					"alert_count": map[string]interface{}{
						"filter": map[string]interface{}{
							"term": map[string]interface{}{"event.kind": "alert"},
						},
					},
				},
			},

			// threat_categories: rule.category Suricata SAJA
			// Sesuai ulasan.txt: "Berdasarkan signature group Suricata (Trojan, DoS, C2)"
			// TIDAK dicampur MITRE tactic dari Zeek
			"threat_categories": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{"event.kind": "alert"},
				},
				"aggs": map[string]interface{}{
					"buckets": map[string]interface{}{
						"terms": map[string]interface{}{
							"field":         "rule.category", // ✓ ada di mapping engine2
							"size":          10,
							"min_doc_count": 1,
						},
					},
				},
			},

			// top_countries: source.geo dari alert Suricata SAJA
			// Sesuai ulasan.txt: "Pemetaan IP sumber yang memicu alert Suricata ke lokasi geografis"
			// TIDAK dioverlay dengan Zeek traffic — tidak ada sub-agg total_bytes
			"top_countries": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{"event.kind": "alert"},
				},
				"aggs": map[string]interface{}{
					"buckets": map[string]interface{}{
						"terms": map[string]interface{}{
							"field":         "source.geo.country_iso_code", // ✓ ada di mapping engine2
							"size":          10,
							"min_doc_count": 1,
						},
					},
				},
			},
		},

		// hits untuk Recent Critical Threats
		"post_filter": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"exists": map[string]interface{}{"field": "rule.name"}},
					{"exists": map[string]interface{}{"field": "source.ip"}},
					{"exists": map[string]interface{}{"field": "destination.ip"}},
				},
			},
		},
		"sort": []map[string]interface{}{
			{"@timestamp": map[string]interface{}{"order": "desc"}},
		},
		"_source": []string{
			"@timestamp",
			"source.ip",
			"source.port",
			"destination.ip",
			"destination.port",
			"rule.id",
			"rule.name",
			"rule.category",
			"event.kind",
			"event.dataset",
			"event.severity",
			"network.protocol",
			"network.transport",
			"network.community_id",
			"observer.product",
			"threat.tactic.id",
			"threat.tactic.name",
			"threat.technique.id",
			"threat.technique.name",
		},
		"track_total_hits": false,
	}

	return r.execSuricataQuery(ctx, query)
}

func (r *overviewRepositoryImpl) execSuricataQuery(ctx context.Context, query map[string]interface{}) (map[string]interface{}, []interface{}, error) {
	queryBytes, err := json.Marshal(query)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal suricata query: %w", err)
	}

	req := opensearchapi.SearchRequest{
		Index:      []string{"ndr-s1-engine2-*"},
		Body:       bytes.NewReader(queryBytes),
		Preference: "_local",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, nil, fmt.Errorf("opensearch connection error: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, nil, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, nil, fmt.Errorf("failed to decode suricata response: %w", err)
	}

	aggs, _ := result["aggregations"].(map[string]interface{})

	var hits []interface{}
	if h, ok := result["hits"].(map[string]interface{}); ok {
		if hitsArr, ok := h["hits"].([]interface{}); ok {
			hits = hitsArr
		}
	}

	return aggs, hits, nil
}

// queryZeek: query ndr-s1-engine1-* untuk data transaction-centric.
//
// PERUBAHAN vs versi lama — agg yang DIHAPUS:
//   - "zeek_alerts"        (filter event.kind:alert) → tidak digunakan lagi
//   - "top_countries_zeek" (terms country_iso_code)  → Countries sekarang Suricata-only
//   - "zeek_tactics"       (filter + terms tactic)   → Categories sekarang Suricata-only
//
// PERUBAHAN — agg yang DITAMBAHKAN:
//   - "avg_response_time"  (filter http/dns/ssl + avg event.duration)
//     Sesuai ulasan.txt: "Diambil dari log aplikasi Zeek (http.log atau dns.log)"
func (r *overviewRepositoryImpl) queryZeek(ctx context.Context) (map[string]interface{}, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-24h/h",
								"lte": "now/h",
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			// unique_src_ips: cardinality source.ip dari semua log Zeek
			// Sesuai ulasan.txt: "Diambil dari log koneksi (conn.log) Zeek untuk menghitung jumlah IP unik"
			// Menggantikan unique_ips (destination.ip) dari Suricata yang hanya mencakup alert traffic
			"unique_src_ips": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field":               "source.ip", // ✓ ada di mapping engine1
					"precision_threshold": 40000,
				},
			},

			// protocol_distribution: L7 protocol dari Zeek
			// Sesuai ulasan.txt: "Zeek sangat unggul dalam membedah protokol (HTTP, DNS, TLS, NTP, dll.)"
			"protocol_distribution": map[string]interface{}{
				"terms": map[string]interface{}{
					"field":         "network.protocol", // ✓ ada di mapping engine1
					"size":          15,
					"min_doc_count": 1,
				},
			},

			// transport_distribution: L4 fallback jika L7 kosong
			"transport_distribution": map[string]interface{}{
				"terms": map[string]interface{}{
					"field":         "network.transport", // ✓ ada di mapping engine1
					"size":          5,
					"min_doc_count": 1,
				},
			},

			// total_connections: semua log Zeek = semua transaksi jaringan
			"total_connections": map[string]interface{}{
				"value_count": map[string]interface{}{
					"field": "@timestamp",
				},
			},

			// total_network_bytes: total bytes dari semua traffic Zeek
			// Sesuai ulasan.txt: "Diambil dari perhitungan volume data (bytes) yang dicatat di conn.log"
			"total_network_bytes": map[string]interface{}{
				"sum": map[string]interface{}{
					"field": "network.bytes", // ✓ ada di mapping engine1
				},
			},

			// avg_response_time: rata-rata event.duration dari Zeek http/dns/ssl log
			// Sesuai ulasan.txt: "Diambil dari log aplikasi Zeek (seperti http.log atau dns.log)
			//                     yang menghitung waktu antara request dan response"
			// event.duration di Zeek = durasi transaksi dalam nanosecond → konversi ke ms di extractStats
			// Menggantikan avg_duration dari Suricata event.duration yang konteksnya berbeda
			"avg_response_time": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"filter": []map[string]interface{}{
							{
								"terms": map[string]interface{}{
									"zeek.log_type": []string{"http", "dns", "ssl"}, // ✓ ada di mapping engine1
								},
							},
							{
								"range": map[string]interface{}{
									"event.duration": map[string]interface{}{"gt": 0},
								},
							},
						},
					},
				},
				"aggs": map[string]interface{}{
					"avg_duration": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.duration", // ✓ ada di mapping engine1, type: long (ns)
						},
					},
				},
			},

			// top_talkers: top source IP berdasarkan volume koneksi
			// Sesuai ulasan.txt: "Berdasarkan jumlah koneksi dan bytes sent"
			"top_talkers": map[string]interface{}{
				"terms": map[string]interface{}{
					"field":         "source.ip",
					"size":          10,
					"order":         map[string]interface{}{"_count": "desc"},
					"min_doc_count": 10,
				},
				"aggs": map[string]interface{}{
					"total_bytes_sent": map[string]interface{}{
						"sum": map[string]interface{}{"field": "source.bytes"},
					},
					"total_bytes_received": map[string]interface{}{
						"sum": map[string]interface{}{"field": "destination.bytes"},
					},
					"top_protocol": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "network.protocol",
							"size":  1,
						},
					},
					"country": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_name",
							"size":  1,
						},
					},
					"country_iso": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_iso_code",
							"size":  1,
						},
					},
					"avg_flow_duration": map[string]interface{}{
						"avg": map[string]interface{}{"field": "event.duration"},
					},
					"dest_port_count": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "destination.port",
						},
					},
				},
			},

			// timeline: bytes + koneksi per jam dari Zeek (overlay context di Threat Timeline)
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": "1h",
					"min_doc_count":     0,
					"format":            "strict_date_optional_time",
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
		},
		"track_total_hits": false,
	}

	queryBytes, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal zeek query: %w", err)
	}

	req := opensearchapi.SearchRequest{
		Index:      []string{"ndr-s1-engine1-*"},
		Body:       bytes.NewReader(queryBytes),
		Preference: "_local",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("opensearch connection error: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode zeek response: %w", err)
	}

	aggs, _ := result["aggregations"].(map[string]interface{})
	return aggs, nil
}

// queryZeekByCommunityID: enrichment bonus via community_id join untuk RecentThreats.
func (r *overviewRepositoryImpl) queryZeekByCommunityID(ctx context.Context, communityIDs []string) (map[string]map[string]interface{}, error) {
	if len(communityIDs) == 0 {
		return make(map[string]map[string]interface{}), nil
	}

	if len(communityIDs) > 100 {
		communityIDs = communityIDs[:100]
	}

	ids := make([]interface{}, len(communityIDs))
	for i, id := range communityIDs {
		ids[i] = id
	}

	query := map[string]interface{}{
		"size": len(communityIDs),
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-24h/h",
								"lte": "now/h",
							},
						},
					},
					{
						"terms": map[string]interface{}{
							"network.community_id": ids,
						},
					},
				},
			},
		},
		"_source": []string{
			"network.community_id",
			"source.ip",
			"destination.ip",
			"source.bytes",
			"destination.bytes",
			"network.bytes",
			"network.packets",
			"network.protocol",
			"event.duration",
			"event.start",
			"event.end",
			"source.geo.country_name",
			"source.geo.country_iso_code",
			"source.as.number",
			"source.as.organization.name",
			"zeek.log_type",
		},
		"track_total_hits": false,
	}

	queryBytes, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal community_id query: %w", err)
	}

	req := opensearchapi.SearchRequest{
		Index:      []string{"ndr-s1-engine1-*"},
		Body:       bytes.NewReader(queryBytes),
		Preference: "_local",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("opensearch connection error: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode community_id response: %w", err)
	}

	flowIndex := make(map[string]map[string]interface{})
	if h, ok := result["hits"].(map[string]interface{}); ok {
		if hitsArr, ok := h["hits"].([]interface{}); ok {
			for _, hit := range hitsArr {
				doc, ok := hit.(map[string]interface{})
				if !ok {
					continue
				}
				src, ok := doc["_source"].(map[string]interface{})
				if !ok {
					continue
				}
				cid := ""
				if net, ok := src["network"].(map[string]interface{}); ok {
					if c, ok := net["community_id"].(string); ok {
						cid = c
					}
				}
				if cid != "" {
					flowIndex[cid] = src
				}
			}
		}
	}

	return flowIndex, nil
}

// queryAlertCountByIPs: enrichment bonus — alert count Suricata per IP untuk anotasi TopTalkers.
func (r *overviewRepositoryImpl) queryAlertCountByIPs(ctx context.Context, ips []string) (map[string]int64, error) {
	if len(ips) == 0 {
		return make(map[string]int64), nil
	}

	ipTerms := make([]interface{}, len(ips))
	for i, ip := range ips {
		ipTerms[i] = ip
	}

	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-24h/h",
								"lte": "now/h",
							},
						},
					},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"terms": map[string]interface{}{"source.ip": ipTerms}},
				},
			},
		},
		"aggs": map[string]interface{}{
			"alert_per_ip": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip",
					"size":  len(ips),
				},
			},
		},
		"track_total_hits": false,
	}

	queryBytes, err := json.Marshal(query)
	if err != nil {
		return nil, err
	}

	req := opensearchapi.SearchRequest{
		Index:      []string{"ndr-s1-engine2-*"},
		Body:       bytes.NewReader(queryBytes),
		Preference: "_local",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	alertCount := make(map[string]int64)
	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		if alertPerIP, ok := aggs["alert_per_ip"].(map[string]interface{}); ok {
			if buckets, ok := alertPerIP["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, ok := b.(map[string]interface{})
					if !ok {
						continue
					}
					ip, _ := bucket["key"].(string)
					count, _ := bucket["doc_count"].(float64)
					if ip != "" {
						alertCount[ip] = int64(count)
					}
				}
			}
		}
	}

	return alertCount, nil
}

// ─────────────────────────────────────────────
// HELPER FUNCTIONS
// ─────────────────────────────────────────────

func (r *overviewRepositoryImpl) extractCommunityIDs(hits []interface{}) []string {
	seen := make(map[string]bool)
	var ids []string
	for _, hit := range hits {
		h, ok := hit.(map[string]interface{})
		if !ok {
			continue
		}
		src, ok := h["_source"].(map[string]interface{})
		if !ok {
			continue
		}
		if net, ok := src["network"].(map[string]interface{}); ok {
			if cid, ok := net["community_id"].(string); ok && cid != "" && !seen[cid] {
				seen[cid] = true
				ids = append(ids, cid)
			}
		}
	}
	return ids
}

func (r *overviewRepositoryImpl) extractTopTalkerIPs(zeekAggs map[string]interface{}) []string {
	var ips []string
	if zeekAggs == nil {
		return ips
	}
	topTalkersAgg, ok := zeekAggs["top_talkers"].(map[string]interface{})
	if !ok {
		return ips
	}
	buckets, ok := topTalkersAgg["buckets"].([]interface{})
	if !ok {
		return ips
	}
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		if ip, ok := bucket["key"].(string); ok && ip != "" {
			ips = append(ips, ip)
		}
	}
	return ips
}

// ─────────────────────────────────────────────
// EXTRACT FUNCTIONS
// ─────────────────────────────────────────────

// extractStats: bangun Stats sesuai pembagian sumber data di ulasan.txt.
//
// PERUBAHAN vs versi lama:
//  1. TotalThreats = murni Suricata (dihapus: zeekAlertCount, stats.ZeekAlerts)
//  2. UniqueIps    = Zeek ONLY (dihapus: logika max Suricata vs Zeek)
//  3. AvgResponseTimeMs = Zeek http/dns/ssl (dihapus: Suricata avg_duration)
func (r *overviewRepositoryImpl) extractStats(ced *crossEngineData) model.Stats {
	stats := model.Stats{}

	// ── Suricata: TotalThreats, Severity ──
	if ced.suricataAggs != nil {
		suricataEventCount := int64(0)
		if totalEvents, ok := ced.suricataAggs["total_events"].(map[string]interface{}); ok {
			if val, ok := totalEvents["value"].(float64); ok {
				suricataEventCount = int64(val)
			}
		}

		// TotalThreats: MURNI Suricata — tidak ada zeekAlertCount
		// Sesuai ulasan.txt: "Angka ini murni dari log peringatan (alerts) Suricata"
		if totalThreats, ok := ced.suricataAggs["total_threats"].(map[string]interface{}); ok {
			if countAgg, ok := totalThreats["count"].(map[string]interface{}); ok {
				if val, ok := countAgg["value"].(float64); ok {
					stats.TotalThreats = int64(val)
				}
			}
		}

		if criticalInc, ok := ced.suricataAggs["critical_incidents"].(map[string]interface{}); ok {
			if val, ok := criticalInc["doc_count"].(float64); ok {
				stats.CriticalIncidents = int64(val)
			}
		}
		if highInc, ok := ced.suricataAggs["high_incidents"].(map[string]interface{}); ok {
			if val, ok := highInc["doc_count"].(float64); ok {
				stats.HighIncidents = int64(val)
			}
		}
		if mediumInc, ok := ced.suricataAggs["medium_incidents"].(map[string]interface{}); ok {
			if val, ok := mediumInc["doc_count"].(float64); ok {
				stats.MediumIncidents = int64(val)
			}
		}

		stats.TotalEvents = suricataEventCount
	}

	// ── Zeek: UniqueIps, Throughput, Connections, AvgResponseTimeMs ──
	if ced.zeekAggs != nil {
		// UniqueIps: dari Zeek ONLY — semua IP aktif di jaringan
		// Sesuai ulasan.txt: "Diambil dari log koneksi (conn.log) Zeek untuk menghitung jumlah IP unik"
		// DIHAPUS: logika max(Suricata destination.ip, Zeek source.ip)
		if uniqueSrc, ok := ced.zeekAggs["unique_src_ips"].(map[string]interface{}); ok {
			if val, ok := uniqueSrc["value"].(float64); ok {
				stats.UniqueIps = int64(val)
			}
		}

		if totalBytes, ok := ced.zeekAggs["total_network_bytes"].(map[string]interface{}); ok {
			if val, ok := totalBytes["value"].(float64); ok {
				if s := r.timeRange.Seconds(); s > 0 {
					stats.NetworkThroughput = (val * 8) / (1e9 * s)
				}
			}
		}

		if totalConn, ok := ced.zeekAggs["total_connections"].(map[string]interface{}); ok {
			if val, ok := totalConn["value"].(float64); ok {
				stats.TotalConnections = int64(val)
			}
		}

		// AvgResponseTimeMs: dari Zeek http/dns/ssl log — bukan Suricata event.duration
		// Sesuai ulasan.txt: "Diambil dari log aplikasi Zeek (seperti http.log atau dns.log)"
		// DIHAPUS: Suricata avg_duration
		if avgRTAgg, ok := ced.zeekAggs["avg_response_time"].(map[string]interface{}); ok {
			if avgDurAgg, ok := avgRTAgg["avg_duration"].(map[string]interface{}); ok {
				if val, ok := avgDurAgg["value"].(float64); ok && val > 0 {
					stats.AvgResponseTimeMs = val / 1e6 // ns → ms
				}
			}
		}

		// TotalEvents combined: Suricata + Zeek
		// Sesuai ulasan.txt: "Total agregasi dari semua log"
		stats.TotalEvents = stats.TotalEvents + stats.TotalConnections
	}

	if stats.TotalEvents > 0 {
		if hours := r.timeRange.Hours(); hours > 0 {
			stats.EventsPerHour = float64(stats.TotalEvents) / hours
		}
	}

	return stats
}

// extractTimeline: gabungkan timeline Suricata (data utama) + Zeek (overlay context).
func (r *overviewRepositoryImpl) extractTimeline(suricataAggs, zeekAggs map[string]interface{}) []model.TimelinePoint {
	timelineMap := make(map[string]*model.TimelinePoint)

	if suricataAggs != nil {
		if timelineAgg, ok := suricataAggs["timeline"].(map[string]interface{}); ok {
			if buckets, ok := timelineAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, ok := b.(map[string]interface{})
					if !ok {
						continue
					}
					ts, key := parseTimelineBucket(bucket)
					count := int64(0)
					if docCount, ok := bucket["doc_count"].(float64); ok {
						count = int64(docCount)
					}
					alertCount := count
					if ac, ok := bucket["alert_count"].(map[string]interface{}); ok {
						if dc, ok := ac["doc_count"].(float64); ok {
							alertCount = int64(dc)
						}
					}
					timelineMap[key] = &model.TimelinePoint{
						Timestamp:  ts,
						Count:      count,
						AlertCount: alertCount,
					}
				}
			}
		}
	}

	if zeekAggs != nil {
		if timelineAgg, ok := zeekAggs["timeline"].(map[string]interface{}); ok {
			if buckets, ok := timelineAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, ok := b.(map[string]interface{})
					if !ok {
						continue
					}
					ts, key := parseTimelineBucket(bucket)
					networkBytes := int64(0)
					if bytesAgg, ok := bucket["total_bytes"].(map[string]interface{}); ok {
						if val, ok := bytesAgg["value"].(float64); ok {
							networkBytes = int64(val)
						}
					}
					zeekCount := int64(0)
					if dc, ok := bucket["doc_count"].(float64); ok {
						zeekCount = int64(dc)
					}
					if existing, found := timelineMap[key]; found {
						existing.NetworkBytes = networkBytes
						existing.ZeekCount = zeekCount
					} else {
						timelineMap[key] = &model.TimelinePoint{
							Timestamp:    ts,
							NetworkBytes: networkBytes,
							ZeekCount:    zeekCount,
						}
					}
				}
			}
		}
	}

	var timeline []model.TimelinePoint
	for _, tp := range timelineMap {
		timeline = append(timeline, *tp)
	}
	sort.Slice(timeline, func(i, j int) bool {
		return timeline[i].Timestamp.Before(timeline[j].Timestamp)
	})

	return timeline
}

func parseTimelineBucket(bucket map[string]interface{}) (time.Time, string) {
	ts := time.Now()
	key := ""
	if keyStr, ok := bucket["key_as_string"].(string); ok {
		key = keyStr
		if parsed, err := time.Parse(time.RFC3339, keyStr); err == nil {
			ts = parsed
		}
	} else if k, ok := bucket["key"].(float64); ok {
		ts = time.Unix(0, int64(k)*int64(time.Millisecond))
		key = strconv.FormatInt(int64(k), 10)
	}
	return ts, key
}

// extractCategories: kategori ancaman dari Suricata rule.category SAJA.
//
// PERUBAHAN vs versi lama:
//   - Signature berubah: (ced *crossEngineData) → (suricataAggs map[string]interface{})
//   - Dihapus: Suricata MITRE tactics (suricata_tactics agg)
//   - Dihapus: Zeek MITRE tactics enrichment (for range ced.zeekTactics)
//   - Dihapus: prefix "MITRE: " — semua kategori sekarang plain rule.category
func (r *overviewRepositoryImpl) extractCategories(suricataAggs map[string]interface{}) []model.CategoryBucket {
	var categories []model.CategoryBucket
	if suricataAggs == nil {
		return categories
	}

	catAgg, ok := suricataAggs["threat_categories"].(map[string]interface{})
	if !ok {
		return categories
	}

	// Struktur: filter agg "threat_categories" → terms sub-agg "buckets" → array
	innerTerms, ok := catAgg["buckets"].(map[string]interface{})
	if !ok {
		return categories
	}

	buckets, ok := innerTerms["buckets"].([]interface{})
	if !ok {
		return categories
	}

	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := bucket["key"].(string)
		count, _ := bucket["doc_count"].(float64)
		if key != "" {
			categories = append(categories, model.CategoryBucket{
				Key:   key,
				Count: int64(count),
			})
		}
	}

	if len(categories) > 10 {
		categories = categories[:10]
	}

	return categories
}

// extractCountries: top threat countries dari Suricata alert SAJA.
//
// PERUBAHAN vs versi lama:
//   - Signature berubah: (ced *crossEngineData) → (suricataAggs map[string]interface{})
//   - Dihapus: overlay Zeek baseline traffic (zeekCountryAgg loop)
//   - Dihapus: IsConfirmed, ZeekCount, TotalBytes, AlertCount fields
//   - Dihapus: sort by IsConfirmed
//   - CountryBucket sekarang hanya Key + Count
func (r *overviewRepositoryImpl) extractCountries(suricataAggs map[string]interface{}) []model.CountryBucket {
	var countries []model.CountryBucket
	if suricataAggs == nil {
		return countries
	}

	countryAgg, ok := suricataAggs["top_countries"].(map[string]interface{})
	if !ok {
		return countries
	}

	// Struktur: filter agg "top_countries" → terms sub-agg "buckets" → array
	innerTerms, ok := countryAgg["buckets"].(map[string]interface{})
	if !ok {
		return countries
	}

	buckets, ok := innerTerms["buckets"].([]interface{})
	if !ok {
		return countries
	}

	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := bucket["key"].(string)
		count, _ := bucket["doc_count"].(float64)
		if key == "" {
			continue
		}
		countries = append(countries, model.CountryBucket{
			Key:   key,
			Count: int64(count),
		})
	}

	if len(countries) > 10 {
		countries = countries[:10]
	}

	return countries
}

// extractProtocols: protocol distribution dari Zeek SAJA.
//
// Sesuai ulasan.txt: "Zeek sangat unggul dalam membedah protokol (HTTP, DNS, TLS, NTP, dll.)"
// Fallback ke L4 transport jika L7 protocol kosong.
// PERUBAHAN vs versi lama: signature berubah, tidak terima suricataAggs lagi.
func (r *overviewRepositoryImpl) extractProtocols(zeekAggs map[string]interface{}) []model.ProtocolBucket {
	protoMap := make(map[string]int64)

	if zeekAggs == nil {
		return nil
	}

	hasL7 := false
	if protoAgg, ok := zeekAggs["protocol_distribution"].(map[string]interface{}); ok {
		if buckets, ok := protoAgg["buckets"].([]interface{}); ok && len(buckets) > 0 {
			hasL7 = true
			for _, b := range buckets {
				bucket, ok := b.(map[string]interface{})
				if !ok {
					continue
				}
				key, _ := bucket["key"].(string)
				count, _ := bucket["doc_count"].(float64)
				if key != "" {
					protoMap[key] += int64(count)
				}
			}
		}
	}

	if !hasL7 {
		if transAgg, ok := zeekAggs["transport_distribution"].(map[string]interface{}); ok {
			if buckets, ok := transAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, ok := b.(map[string]interface{})
					if !ok {
						continue
					}
					key, _ := bucket["key"].(string)
					count, _ := bucket["doc_count"].(float64)
					if key != "" {
						protoMap[key] += int64(count)
					}
				}
			}
		}
	}

	var protocols []model.ProtocolBucket
	for key, count := range protoMap {
		protocols = append(protocols, model.ProtocolBucket{Key: key, Count: count})
	}
	sort.Slice(protocols, func(i, j int) bool {
		return protocols[i].Count > protocols[j].Count
	})

	return protocols
}

// extractTopTalkers: Top Network Talkers dari Zeek + anotasi keamanan dari Suricata.
//
// Sesuai ulasan.txt: "Berdasarkan jumlah koneksi dan bytes sent. Zeek mencatat volume data
// jauh lebih akurat dan ringan daripada Suricata untuk kebutuhan statistik seperti ini."
func (r *overviewRepositoryImpl) extractTopTalkers(ced *crossEngineData) []model.TopTalker {
	var topTalkers []model.TopTalker
	if ced.zeekAggs == nil {
		return topTalkers
	}

	topTalkersAgg, ok := ced.zeekAggs["top_talkers"].(map[string]interface{})
	if !ok || topTalkersAgg == nil {
		return topTalkers
	}

	buckets, ok := topTalkersAgg["buckets"].([]interface{})
	if !ok {
		return topTalkers
	}

	for i, b := range buckets {
		if i >= 10 {
			break
		}
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}

		ip, _ := bucket["key"].(string)
		connections := int64(0)
		if docCount, ok := bucket["doc_count"].(float64); ok {
			connections = int64(docCount)
		}

		dataSent := "0 B"
		if sentAgg, ok := bucket["total_bytes_sent"].(map[string]interface{}); ok {
			if val, ok := sentAgg["value"].(float64); ok {
				dataSent = formatBytes(int64(val))
			}
		}

		dataReceived := "0 B"
		if recvAgg, ok := bucket["total_bytes_received"].(map[string]interface{}); ok {
			if val, ok := recvAgg["value"].(float64); ok {
				dataReceived = formatBytes(int64(val))
			}
		}

		country := ""
		if countryAgg, ok := bucket["country"].(map[string]interface{}); ok {
			if cb, ok := countryAgg["buckets"].([]interface{}); ok && len(cb) > 0 {
				if cb0, ok := cb[0].(map[string]interface{}); ok {
					country, _ = cb0["key"].(string)
				}
			}
		}

		countryISO := ""
		if countryISOAgg, ok := bucket["country_iso"].(map[string]interface{}); ok {
			if cb, ok := countryISOAgg["buckets"].([]interface{}); ok && len(cb) > 0 {
				if cb0, ok := cb[0].(map[string]interface{}); ok {
					countryISO, _ = cb0["key"].(string)
				}
			}
		}

		protocol := ""
		if protoAgg, ok := bucket["top_protocol"].(map[string]interface{}); ok {
			if pb, ok := protoAgg["buckets"].([]interface{}); ok && len(pb) > 0 {
				if pb0, ok := pb[0].(map[string]interface{}); ok {
					protocol, _ = pb0["key"].(string)
				}
			}
		}

		destPortCount := int64(0)
		if dpc, ok := bucket["dest_port_count"].(map[string]interface{}); ok {
			if val, ok := dpc["value"].(float64); ok {
				destPortCount = int64(val)
			}
		}

		avgFlowDurationMs := float64(0)
		if afd, ok := bucket["avg_flow_duration"].(map[string]interface{}); ok {
			if val, ok := afd["value"].(float64); ok && val > 0 {
				avgFlowDurationMs = val / 1e6
			}
		}

		alertCount := int64(0)
		if ced.talkerAlertCount != nil {
			alertCount = ced.talkerAlertCount[ip]
		}

		riskScore := calculateEnrichedRiskScore(connections, alertCount, destPortCount)
		riskLevel := getRiskLevel(riskScore)

		topTalkers = append(topTalkers, model.TopTalker{
			Rank:              i + 1,
			Ip:                ip,
			Country:           country,
			CountryISO:        countryISO,
			Protocol:          protocol,
			Hostname:          fmt.Sprintf("host-%s", ip),
			Connections:       connections,
			DataSent:          dataSent,
			DataReceived:      dataReceived,
			AlertCount:        alertCount,
			DestPortCount:     destPortCount,
			AvgFlowDurationMs: avgFlowDurationMs,
			RiskScore:         riskScore,
			RiskLevel:         riskLevel,
		})
	}

	return topTalkers
}

// extractRecentThreats: recent alerts dari Suricata + bonus enrichment Zeek via community_id.
//
// Sesuai ulasan.txt: "Detail spesifik dari log eve.json milik Suricata (Signature, Severity, Source/Dest IP)"
func (r *overviewRepositoryImpl) extractRecentThreats(ced *crossEngineData) []model.RecentThreat {
	var recent []model.RecentThreat

	for _, hit := range ced.suricataHits {
		h, ok := hit.(map[string]interface{})
		if !ok {
			continue
		}
		source, ok := h["_source"].(map[string]interface{})
		if !ok {
			continue
		}

		threat := model.RecentThreat{
			Timestamp: time.Now().Format(time.RFC3339),
			Status:    "Active",
		}

		if ts, ok := source["@timestamp"].(string); ok {
			threat.Timestamp = ts
		}
		if srcObj, ok := source["source"].(map[string]interface{}); ok {
			if ip, ok := srcObj["ip"].(string); ok {
				threat.SourceIp = ip
			}
		}
		if destObj, ok := source["destination"].(map[string]interface{}); ok {
			if ip, ok := destObj["ip"].(string); ok {
				threat.DestIp = ip
			}
		}
		if rule, ok := source["rule"].(map[string]interface{}); ok {
			if name, ok := rule["name"].(string); ok {
				threat.Alert = name
			}
			if cat, ok := rule["category"].(string); ok {
				threat.Category = cat
			}
		}
		if ev, ok := source["event"].(map[string]interface{}); ok {
			if sev, ok := ev["severity"].(float64); ok {
				threat.Severity = strconv.Itoa(int(sev))
			}
		}
		threat.Source = "Suricata"
		if obs, ok := source["observer"].(map[string]interface{}); ok {
			if prod, ok := obs["product"].(string); ok && prod != "" {
				threat.Source = prod
			}
		}
		if thr, ok := source["threat"].(map[string]interface{}); ok {
			if tactic, ok := thr["tactic"].(map[string]interface{}); ok {
				threat.TacticName, _ = tactic["name"].(string)
				threat.TacticID, _ = tactic["id"].(string)
			}
			if technique, ok := thr["technique"].(map[string]interface{}); ok {
				threat.TechniqueName, _ = technique["name"].(string)
				threat.TechniqueID, _ = technique["id"].(string)
			}
		}

		// Bonus enrichment dari Zeek via community_id
		communityID := ""
		if net, ok := source["network"].(map[string]interface{}); ok {
			communityID, _ = net["community_id"].(string)
		}
		if communityID != "" && ced.zeekFlowIndex != nil {
			if zeekFlow, found := ced.zeekFlowIndex[communityID]; found {
				if src, ok := zeekFlow["source"].(map[string]interface{}); ok {
					if b, ok := src["bytes"].(float64); ok {
						threat.FlowBytesSent = int64(b)
					}
				}
				if dst, ok := zeekFlow["destination"].(map[string]interface{}); ok {
					if b, ok := dst["bytes"].(float64); ok {
						threat.FlowBytesReceived = int64(b)
					}
				}
				if net, ok := zeekFlow["network"].(map[string]interface{}); ok {
					if p, ok := net["packets"].(float64); ok {
						threat.FlowPackets = int64(p)
					}
				}
				if ev, ok := zeekFlow["event"].(map[string]interface{}); ok {
					if dur, ok := ev["duration"].(float64); ok && dur > 0 {
						threat.FlowDurationMs = dur / 1e6
					}
				}
				if zeek, ok := zeekFlow["zeek"].(map[string]interface{}); ok {
					threat.ZeekLogType, _ = zeek["log_type"].(string)
				}
				if src, ok := zeekFlow["source"].(map[string]interface{}); ok {
					if as, ok := src["as"].(map[string]interface{}); ok {
						if org, ok := as["organization"].(map[string]interface{}); ok {
							threat.SourceASN, _ = org["name"].(string)
						}
					}
				}
			}
		}

		recent = append(recent, threat)
	}

	return recent
}

// ─────────────────────────────────────────────
// UTILITY FUNCTIONS
// ─────────────────────────────────────────────

func (r *overviewRepositoryImpl) buildEmptyOverview() *model.Overview {
	return &model.Overview{
		LastUpdate:            time.Now().Format(time.RFC3339),
		Stats:                 model.Stats{},
		Timeline:              []model.TimelinePoint{},
		ThreatCategories:      []model.CategoryBucket{},
		TopCountries:          []model.CountryBucket{},
		ProtocolDistribution:  []model.ProtocolBucket{},
		RecentCriticalThreats: []model.RecentThreat{},
		TopTalkers:            []model.TopTalker{},
	}
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func calculateEnrichedRiskScore(connections, alertCount, portCount int64) int {
	score := 0
	switch {
	case connections > 10000:
		score += 30
	case connections > 5000:
		score += 22
	case connections > 1000:
		score += 15
	case connections > 500:
		score += 10
	case connections > 100:
		score += 5
	}
	switch {
	case alertCount > 1000:
		score += 50
	case alertCount > 100:
		score += 40
	case alertCount > 50:
		score += 30
	case alertCount > 10:
		score += 20
	case alertCount > 0:
		score += 10
	}
	switch {
	case portCount > 1000:
		score += 20
	case portCount > 100:
		score += 15
	case portCount > 50:
		score += 10
	case portCount > 10:
		score += 5
	}
	if score > 100 {
		score = 100
	}
	return score
}

func getRiskLevel(score int) string {
	switch {
	case score >= 80:
		return "Critical"
	case score >= 60:
		return "High"
	case score >= 40:
		return "Medium"
	default:
		return "Low"
	}
}
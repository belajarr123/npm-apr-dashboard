package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/threat-intelligence/model"
)

type ThreatIntelligenceRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewThreatIntelligenceRepository(osClient *opensearch.Client) ThreatIntelligenceRepository {
	return &ThreatIntelligenceRepositoryImpl{osClient: osClient}
}

// tiRangeToES converts TimeRange to OpenSearch date math string.
func tiRangeToES(tr model.TimeRange) string {
	switch tr {
	case model.TimeRange1H:
		return "now-1h"
	case model.TimeRange6H:
		return "now-6h"
	case model.TimeRange24H:
		return "now-24h"
	case model.TimeRange7D:
		return "now-7d"
	case model.TimeRange30D:
		return "now-30d"
	default:
		return "now-7d"
	}
}

// tiPrevPeriodRange returns RFC3339 gte/lte for the previous period of the same length.
func tiPrevPeriodRange(tr model.TimeRange) (gte, lte string) {
	now := time.Now()
	var dur time.Duration
	switch tr {
	case model.TimeRange1H:
		dur = 1 * time.Hour
	case model.TimeRange6H:
		dur = 6 * time.Hour
	case model.TimeRange24H:
		dur = 24 * time.Hour
	case model.TimeRange7D:
		dur = 7 * 24 * time.Hour
	case model.TimeRange30D:
		dur = 30 * 24 * time.Hour
	default:
		dur = 7 * 24 * time.Hour
	}
	lteTime := now.Add(-dur)
	gteTime := lteTime.Add(-dur)
	return gteTime.Format(time.RFC3339), lteTime.Format(time.RFC3339)
}

// ─── GetIntelStats ────────────────────────────────────────────────────────────
// 3 query ke ndr-s1-engine2-* (filter event.kind=alert):
//  1. Current period → IOCCount, ActiveThreatTypes, HighConfidence, MatchingIPs
//  2. Last 24h window → IOCToday, HighConfidenceToday
//  3. Previous period (sama panjang) → IOCChangePercent, HighChangePercent

func (r *ThreatIntelligenceRepositoryImpl) GetIntelStats(ctx context.Context, tr model.TimeRange) (*model.IntelStats, error) {
	gteStr := tiRangeToES(tr)
	prevGte, prevLte := tiPrevPeriodRange(tr)

	alertFilter := map[string]interface{}{"term": map[string]interface{}{"event.kind": "alert"}}
	highConfFilter := map[string]interface{}{
		"bool": map[string]interface{}{
			"filter": []map[string]interface{}{
				{"term": map[string]interface{}{"event.kind": "alert"}},
				{"terms": map[string]interface{}{"event.severity": []int{1, 2}}}, // ✓ Critical + High
			},
		},
	}

	makeQuery := func(gte, lte string) map[string]interface{} {
		return map[string]interface{}{
			"query": map[string]interface{}{
				"bool": map[string]interface{}{
					"filter": []map[string]interface{}{
						{"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": gte, "lte": lte},
						}},
						alertFilter,
					},
				},
			},
			"size": 0,
			"aggs": map[string]interface{}{
				// IOCCount: IP unik yang mengirim alert
				"ioc_count": map[string]interface{}{
					"cardinality": map[string]interface{}{
						"field":               "source.ip", // ✓ mapping engine2
						"precision_threshold": 40000,
					},
				},
				// ActiveThreatTypes: cardinality rule.category
				"active_threat_types": map[string]interface{}{
					"cardinality": map[string]interface{}{
						"field": "rule.category", // ✓ mapping engine2
					},
				},
				// HighConfidence: event.severity in [1,2] = Critical + High
				"high_confidence": map[string]interface{}{
					"filter": highConfFilter,
				},
				// MatchingIPs: IP tujuan unik yang menjadi target
				"matching_ips": map[string]interface{}{
					"cardinality": map[string]interface{}{
						"field":               "destination.ip", // ✓ mapping engine2
						"precision_threshold": 40000,
					},
				},
			},
		}
	}

	// Query khusus last-24h untuk IOCToday & HighConfidenceToday
	// (selalu 24h terakhir terlepas dari tr yang dipilih)
	makeToday24hQuery := func() map[string]interface{} {
		return map[string]interface{}{
			"query": map[string]interface{}{
				"bool": map[string]interface{}{
					"filter": []map[string]interface{}{
						{"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": "now-24h", "lte": "now"},
						}},
						alertFilter,
					},
				},
			},
			"size": 0,
			"aggs": map[string]interface{}{
				"ioc_today": map[string]interface{}{
					"cardinality": map[string]interface{}{
						"field":               "source.ip",
						"precision_threshold": 40000,
					},
				},
				"high_today": map[string]interface{}{
					"filter": highConfFilter,
				},
			},
		}
	}

	resCurr, err := r.executeQuery(ctx, makeQuery(gteStr, "now"), "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetIntelStats current: %w", err)
	}
	resToday, err := r.executeQuery(ctx, makeToday24hQuery(), "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetIntelStats today: %w", err)
	}
	resPrev, err := r.executeQuery(ctx, makeQuery(prevGte, prevLte), "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetIntelStats prev: %w", err)
	}

	stats := &model.IntelStats{}

	// ── Current period ──
	if aggs, ok := resCurr["aggregations"].(map[string]interface{}); ok {
		stats.IOCCount = int(tiCardinality(aggs, "ioc_count"))
		activeThreatTypes := int(tiCardinality(aggs, "active_threat_types"))
		stats.ActiveThreatTypes = activeThreatTypes
		stats.ActiveFeeds = activeThreatTypes // backward compat alias
		stats.HighConfidence = tiFilterCount(aggs, "high_confidence")
		stats.MatchingIPs = int(tiCardinality(aggs, "matching_ips"))
	}

	// ── Today (24h) ──
	if aggs, ok := resToday["aggregations"].(map[string]interface{}); ok {
		stats.IOCToday = int(tiCardinality(aggs, "ioc_today"))
		stats.HighConfidenceToday = tiFilterCount(aggs, "high_today")
	}

	// ── Change percents vs previous period ──
	if aggs, ok := resPrev["aggregations"].(map[string]interface{}); ok {
		prevIOC := int(tiCardinality(aggs, "ioc_count"))
		if prevIOC > 0 {
			stats.IOCChangePercent = float64(stats.IOCCount-prevIOC) / float64(prevIOC) * 100
		}
		prevHigh := tiFilterCount(aggs, "high_confidence")
		if prevHigh > 0 {
			stats.HighChangePercent = float64(stats.HighConfidence-prevHigh) / float64(prevHigh) * 100
		}
	}

	return stats, nil
}

// ─── GetIocTypeDistribution ───────────────────────────────────────────────────
// Terms agg pada rule.category (pengganti alert.category).

func (r *ThreatIntelligenceRepositoryImpl) GetIocTypeDistribution(ctx context.Context, tr model.TimeRange) ([]model.IocTypeItem, error) {
	gteStr := tiRangeToES(tr)

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{
						"@timestamp": map[string]interface{}{"gte": gteStr, "lte": "now"},
					}},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"exists": map[string]interface{}{"field": "rule.category"}}, // ✓ mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_category": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "rule.category", // ✓ mapping engine2
					"size":  15,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetIocTypeDistribution: %w", err)
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return []model.IocTypeItem{}, nil
	}
	buckets := tiTermsBuckets(aggs, "by_category")

	items := make([]model.IocTypeItem, 0, len(buckets))
	for _, b := range buckets {
		key, _ := b["key"].(string)
		count := int(tiFloat(b["doc_count"]))
		if key == "" {
			continue
		}
		items = append(items, model.IocTypeItem{
			Label: key,
			Count: count,
		})
	}
	return items, nil
}

// ─── GetRecentSourceIPs ───────────────────────────────────────────────────────
// Terms agg pada source.ip dengan sub-agg:
//   country, country_iso_code, rule.category, min event.severity, max @timestamp, network.protocol

func (r *ThreatIntelligenceRepositoryImpl) GetRecentSourceIPs(ctx context.Context, tr model.TimeRange, topN int) ([]model.SourceIPEntry, error) {
	gteStr := tiRangeToES(tr)

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{
						"@timestamp": map[string]interface{}{"gte": gteStr, "lte": "now"},
					}},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"exists": map[string]interface{}{"field": "source.ip"}},
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"top_sources": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip", // ✓ mapping engine2
					"size":  topN,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"country": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_name", // ✓ mapping engine2
							"size":  1,
						},
					},
					"country_code": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_iso_code", // ✓ mapping engine2
							"size":  1,
						},
					},
					"top_category": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "rule.category", // ✓ mapping engine2
							"size":  1,
						},
					},
					// event.severity terendah = risiko tertinggi (1=Critical)
					"min_severity": map[string]interface{}{
						"min": map[string]interface{}{"field": "event.severity"}, // ✓ mapping engine2
					},
					"last_seen": map[string]interface{}{
						"max": map[string]interface{}{"field": "@timestamp"},
					},
					"top_protocol": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "network.protocol", // ✓ mapping engine2
							"size":  1,
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetRecentSourceIPs: %w", err)
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return []model.SourceIPEntry{}, nil
	}
	buckets := tiTermsBuckets(aggs, "top_sources")

	loc, _ := time.LoadLocation("Asia/Jakarta")
	entries := make([]model.SourceIPEntry, 0, len(buckets))

	for _, b := range buckets {
		ip, _ := b["key"].(string)
		alertCount := int(tiFloat(b["doc_count"]))

		country := tiFirstTermKey(b, "country")
		countryCode := tiFirstTermKey(b, "country_code")
		category := tiFirstTermKey(b, "top_category")
		protocol := tiFirstTermKey(b, "top_protocol")

		// event.severity: 1=Critical, 2=High, 3=Medium
		minSev := 3
		if ms, ok := b["min_severity"].(map[string]interface{}); ok {
			if v := int(tiFloat(ms["value"])); v > 0 {
				minSev = v
			}
		}
		severity := tiSeverityLabel(minSev)

		// last seen timestamp dari max @timestamp
		lastSeen := ""
		if ls, ok := b["last_seen"].(map[string]interface{}); ok {
			if ms := tiFloat(ls["value"]); ms > 0 {
				t := time.UnixMilli(int64(ms)).In(loc)
				lastSeen = t.Format(time.RFC3339)
			}
		}

		entries = append(entries, model.SourceIPEntry{
			IPAddress:   ip,
			Country:     country,
			CountryCode: countryCode,
			ThreatType:  category,
			Severity:    severity,
			AlertCount:  alertCount,
			LastSeen:    lastSeen,
			Protocol:    protocol,
		})
	}
	return entries, nil
}

// ─── GetCampaigns ─────────────────────────────────────────────────────────────
// Terms agg pada rule.name (dedup by alert signature) dengan sub-agg metadata.
// Fields yang tersedia di mapping engine2:
//   rule.name, rule.category, event.severity, threat.tactic.name, threat.technique.name,
//   tags, source.ip (cardinality=IOCs), destination.ip (cardinality=Victims), @timestamp

func (r *ThreatIntelligenceRepositoryImpl) GetCampaigns(ctx context.Context, tr model.TimeRange) ([]model.ThreatCampaign, error) {
	gteStr := tiRangeToES(tr)

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{
						"@timestamp": map[string]interface{}{"gte": gteStr, "lte": "now"},
					}},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"exists": map[string]interface{}{"field": "rule.name"}}, // ✓ mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_rule": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "rule.name", // ✓ mapping engine2
					"size":  20,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"top_category": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "rule.category", // ✓ mapping engine2
							"size":  1,
						},
					},
					"min_severity": map[string]interface{}{
						"min": map[string]interface{}{"field": "event.severity"}, // ✓ mapping engine2
					},
					"last_seen": map[string]interface{}{
						"max": map[string]interface{}{"field": "@timestamp"},
					},
					// IOCs: jumlah source IP unik yang trigger rule ini
					"unique_sources": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field":               "source.ip", // ✓ mapping engine2
							"precision_threshold": 1000,
						},
					},
					// Victims: jumlah destination IP unik yang menjadi target
					"unique_targets": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field":               "destination.ip", // ✓ mapping engine2
							"precision_threshold": 1000,
						},
					},
					"top_tactic": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.tactic.name", // ✓ mapping engine2
							"size":  1,
						},
					},
					"top_technique": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.technique.name", // ✓ mapping engine2
							"size":  1,
						},
					},
					"tags": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "tags", // ✓ mapping engine2
							"size":  5,
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetCampaigns: %w", err)
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return []model.ThreatCampaign{}, nil
	}
	buckets := tiTermsBuckets(aggs, "by_rule")

	loc, _ := time.LoadLocation("Asia/Jakarta")
	campaigns := make([]model.ThreatCampaign, 0, len(buckets))

	for _, b := range buckets {
		ruleName, _ := b["key"].(string)

		category := tiFirstTermKey(b, "top_category")
		tactic := tiFirstTermKey(b, "top_tactic")
		technique := tiFirstTermKey(b, "top_technique")

		// event.severity: 1=Critical, 2=High, 3=Medium
		minSev := 3
		if ms, ok := b["min_severity"].(map[string]interface{}); ok {
			if v := int(tiFloat(ms["value"])); v > 0 {
				minSev = v
			}
		}

		// Date dari max timestamp
		date := ""
		if ls, ok := b["last_seen"].(map[string]interface{}); ok {
			if ms := tiFloat(ls["value"]); ms > 0 {
				t := time.UnixMilli(int64(ms)).In(loc)
				date = t.Format(time.RFC3339)
			}
		}

		// IOCs: unique source IPs, Victims: unique destination IPs
		iocs := 0
		if us, ok := b["unique_sources"].(map[string]interface{}); ok {
			iocs = int(tiFloat(us["value"]))
		}
		victims := 0
		if ut, ok := b["unique_targets"].(map[string]interface{}); ok {
			victims = int(tiFloat(ut["value"]))
		}

		// Tags: dari field tags di dokumen + tactic/technique jika tersedia
		tags := tiTermKeys(b, "tags")
		if tactic != "" {
			tags = appendUnique(tags, tactic)
		}
		if technique != "" {
			tags = appendUnique(tags, technique)
		}

		// Description: rule.category + tactic (keduanya dari OpenSearch)
		desc := buildTIDescription(category, tactic)

		// Confidence: derived dari event.severity — bukan random, deterministik
		// sev=1(Critical)→90, sev=2(High)→70, sev=3(Medium)→50, else→30
		confidence := tiConfidenceFromSeverity(minSev)

		campaigns = append(campaigns, model.ThreatCampaign{
			Severity:    tiSeverityLabel(minSev),
			Date:        date,
			Title:       ruleName,
			Description: desc,
			Tags:        tags,
			IOCs:        iocs,
			Victims:     victims,
			Confidence:  confidence,
		})
	}
	return campaigns, nil
}

// ─── GetCampaignTrends ────────────────────────────────────────────────────────
// Terms agg pada rule.category dengan sub date_histogram.
// Interval disesuaikan dengan TimeRange.

func (r *ThreatIntelligenceRepositoryImpl) GetCampaignTrends(ctx context.Context, tr model.TimeRange, topN int) ([]model.CampaignTrend, error) {
	gteStr := tiRangeToES(tr)
	ispec := tiIntervalSpec(tr)
	loc, _ := time.LoadLocation("Asia/Jakarta")

	dh := map[string]interface{}{
		"field":         "@timestamp",
		"time_zone":     "Asia/Jakarta",
		"min_doc_count": 0,
	}
	dh[ispec.key] = ispec.value

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{
						"@timestamp": map[string]interface{}{"gte": gteStr, "lte": "now"},
					}},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"exists": map[string]interface{}{"field": "rule.category"}}, // ✓ mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_category": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "rule.category", // ✓ mapping engine2
					"size":  topN,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"over_time": map[string]interface{}{
						"date_histogram": dh,
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetCampaignTrends: %w", err)
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return []model.CampaignTrend{}, nil
	}
	buckets := tiTermsBuckets(aggs, "by_category")

	trends := make([]model.CampaignTrend, 0, len(buckets))
	for _, b := range buckets {
		label, _ := b["key"].(string)
		if label == "" {
			continue
		}

		overTime, ok := b["over_time"].(map[string]interface{})
		if !ok {
			continue
		}
		timeBuckets, ok := overTime["buckets"].([]interface{})
		if !ok {
			continue
		}

		points := make([]model.IntelPoint, 0, len(timeBuckets))
		for _, tb := range timeBuckets {
			tb2, ok := tb.(map[string]interface{})
			if !ok {
				continue
			}
			ms := int64(tiFloat(tb2["key"]))
			t := time.UnixMilli(ms).In(loc)
			points = append(points, model.IntelPoint{
				Timestamp: t.Format(time.RFC3339),
				Count:     int(tiFloat(tb2["doc_count"])),
			})
		}

		trends = append(trends, model.CampaignTrend{
			Label:  label,
			Points: points,
		})
	}

	// Sort by total count desc
	sort.Slice(trends, func(i, j int) bool {
		sumI, sumJ := 0, 0
		for _, p := range trends[i].Points {
			sumI += p.Count
		}
		for _, p := range trends[j].Points {
			sumJ += p.Count
		}
		return sumI > sumJ
	})

	return trends, nil
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

type tiInterval struct {
	key   string
	value string
}

func tiIntervalSpec(tr model.TimeRange) tiInterval {
	switch tr {
	case model.TimeRange1H:
		return tiInterval{"fixed_interval", "5m"}
	case model.TimeRange6H:
		return tiInterval{"fixed_interval", "30m"}
	case model.TimeRange24H:
		return tiInterval{"calendar_interval", "1h"}
	case model.TimeRange7D:
		return tiInterval{"fixed_interval", "12h"}
	case model.TimeRange30D:
		return tiInterval{"calendar_interval", "1d"}
	default:
		return tiInterval{"fixed_interval", "12h"}
	}
}

// tiSeverityLabel maps event.severity integer to string label.
// Selaras dengan overview, active-threats, dan threat-timeline.
func tiSeverityLabel(sev int) string {
	switch sev {
	case 1:
		return "critical"
	case 2:
		return "high"
	case 3:
		return "medium"
	default:
		return "low"
	}
}

// tiConfidenceFromSeverity derives confidence score dari event.severity.
// Deterministik, bukan random: sev=1→90, sev=2→70, sev=3→50, else→30.
func tiConfidenceFromSeverity(sev int) int {
	switch sev {
	case 1:
		return 90
	case 2:
		return 70
	case 3:
		return 50
	default:
		return 30
	}
}

// buildTIDescription menyusun deskripsi dari category dan tactic (keduanya dari OpenSearch).
// Jika keduanya kosong, return empty string — tidak ada string hardcoded.
func buildTIDescription(category, tactic string) string {
	switch {
	case category != "" && tactic != "":
		return fmt.Sprintf("%s via %s", category, tactic)
	case category != "":
		return category
	case tactic != "":
		return tactic
	default:
		return ""
	}
}

// appendUnique menambahkan s ke slice hanya jika belum ada.
func appendUnique(slice []string, s string) []string {
	for _, v := range slice {
		if v == s {
			return slice
		}
	}
	return append(slice, s)
}

// tiCardinality mengambil nilai cardinality aggregation.
func tiCardinality(aggs map[string]interface{}, name string) float64 {
	agg, ok := aggs[name].(map[string]interface{})
	if !ok {
		return 0
	}
	return tiFloat(agg["value"])
}

// tiFilterCount mengambil doc_count dari filter aggregation.
func tiFilterCount(aggs map[string]interface{}, name string) int {
	agg, ok := aggs[name].(map[string]interface{})
	if !ok {
		return 0
	}
	return int(tiFloat(agg["doc_count"]))
}

// tiTermsBuckets mengambil slice bucket dari terms aggregation.
func tiTermsBuckets(aggs map[string]interface{}, name string) []map[string]interface{} {
	agg, ok := aggs[name].(map[string]interface{})
	if !ok {
		return nil
	}
	raw, ok := agg["buckets"].([]interface{})
	if !ok {
		return nil
	}
	buckets := make([]map[string]interface{}, 0, len(raw))
	for _, b := range raw {
		if m, ok := b.(map[string]interface{}); ok {
			buckets = append(buckets, m)
		}
	}
	return buckets
}

// tiFirstTermKey mengambil key string dari bucket pertama sub-agg terms.
func tiFirstTermKey(bucket map[string]interface{}, subAggName string) string {
	sub, ok := bucket[subAggName].(map[string]interface{})
	if !ok {
		return ""
	}
	buckets, ok := sub["buckets"].([]interface{})
	if !ok || len(buckets) == 0 {
		return ""
	}
	first, ok := buckets[0].(map[string]interface{})
	if !ok {
		return ""
	}
	s, _ := first["key"].(string)
	return s
}

// tiTermKeys mengambil semua string key dari sub-agg terms.
func tiTermKeys(bucket map[string]interface{}, subAggName string) []string {
	sub, ok := bucket[subAggName].(map[string]interface{})
	if !ok {
		return []string{}
	}
	buckets, ok := sub["buckets"].([]interface{})
	if !ok {
		return []string{}
	}
	keys := make([]string, 0, len(buckets))
	for _, b := range buckets {
		if m, ok := b.(map[string]interface{}); ok {
			if k, ok := m["key"].(string); ok && k != "" {
				keys = append(keys, k)
			}
		}
	}
	return keys
}

// tiFloat safely converts interface{} to float64.
func tiFloat(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	}
	return 0
}

func (r *ThreatIntelligenceRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex(index),
		r.osClient.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("opensearch error %s: %s", res.Status(), string(body))
	}
	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return result, nil
}
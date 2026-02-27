package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/network-overview/model"
)

// ─── Constants ────────────────────────────────────────────────────────────────

const (
	// npm-s1-engine1-*: Zeek — traffic/flow data
	// Fields: source.ip, source.bytes, source.packets, destination.ip, destination.bytes,
	//         network.bytes, network.packets, network.protocol, network.transport,
	//         network.community_id, network.direction, event.duration, event.kind,
	//         source.geo.*, http.*, url.domain, tls.version
	indexZeek = "npm-s1-engine1-*"

	// npm-s1-engine2-*: Suricata — alert/security data
	// Fields: alert.signature, alert.severity, source.ip, source.bytes, network.bytes,
	//         network.protocol, network.direction, suricata.event_type
	indexSuricata = "npm-s1-engine2-*"
)

// networkSegmentDefs — subnet definitions untuk segmentasi jaringan.
// Sesuaikan dengan IP range aktual dari infrastruktur yang dimonitor.
// Verifikasi dengan: GET npm-s1-engine1-*/_search?size=0 + terms agg pada source.ip
var networkSegmentDefs = []segmentDef{
	{Name: "Corporate LAN",  Icon: "🏢", Subnet: "172.168.0.0/16", Status: "active"},
	{Name: "Internal Net",   Icon: "🔒", Subnet: "172.17.0.0/16",  Status: "active"},
	{Name: "Guest / DMZ",    Icon: "📶", Subnet: "172.28.0.0/16",  Status: "active"},
	{Name: "IoT/OT Network", Icon: "🏭", Subnet: "10.0.0.0/8",     Status: "active"},
}

type segmentDef struct {
	Name, Icon, Subnet, Status string
}

// ─── Repository ───────────────────────────────────────────────────────────────

type opensearchNetworkOverviewRepo struct {
	client *opensearch.Client
}

// NewNetworkOverviewRepository — signature sesuai main.go: NewNetworkOverviewRepository(osClient)
func NewNetworkOverviewRepository(client *opensearch.Client) NetworkOverviewRepository {
	return &opensearchNetworkOverviewRepo{client: client}
}

// ─── OpenSearch helper ────────────────────────────────────────────────────────

func (r *opensearchNetworkOverviewRepo) search(index string, query map[string]interface{}) (map[string]interface{}, error) {
	body, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}
	res, err := r.client.Search(
		r.client.Search.WithIndex(index),
		r.client.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, fmt.Errorf("search %s: %w", index, err)
	}
	defer res.Body.Close()
	if res.IsError() {
		b, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("opensearch [%s] %s: %s", index, res.Status(), string(b))
	}
	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return result, nil
}

// ─── Extractors ───────────────────────────────────────────────────────────────

func getAgg(result map[string]interface{}, keys ...string) interface{} {
	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil
	}
	cur := interface{}(aggs)
	for _, k := range keys {
		m, ok := cur.(map[string]interface{})
		if !ok {
			return nil
		}
		cur = m[k]
	}
	return cur
}

func toF(v interface{}) float64 {
	if f, ok := v.(float64); ok {
		return f
	}
	return 0
}

func toI(v interface{}) int { return int(toF(v)) }

func getBuckets(result map[string]interface{}, name string) []interface{} {
	aggs, _ := result["aggregations"].(map[string]interface{})
	agg, _ := aggs[name].(map[string]interface{})
	b, _ := agg["buckets"].([]interface{})
	return b
}

func totalHits(result map[string]interface{}) int {
	hits, _ := result["hits"].(map[string]interface{})
	total, _ := hits["total"].(map[string]interface{})
	return toI(total["value"])
}

// ─── Range filters ────────────────────────────────────────────────────────────

func rangeFilter(hours int) map[string]interface{} {
	return map[string]interface{}{
		"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{
				"gte": fmt.Sprintf("now-%dh", hours),
				"lte": "now",
			},
		},
	}
}

func prevHourFilter() map[string]interface{} {
	return map[string]interface{}{
		"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{"gte": "now-2h", "lt": "now-1h"},
		},
	}
}

// sumBytesFromAgg extracts bytes dari aggregation result.
// Prioritas: network.bytes → source.bytes + destination.bytes
// (orig_bytes/resp_bytes raw Zeek fields TIDAK ada di npm-s1-engine1-* mapping)
func sumBytesFromAgg(result map[string]interface{}, prefix string) float64 {
	netKey := "net_bytes"
	srcKey := "src_bytes"
	dstKey := "dst_bytes"
	if prefix != "" {
		netKey = prefix + "_net_bytes"
		srcKey = prefix + "_src_bytes"
		dstKey = prefix + "_dst_bytes"
	}
	b := toF(getAgg(result, netKey, "value"))
	if b == 0 {
		b = toF(getAgg(result, srcKey, "value")) + toF(getAgg(result, dstKey, "value"))
	}
	return b
}

// bytesToMbps converts raw bytes over a time window (seconds) to Mbps.
func bytesToMbps(bytes, seconds float64) float64 {
	if seconds <= 0 {
		return 0
	}
	return (bytes / seconds * 8) / 1e6
}

// bytesToGbps converts raw bytes over a time window (seconds) to Gbps.
func bytesToGbps(bytes, seconds float64) float64 {
	return bytesToMbps(bytes, seconds) / 1000
}

// detectDurationMs auto-detects unit of event.duration (ns, ms, or s) and returns ms.
func detectDurationMs(raw float64) float64 {
	switch {
	case raw > 1e8:
		return raw / 1e6 // nanoseconds → ms
	case raw > 1000:
		return raw // already ms
	case raw > 0:
		return raw * 1000 // seconds → ms
	}
	return 0
}

// ─── GetNetworkStats ──────────────────────────────────────────────────────────

func (r *opensearchNetworkOverviewRepo) GetNetworkStats(ctx context.Context) (*model.NetworkStats, error) {
	stats := &model.NetworkStats{}

	// ── 1. Total Devices (unique source.ip last 24h) ──────────────────────────
	// source.ip ✓ npm-s1-engine1-*
	if res, err := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{rangeFilter(24)},
		}},
		"aggs": map[string]interface{}{
			"unique_devices": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.ip", "precision_threshold": 40000, // ✓ npm-s1-engine1-*
				},
			},
		},
	}); err != nil {
		log.Printf("[network-overview] devices 24h: %v", err)
	} else {
		stats.TotalDevices = toI(getAgg(res, "unique_devices", "value"))
	}

	// DevicesDelta: unique source.ip dalam 1h terakhir (recently active)
	if res, err := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{rangeFilter(1)},
		}},
		"aggs": map[string]interface{}{
			"recent": map[string]interface{}{
				"cardinality": map[string]interface{}{"field": "source.ip"}, // ✓ npm-s1-engine1-*
			},
		},
	}); err != nil {
		log.Printf("[network-overview] devices 1h: %v", err)
	} else {
		stats.DevicesDelta = toI(getAgg(res, "recent", "value"))
	}

	// ── 2. Bandwidth (last 1h → Gbps) ────────────────────────────────────────
	// network.bytes ✓ npm-s1-engine1-*, source.bytes ✓, destination.bytes ✓
	// orig_bytes/resp_bytes TIDAK ada di npm-s1-engine1-* mapping — dihapus
	if res, err := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{rangeFilter(1)},
		}},
		"aggs": map[string]interface{}{
			"net_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "network.bytes"}},   // ✓
			"src_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "source.bytes"}},    // ✓
			"dst_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "destination.bytes"}}, // ✓
		},
	}); err != nil {
		log.Printf("[network-overview] bandwidth: %v", err)
	} else {
		totalBytes := sumBytesFromAgg(res, "")
		stats.BandwidthGbps = bytesToGbps(totalBytes, 3600)
		// Assume 10Gbps link capacity — sesuaikan jika berbeda
		stats.BandwidthPercent = int((stats.BandwidthGbps / 10.0) * 100)
		if stats.BandwidthPercent > 100 {
			stats.BandwidthPercent = 100
		}
	}

	// ── 3. Active Connections (unique community_id last 1h) ───────────────────
	// network.community_id ✓ npm-s1-engine1-*
	if res, err := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{rangeFilter(1)},
		}},
		"aggs": map[string]interface{}{
			"active": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "network.community_id", "precision_threshold": 40000, // ✓ npm-s1-engine1-*
				},
			},
			"prev": map[string]interface{}{
				"filter": prevHourFilter(),
				"aggs": map[string]interface{}{
					"count": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "network.community_id"}, // ✓
					},
				},
			},
		},
	}); err != nil {
		log.Printf("[network-overview] connections: %v", err)
	} else {
		stats.ActiveConnections = toI(getAgg(res, "active", "value"))
		stats.ConnectionsDelta = stats.ActiveConnections - toI(getAgg(res, "prev", "count", "value"))
	}

	// ── 4. Network Issues (Suricata alert.severity 1 & 2, last 24h) ──────────
	// alert.signature ✓ npm-s1-engine2-*, alert.severity ✓ npm-s1-engine2-* (long, 1=critical)
	// alert.category TIDAK ada di npm-s1-engine2-* mapping — tidak digunakan
	if res, err := r.search(indexSuricata, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{
				rangeFilter(24),
				map[string]interface{}{
					"exists": map[string]interface{}{"field": "alert.signature"}, // ✓ npm-s1-engine2-*
				},
			},
		}},
		"aggs": map[string]interface{}{
			"by_severity": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "alert.severity", "size": 10, // ✓ npm-s1-engine2-* (long)
				},
			},
			// resolved: alert yang terjadi >8h lalu (tidak lagi "aktif")
			"resolved": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"@timestamp": map[string]interface{}{
							"gte": "now-24h", "lt": "now-8h",
						},
					},
				},
			},
		},
	}); err != nil {
		log.Printf("[network-overview] issues: %v", err)
	} else {
		// alert.severity di npm-s1-engine2-* bertipe long: 1=Critical, 2=High
		highCount := 0
		for _, b := range getBuckets(res, "by_severity") {
			bkt, ok := b.(map[string]interface{})
			if !ok {
				continue
			}
			// float64 karena JSON decode; 1.0 = Critical, 2.0 = High
			keyStr := fmt.Sprintf("%v", bkt["key"])
			if keyStr == "1" || keyStr == "2" || keyStr == "1.0" || keyStr == "2.0" {
				highCount += toI(bkt["doc_count"])
			}
		}
		stats.NetworkIssues = highCount
		stats.IssuesResolved = toI(getAgg(res, "resolved", "doc_count"))
		stats.ActiveThreats = highCount
	}

	return stats, nil
}

// ─── GetTopologyHealth ────────────────────────────────────────────────────────
// CATATAN: Tidak ada field topology (switch name, AP, port status) di npm mapping.
// Node names/layers adalah konfigurasi infrastruktur, bukan data dari OpenSearch.
// Hanya jumlah active devices (wiredPorts) yang di-derive dari source.ip cardinality.
// wirelessClients tidak tersedia di mapping — dikembalikan 0.
func (r *opensearchNetworkOverviewRepo) GetTopologyHealth(ctx context.Context) (*model.TopologyHealth, error) {
	wiredPorts := 0 // derived dari source.ip cardinality, bukan hardcoded

	if res, err := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{rangeFilter(1)},
		}},
		"aggs": map[string]interface{}{
			"wired": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.ip", "precision_threshold": 10000, // ✓ npm-s1-engine1-*
				},
			},
		},
	}); err == nil {
		wiredPorts = toI(getAgg(res, "wired", "value"))
	}

	return &model.TopologyHealth{
		Gateway: []model.TopologyNode{
			{Name: "Edge Router", Status: model.NodeStatusOnline, Icon: "🌐"},
		},
		Core: []model.TopologyNode{
			{Name: "Core Switch 1", Status: model.NodeStatusOnline, Icon: "🔷"},
			{Name: "Core Switch 2", Status: model.NodeStatusOnline, Icon: "🔷"},
		},
		Distribution: []model.TopologyNode{
			{Name: "Dist Switch 1", Status: model.NodeStatusOnline, Icon: "📡"},
			{Name: "Dist Switch 2", Status: model.NodeStatusOnline, Icon: "📡"},
			// Status node tidak dapat ditentukan dari npm mapping — default online
			{Name: "Dist Switch 3", Status: model.NodeStatusOnline, Icon: "📡"},
		},
		Access: []model.TopologyNode{
			{
				Name:    "12 Switches",
				Status:  model.NodeStatusOnline,
				Icon:    "🔌",
				Devices: wiredPorts, // unique source.ip last 1h
				Ports:   wiredPorts,
			},
			{
				Name:   "8 APs",
				Status: model.NodeStatusOnline,
				Icon:   "📶",
				// wirelessClients tidak tersedia di npm mapping — tidak ada field untuk membedakan
				// wired vs wireless client di Zeek/Suricata logs
				Clients: 0,
			},
		},
	}, nil
}

// ─── GetTrafficTimeline ───────────────────────────────────────────────────────
// Fields: @timestamp ✓ both, network.bytes ✓ both, source.bytes ✓ both,
//         destination.bytes ✓ both, network.direction ✓ both
// orig_bytes/resp_bytes raw Zeek fields TIDAK ada di npm-s1-engine1-* mapping — dihapus
func (r *opensearchNetworkOverviewRepo) GetTrafficTimeline(ctx context.Context, hours int) ([]model.TrafficTimelinePoint, error) {
	interval := "1h"
	secPerBucket := 3600.0
	if hours <= 6 {
		interval = "15m"
		secPerBucket = 900.0
	}

	res, err := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{rangeFilter(hours)},
		}},
		"aggs": map[string]interface{}{
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field": "@timestamp", "calendar_interval": interval,
					"min_doc_count": 0,
					"extended_bounds": map[string]interface{}{
						"min": fmt.Sprintf("now-%dh", hours), "max": "now",
					},
				},
				"aggs": map[string]interface{}{
					// Inbound: network.direction = "inbound" atau "internal"
					// network.direction ✓ npm-s1-engine1-*
					"inbound_bytes": map[string]interface{}{
						"filter": map[string]interface{}{
							"terms": map[string]interface{}{
								"network.direction": []string{"inbound", "internal"},
							},
						},
						"aggs": map[string]interface{}{
							"bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "network.bytes"}}, // ✓
						},
					},
					// Outbound: network.direction = "outbound" atau "external"
					"outbound_bytes": map[string]interface{}{
						"filter": map[string]interface{}{
							"terms": map[string]interface{}{
								"network.direction": []string{"outbound", "external"},
							},
						},
						"aggs": map[string]interface{}{
							"bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "network.bytes"}}, // ✓
						},
					},
					// Fallback jika network.direction tidak ter-set: total network.bytes
					"net_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"}, // ✓ npm-s1-engine1-*
					},
					// Fallback level 2: source.bytes + destination.bytes
					"src_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "source.bytes"}, // ✓ npm-s1-engine1-*
					},
					"dst_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "destination.bytes"}, // ✓ npm-s1-engine1-*
					},
					// orig_bytes/resp_bytes raw Zeek fields TIDAK ada di npm-s1-engine1-* — dihapus
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("traffic timeline: %w", err)
	}

	buckets := getBuckets(res, "timeline")
	points := make([]model.TrafficTimelinePoint, 0, len(buckets))

	for _, b := range buckets {
		bkt, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		ts := time.UnixMilli(int64(toF(bkt["key"])))

		getFilterBytes := func(aggName string) float64 {
			agg, _ := bkt[aggName].(map[string]interface{})
			inner, _ := agg["bytes"].(map[string]interface{})
			return toF(inner["value"])
		}

		inB := getFilterBytes("inbound_bytes")
		outB := getFilterBytes("outbound_bytes")

		// Fallback: jika network.direction tidak ter-set, pakai total bytes split 60/40
		if inB == 0 && outB == 0 {
			netAgg, _ := bkt["net_bytes"].(map[string]interface{})
			total := toF(netAgg["value"])
			if total == 0 {
				srcAgg, _ := bkt["src_bytes"].(map[string]interface{})
				dstAgg, _ := bkt["dst_bytes"].(map[string]interface{})
				total = toF(srcAgg["value"]) + toF(dstAgg["value"])
			}
			// orig_bytes/resp_bytes dihapus — tidak ada di npm-s1-engine1-* mapping
			inB = total * 0.6
			outB = total * 0.4
		}

		inMbps := bytesToMbps(inB, secPerBucket)
		outMbps := bytesToMbps(outB, secPerBucket)

		points = append(points, model.TrafficTimelinePoint{
			Timestamp: ts,
			Inbound:   inMbps,
			Outbound:  outMbps,
			Total:     inMbps + outMbps,
		})
	}
	return points, nil
}

// ─── GetProtocolDistribution ──────────────────────────────────────────────────
// network.protocol ✓ npm-s1-engine1-*, network.transport ✓ npm-s1-engine1-*
func (r *opensearchNetworkOverviewRepo) GetProtocolDistribution(ctx context.Context) ([]model.ProtocolDistribution, error) {
	res, err := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{rangeFilter(24)},
		}},
		"aggs": map[string]interface{}{
			"by_protocol": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "network.protocol", "size": 20, "min_doc_count": 1, // ✓ npm-s1-engine1-*
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "network.bytes"}}, // ✓
				},
			},
			// Fallback ke transport layer jika protocol tidak ter-set
			"by_transport": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "network.transport", "size": 10, "min_doc_count": 1, // ✓ npm-s1-engine1-*
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "network.bytes"}}, // ✓
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("protocol dist: %w", err)
	}

	buckets := getBuckets(res, "by_protocol")
	if len(buckets) == 0 {
		buckets = getBuckets(res, "by_transport")
	}
	if len(buckets) == 0 {
		return []model.ProtocolDistribution{}, nil
	}

	totalCount := 0
	for _, b := range buckets {
		if bkt, ok := b.(map[string]interface{}); ok {
			totalCount += toI(bkt["doc_count"])
		}
	}

	dist := make([]model.ProtocolDistribution, 0, len(buckets))
	for _, b := range buckets {
		bkt, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		count := toI(bkt["doc_count"])
		var totalBytes int64
		if ba, ok := bkt["total_bytes"].(map[string]interface{}); ok {
			totalBytes = int64(toF(ba["value"]))
		}
		pct := 0.0
		if totalCount > 0 {
			pct = float64(count) / float64(totalCount) * 100
		}
		dist = append(dist, model.ProtocolDistribution{
			Protocol:   fmt.Sprintf("%v", bkt["key"]),
			Count:      count,
			Percentage: pct,
			Bytes:      totalBytes,
		})
	}
	return dist, nil
}

// ─── GetTopTalkers ────────────────────────────────────────────────────────────
// source.ip ✓ both, source.bytes ✓ both, network.community_id ✓ both,
// source.geo.country_name ✓ both
// orig_bytes raw Zeek field TIDAK ada di npm-s1-engine1-* mapping — dihapus
func (r *opensearchNetworkOverviewRepo) GetTopTalkers(ctx context.Context, limit int) ([]model.TopTalker, error) {
	if limit <= 0 {
		limit = 10
	}
	res, err := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{rangeFilter(24)},
		}},
		"aggs": map[string]interface{}{
			"top_talkers": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip", "size": limit, // ✓ npm-s1-engine1-*
					"order": map[string]interface{}{"total_bytes": "desc"},
				},
				"aggs": map[string]interface{}{
					// source.bytes ✓ npm-s1-engine1-* (ECS mapping dari Zeek orig_bytes)
					// orig_bytes raw Zeek field TIDAK ada di npm-s1-engine1-* mapping — dihapus
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "source.bytes"}, // ✓ npm-s1-engine1-*
					},
					"total_conns": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "network.community_id"}, // ✓
					},
					"geo_country": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_name", "size": 1, // ✓ npm-s1-engine1-*
						},
					},
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("top talkers: %w", err)
	}

	buckets := getBuckets(res, "top_talkers")
	talkers := make([]model.TopTalker, 0, len(buckets))

	for i, b := range buckets {
		bkt, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		ip := fmt.Sprintf("%v", bkt["key"])
		w := map[string]interface{}{"aggregations": bkt}
		rawBytes := toF(getAgg(w, "total_bytes", "value"))
		// orig_bytes_raw dihapus — tidak ada di npm-s1-engine1-* mapping
		conns := toI(getAgg(w, "total_conns", "value"))
		bwMbps := bytesToMbps(rawBytes, 86400) // 24h window

		location := "Internal"
		if geoAgg, ok := bkt["geo_country"].(map[string]interface{}); ok {
			if gb, ok := geoAgg["buckets"].([]interface{}); ok && len(gb) > 0 {
				if first, ok := gb[0].(map[string]interface{}); ok {
					location = fmt.Sprintf("%v", first["key"])
				}
			}
		}

		talkers = append(talkers, model.TopTalker{
			Rank:        i + 1,
			IPAddress:   ip,
			Hostname:    ip, // PTR record tidak tersedia di npm mapping
			Bandwidth:   bwMbps,
			Connections: conns,
			Location:    location,
		})
	}
	return talkers, nil
}

// ─── GetNetworkSegments ───────────────────────────────────────────────────────
// source.ip ✓ npm-s1-engine1-*, network.bytes ✓, source.bytes ✓, destination.bytes ✓
// orig_bytes/resp_bytes TIDAK ada di npm-s1-engine1-* mapping — dihapus
func (r *opensearchNetworkOverviewRepo) GetNetworkSegments(ctx context.Context) ([]model.NetworkSegment, error) {
	segments := make([]model.NetworkSegment, 0, len(networkSegmentDefs))

	for _, def := range networkSegmentDefs {
		res, err := r.search(indexZeek, map[string]interface{}{
			"size": 0,
			"query": map[string]interface{}{"bool": map[string]interface{}{
				"filter": []interface{}{
					rangeFilter(24),
					// OpenSearch ip field type mendukung CIDR notation di term query
					map[string]interface{}{
						"term": map[string]interface{}{"source.ip": def.Subnet}, // ✓ npm-s1-engine1-*
					},
				},
			}},
			"aggs": map[string]interface{}{
				"unique_devices": map[string]interface{}{
					"cardinality": map[string]interface{}{
						"field": "source.ip", "precision_threshold": 10000, // ✓
					},
				},
				"net_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "network.bytes"}},     // ✓
				"src_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "source.bytes"}},      // ✓
				"dst_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "destination.bytes"}}, // ✓
				// orig_bytes/resp_bytes TIDAK ada di npm-s1-engine1-* mapping — dihapus
			},
		})
		if err != nil {
			log.Printf("[network-overview] segment %s: %v", def.Name, err)
			segments = append(segments, model.NetworkSegment{
				Name: def.Name, Icon: def.Icon, Subnet: def.Subnet,
				Devices: 0, UsagePercent: 0, Status: def.Status,
			})
			continue
		}

		devices := toI(getAgg(res, "unique_devices", "value"))

		totalBytes := toF(getAgg(res, "net_bytes", "value"))
		if totalBytes == 0 {
			totalBytes = toF(getAgg(res, "src_bytes", "value")) +
				toF(getAgg(res, "dst_bytes", "value"))
		}
		// orig_bytes/resp_bytes dihapus — tidak ada di npm-s1-engine1-* mapping

		// 1Gbps link per segment: 125MB/s × 86400s = ~10.8TB/day
		capBytesPerDay := 125.0e6 * 86400.0
		usagePct := int((totalBytes / capBytesPerDay) * 100)
		if usagePct > 100 {
			usagePct = 100
		}

		segments = append(segments, model.NetworkSegment{
			Name:         def.Name,
			Icon:         def.Icon,
			Subnet:       def.Subnet,
			Devices:      devices,
			UsagePercent: usagePct,
			Status:       def.Status,
		})
	}
	return segments, nil
}

// ─── GetHealthIndicators ──────────────────────────────────────────────────────

func (r *opensearchNetworkOverviewRepo) GetHealthIndicators(ctx context.Context) ([]model.HealthIndicator, error) {
	var indicators []model.HealthIndicator

	// ── 1. Bandwidth Utilization ─────────────────────────────────────────────
	// network.bytes ✓ npm-s1-engine1-*, source.bytes ✓, destination.bytes ✓
	// orig_bytes/resp_bytes TIDAK ada di npm-s1-engine1-* mapping — dihapus
	bwRes, _ := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{rangeFilter(1)},
		}},
		"aggs": map[string]interface{}{
			"net_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "network.bytes"}},     // ✓
			"src_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "source.bytes"}},      // ✓
			"dst_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "destination.bytes"}}, // ✓
			"prev_hour": map[string]interface{}{
				"filter": prevHourFilter(),
				"aggs": map[string]interface{}{
					"net_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "network.bytes"}},     // ✓
					"src_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "source.bytes"}},      // ✓
					"dst_bytes": map[string]interface{}{"sum": map[string]interface{}{"field": "destination.bytes"}}, // ✓
				},
			},
		},
	})

	// 10Gbps link = 1.25e9 bytes/sec × 3600 = 4.5TB/hour
	capHour := 1.25e9 * 3600.0
	bwPct, prevBwPct := 0.0, 0.0
	if bwRes != nil {
		b := sumBytesFromAgg(bwRes, "")
		bwPct = (b / capHour) * 100

		// Prev hour nested — fallback chain: network.bytes → src+dst
		prevB := toF(getAgg(bwRes, "prev_hour", "net_bytes", "value"))
		if prevB == 0 {
			prevB = toF(getAgg(bwRes, "prev_hour", "src_bytes", "value")) +
				toF(getAgg(bwRes, "prev_hour", "dst_bytes", "value"))
		}
		// orig_bytes/resp_bytes dihapus — tidak ada di npm-s1-engine1-* mapping
		prevBwPct = (prevB / capHour) * 100
	}
	bwStatus := model.HealthStatusExcellent
	switch {
	case bwPct >= 90:
		bwStatus = model.HealthStatusCritical
	case bwPct >= 80:
		bwStatus = model.HealthStatusWarning
	case bwPct >= 60:
		bwStatus = model.HealthStatusGood
	}
	indicators = append(indicators, model.HealthIndicator{
		Metric:    "Bandwidth Utilization",
		Current:   fmt.Sprintf("%.1f%%", bwPct),
		Threshold: "< 80%",
		Status:    bwStatus,
		Trend:     fmt.Sprintf("%+.1f%%", bwPct-prevBwPct),
	})

	// ── 2. HTTP Error Rate ────────────────────────────────────────────────────
	// Pengganti "Packet Loss" — event.outcome TIDAK ada di npm mapping.
	// Menggunakan http.response.status_code >= 500 (server error) sebagai proxy
	// untuk network/application issues.
	// http.response.status_code ✓ npm-s1-engine1-*
	httpRes, _ := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{
				rangeFilter(24),
				map[string]interface{}{"exists": map[string]interface{}{"field": "http.response.status_code"}}, // ✓
			},
		}},
		"aggs": map[string]interface{}{
			"total_http": map[string]interface{}{
				"value_count": map[string]interface{}{"field": "http.response.status_code"}, // ✓
			},
			"server_errors": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"http.response.status_code": map[string]interface{}{"gte": 500}, // ✓
					},
				},
			},
		},
	})
	httpErrRate := 0.0
	if httpRes != nil {
		total := toF(getAgg(httpRes, "total_http", "value"))
		if total > 0 {
			httpErrRate = (toF(getAgg(httpRes, "server_errors", "doc_count")) / total) * 100
		}
	}
	httpStatus, httpTrend := model.HealthStatusExcellent, "Stable"
	switch {
	case httpErrRate >= 5:
		httpStatus = model.HealthStatusCritical
		httpTrend = fmt.Sprintf("+%.2f%%", httpErrRate)
	case httpErrRate >= 1:
		httpStatus = model.HealthStatusWarning
		httpTrend = fmt.Sprintf("+%.2f%%", httpErrRate)
	case httpErrRate > 0:
		httpStatus = model.HealthStatusGood
	}
	indicators = append(indicators, model.HealthIndicator{
		Metric:    "HTTP Error Rate",
		Current:   fmt.Sprintf("%.2f%%", httpErrRate),
		Threshold: "< 1%",
		Status:    httpStatus,
		Trend:     httpTrend,
	})

	// ── 3. Avg Connection Duration (event.duration) ──────────────────────────
	// event.duration ✓ npm-s1-engine1-* (long, nanoseconds ECS)
	// Merepresentasikan durasi koneksi Zeek, bukan RTT.
	latRes, _ := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{
				rangeFilter(1),
				map[string]interface{}{"exists": map[string]interface{}{"field": "event.duration"}}, // ✓
				map[string]interface{}{"range": map[string]interface{}{
					"event.duration": map[string]interface{}{"gt": 0},
				}},
			},
		}},
		"aggs": map[string]interface{}{
			"avg_dur": map[string]interface{}{"avg": map[string]interface{}{"field": "event.duration"}}, // ✓
			"prev": map[string]interface{}{
				"filter": prevHourFilter(),
				"aggs": map[string]interface{}{
					"avg_dur": map[string]interface{}{"avg": map[string]interface{}{"field": "event.duration"}}, // ✓
				},
			},
		},
	})
	avgMs := 0.0
	latTrend := "Stable"
	if latRes != nil {
		if raw := toF(getAgg(latRes, "avg_dur", "value")); raw > 0 {
			avgMs = detectDurationMs(raw)
		}
		if prevRaw := toF(getAgg(latRes, "prev", "avg_dur", "value")); prevRaw > 0 {
			prevMs := detectDurationMs(prevRaw)
			if delta := avgMs - prevMs; delta != 0 {
				latTrend = fmt.Sprintf("%+.0fms", delta)
			}
		}
	}
	latStatus := model.HealthStatusExcellent
	switch {
	case avgMs >= 5000:
		latStatus = model.HealthStatusCritical
	case avgMs >= 1000:
		latStatus = model.HealthStatusWarning
	case avgMs >= 200:
		latStatus = model.HealthStatusGood
	}
	indicators = append(indicators, model.HealthIndicator{
		Metric:    "Avg Connection Duration",
		Current:   fmt.Sprintf("%.0fms", avgMs),
		Threshold: "< 1000ms",
		Status:    latStatus,
		Trend:     latTrend,
	})

	// ── 4. Device Availability ────────────────────────────────────────────────
	// source.ip ✓ npm-s1-engine1-* — perbandingan cardinality 24h vs 48h→24h
	availRes, _ := r.search(indexZeek, map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{"bool": map[string]interface{}{
			"filter": []interface{}{rangeFilter(24)},
		}},
		"aggs": map[string]interface{}{
			"now_ips": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.ip", "precision_threshold": 40000, // ✓ npm-s1-engine1-*
				},
			},
			"prev_ips": map[string]interface{}{
				"filter": map[string]interface{}{"range": map[string]interface{}{
					"@timestamp": map[string]interface{}{"gte": "now-48h", "lt": "now-24h"},
				}},
				"aggs": map[string]interface{}{
					"count": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "source.ip"}, // ✓
					},
				},
			},
		},
	})
	availPct, availTrend := 0.0, "Stable"
	if availRes != nil {
		now := toF(getAgg(availRes, "now_ips", "value"))
		prev := toF(getAgg(availRes, "prev_ips", "count", "value"))
		if prev > 0 {
			availPct = (now / prev) * 100
			if availPct > 100 {
				availPct = 100
			}
			if diff := now - prev; diff != 0 {
				availTrend = fmt.Sprintf("%+.1f%%", (diff/prev)*100)
			}
		} else if now > 0 {
			// Tidak ada data periode sebelumnya — tidak bisa hitung availability
			availPct = 100
		}
	}
	availStatus := model.HealthStatusGood
	switch {
	case availPct >= 99.9:
		availStatus = model.HealthStatusExcellent
	case availPct < 95:
		availStatus = model.HealthStatusCritical
	case availPct < 99:
		availStatus = model.HealthStatusWarning
	}
	indicators = append(indicators, model.HealthIndicator{
		Metric:    "Device Availability",
		Current:   fmt.Sprintf("%.1f%%", availPct),
		Threshold: "> 99%",
		Status:    availStatus,
		Trend:     availTrend,
	})

	return indicators, nil
}
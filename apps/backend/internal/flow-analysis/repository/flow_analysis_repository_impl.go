package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"backend/internal/flow-analysis/model"
)

// ─── Index & field constants ──────────────────────────────────────────────────
//
// Index  : ndr-suricata-*  (sebelumnya s1-engine2-*)
// Filter : event.dataset = "suricata.flow"  (confirmed dari diagnostic sample doc)
//
// Field mapping (confirmed populated):
//   source.ip         : type ip  (sebelumnya src_ip / src_ip.keyword)
//   destination.ip    : type ip  (sebelumnya dest_ip)
//   source.port       : long     (sebelumnya src_port)
//   destination.port  : long     (sebelumnya dest_port)
//   network.transport : keyword  (sebelumnya proto / proto.keyword) — case: "UDP","TCP"
//   network.bytes     : long     (sebelumnya script flow.bytes_toclient+flow.bytes_toserver)
//   source.bytes      : long     (sebelumnya flow.bytes_toserver)
//   destination.bytes : long     (sebelumnya flow.bytes_toclient)
//   source.packets    : long     (sebelumnya flow.pkts_toserver)
//   destination.packets : long   (sebelumnya flow.pkts_toclient)
//   event.duration    : long, ns (sebelumnya flow.age dalam detik → ÷ 1e9)
//   event.start       : date     (sebelumnya flow.start)
//   event.id          : keyword  (sebelumnya flow_id)
//   network.direction : keyword  (tetap sama)

const (
	indexSuricata = "ndr-suricata-*"
	nsToSec       = 1_000_000_000.0 // event.duration nanoseconds → seconds
)

func suricataFlowFilter() map[string]interface{} {
	return map[string]interface{}{
		"term": map[string]interface{}{"event.dataset": "suricata.flow"},
	}
}

func baseFilter(gte, lte string) []interface{} {
	return []interface{}{
		map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": gte, "lte": lte},
			},
		},
		suricataFlowFilter(),
	}
}

type FlowAnalysisRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewFlowAnalysisRepository(osClient *opensearch.Client) FlowAnalysisRepository {
	return &FlowAnalysisRepositoryImpl{osClient: osClient}
}

// ─── Time range helpers ───────────────────────────────────────────────────────

func trToGte(tr model.TimeRange) string {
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
		return "now-1h"
	}
}

func trPrevBounds(tr model.TimeRange) (string, string) {
	switch tr {
	case model.TimeRange1H:
		return "now-2h", "now-1h"
	case model.TimeRange6H:
		return "now-12h", "now-6h"
	case model.TimeRange24H:
		return "now-48h", "now-24h"
	case model.TimeRange7D:
		return "now-14d", "now-7d"
	case model.TimeRange30D:
		return "now-60d", "now-30d"
	default:
		return "now-2h", "now-1h"
	}
}

func histogramInterval(tr model.TimeRange) string {
	switch tr {
	case model.TimeRange1H:
		return "5m"
	case model.TimeRange6H:
		return "15m"
	case model.TimeRange24H:
		return "1h"
	case model.TimeRange7D:
		return "6h"
	case model.TimeRange30D:
		return "1d"
	default:
		return "5m"
	}
}

func getIntervalSeconds(tr model.TimeRange) int {
	switch tr {
	case model.TimeRange1H:
		return 300
	case model.TimeRange6H:
		return 900
	case model.TimeRange24H:
		return 3600
	case model.TimeRange7D:
		return 21600
	case model.TimeRange30D:
		return 86400
	default:
		return 300
	}
}

func trDurationSeconds(tr model.TimeRange) float64 {
	switch tr {
	case model.TimeRange1H:
		return 3600
	case model.TimeRange6H:
		return 21600
	case model.TimeRange24H:
		return 86400
	case model.TimeRange7D:
		return 604800
	case model.TimeRange30D:
		return 2592000
	default:
		return 3600
	}
}

// ─── Stats ────────────────────────────────────────────────────────────────────

func (r *FlowAnalysisRepositoryImpl) GetStats(ctx context.Context, tr model.TimeRange) (*model.FlowStats, error) {
	prevGte, prevLte := trPrevBounds(tr)

	buildQuery := func(gte, lte string) map[string]interface{} {
		return map[string]interface{}{
			"query": map[string]interface{}{
				"bool": map[string]interface{}{
					"filter": baseFilter(gte, lte),
				},
			},
			"size":             0,
			"track_total_hits": true,
			"aggs": map[string]interface{}{
				// flow_count: value_count pada event.id (tidak di-cap 10k)
				"flow_count": map[string]interface{}{
					"value_count": map[string]interface{}{"field": "event.id"},
				},
				// network.bytes: ECS field yang sudah menjumlahkan source+dest bytes
				"total_bytes": map[string]interface{}{
					"sum": map[string]interface{}{"field": "network.bytes"},
				},
				// event.duration dalam nanoseconds; avg → konversi ke detik di Go
				"avg_duration": map[string]interface{}{
					"avg": map[string]interface{}{"field": "event.duration"},
				},
			},
		}
	}

	resCurr, err := r.executeQuery(ctx, buildQuery(trToGte(tr), "now"), indexSuricata)
	if err != nil {
		return nil, err
	}
	resPrev, err := r.executeQuery(ctx, buildQuery(prevGte, prevLte), indexSuricata)
	if err != nil {
		return nil, err
	}

	parseAggs := func(res map[string]interface{}) (flowCount int64, totalBytes int64, avgDurSec float64) {
		aggs, _ := res["aggregations"].(map[string]interface{})
		flowCount = int64(getMetricValue(aggs, "flow_count"))
		totalBytes = int64(getMetricValue(aggs, "total_bytes"))
		avgDurSec = getMetricValue(aggs, "avg_duration") / nsToSec // ns → detik
		return
	}

	durationSec := trDurationSeconds(tr)
	flowCount, totalBytes, avgDuration := parseAggs(resCurr)
	prevFlowCount, prevTotalBytes, prevAvgDuration := parseAggs(resPrev)

	flowsPerSec := float64(flowCount) / durationSec
	prevFlowsPerSec := float64(prevFlowCount) / durationSec

	return &model.FlowStats{
		ActiveFlows:        flowCount,
		FlowsPerSecond:     roundTo(flowsPerSec, 4),
		AvgFlowDuration:    roundTo(avgDuration, 2),
		TotalTrafficBytes:  totalBytes,
		ActiveFlowsChange:  flowCount - prevFlowCount,
		FlowsPerSecChange:  roundTo(flowsPerSec-prevFlowsPerSec, 4),
		AvgDurationChange:  roundTo(avgDuration-prevAvgDuration, 2),
		TotalTrafficChange: totalBytes - prevTotalBytes,
	}, nil
}

// ─── Timeline ─────────────────────────────────────────────────────────────────

func (r *FlowAnalysisRepositoryImpl) GetTimeline(ctx context.Context, tr model.TimeRange) ([]model.FlowTimelinePoint, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":    "@timestamp",
					"interval": histogramInterval(tr),
				},
				"aggs": map[string]interface{}{
					"flow_count": map[string]interface{}{
						"value_count": map[string]interface{}{"field": "event.id"},
					},
					// network.bytes: total bidirectional traffic per bucket
					"bytes_count": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "timeline")
	timeline := make([]model.FlowTimelinePoint, 0, len(buckets))
	intervalSec := getIntervalSeconds(tr)

	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		// Gunakan key_as_string jika ada, fallback ke format dari key ms
		timestamp, _ := bucket["key_as_string"].(string)
		if timestamp == "" {
			if keyVal, ok := bucket["key"].(float64); ok {
				timestamp = time.UnixMilli(int64(keyVal)).Format(time.RFC3339)
			}
		}

		flowCount := int64(getMetricValue(bucket, "flow_count"))
		bytesCount := int64(getMetricValue(bucket, "bytes_count"))
		flowsPerSec := float64(flowCount) / float64(intervalSec)

		timeline = append(timeline, model.FlowTimelinePoint{
			Timestamp:   timestamp,
			FlowCount:   flowCount,
			BytesCount:  bytesCount,
			FlowsPerSec: roundTo(flowsPerSec, 4),
		})
	}
	return timeline, nil
}

// ─── Active Flows ─────────────────────────────────────────────────────────────
// Ambil raw docs dari last 5 menit.
// Semua field sudah ECS — baca langsung dari _source.

func (r *FlowAnalysisRepositoryImpl) GetActiveFlows(ctx context.Context, limit int, filter string) ([]model.ActiveFlow, error) {
	mustFilters := baseFilter("now-5m", "now")

	if filter != "" {
		mustFilters = append(mustFilters, map[string]interface{}{
			"query_string": map[string]interface{}{"query": filter},
		})
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": mustFilters,
			},
		},
		"size": limit,
		"sort": []interface{}{
			map[string]interface{}{"@timestamp": map[string]interface{}{"order": "desc"}},
		},
		"_source": []string{
			"source.ip", "source.port", "source.bytes", "source.packets",
			"destination.ip", "destination.port", "destination.bytes", "destination.packets",
			"network.transport", "network.bytes",
			"event.duration", "event.start",
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	hits, _ := result["hits"].(map[string]interface{})
	hitsList, _ := hits["hits"].([]interface{})
	flows := make([]model.ActiveFlow, 0, len(hitsList))

	for _, hit := range hitsList {
		h, ok := hit.(map[string]interface{})
		if !ok {
			continue
		}
		src, ok := h["_source"].(map[string]interface{})
		if !ok {
			continue
		}

		srcMap, _ := src["source"].(map[string]interface{})
		dstMap, _ := src["destination"].(map[string]interface{})
		netMap, _ := src["network"].(map[string]interface{})
		evMap, _ := src["event"].(map[string]interface{})

		srcIP, _ := srcMap["ip"].(string)
		dstIP, _ := dstMap["ip"].(string)
		proto, _ := netMap["transport"].(string)

		srcPort := 0
		if sp, ok := srcMap["port"].(float64); ok {
			srcPort = int(sp)
		}
		dstPort := 0
		if dp, ok := dstMap["port"].(float64); ok {
			dstPort = int(dp)
		}

		srcBytes := int64(0)
		if v, ok := srcMap["bytes"].(float64); ok {
			srcBytes = int64(v)
		}
		dstBytes := int64(0)
		if v, ok := dstMap["bytes"].(float64); ok {
			dstBytes = int64(v)
		}
		srcPkts := int64(0)
		if v, ok := srcMap["packets"].(float64); ok {
			srcPkts = int64(v)
		}
		dstPkts := int64(0)
		if v, ok := dstMap["packets"].(float64); ok {
			dstPkts = int64(v)
		}

		// event.duration: nanoseconds → seconds
		durationSec := 0.0
		if v, ok := evMap["duration"].(float64); ok {
			durationSec = v / nsToSec
		}

		startTime := ""
		if v, ok := evMap["start"].(string); ok {
			startTime = v
		}

		totalBytes := srcBytes + dstBytes
		if nb, ok := netMap["bytes"].(float64); ok && nb > 0 {
			totalBytes = int64(nb)
		}

		flows = append(flows, model.ActiveFlow{
			SourceIP:   srcIP,
			DestIP:     dstIP,
			Protocol:   proto,
			SourcePort: srcPort,
			DestPort:   dstPort,
			Bytes:      totalBytes,
			Packets:    srcPkts + dstPkts,
			Duration:   roundTo(durationSec, 2),
			StartTime:  startTime,
			Volume:     formatBytes(totalBytes),
		})
	}
	return flows, nil
}

// ─── Size Distribution ────────────────────────────────────────────────────────
// Pakai network.bytes (ECS field langsung, bukan script)

func (r *FlowAnalysisRepositoryImpl) GetSizeDistribution(ctx context.Context, tr model.TimeRange) ([]model.FlowDistribution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"size_ranges": map[string]interface{}{
				"range": map[string]interface{}{
					// network.bytes: ECS, langsung tanpa script
					"field": "network.bytes",
					"ranges": []interface{}{
						map[string]interface{}{"to": 1024, "key": "< 1 KB"},
						map[string]interface{}{"from": 1024, "to": 10240, "key": "1-10 KB"},
						map[string]interface{}{"from": 10240, "to": 102400, "key": "10-100 KB"},
						map[string]interface{}{"from": 102400, "to": 1048576, "key": "100 KB - 1 MB"},
						map[string]interface{}{"from": 1048576, "key": "> 1 MB"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	return parseRangeDistribution(result, "size_ranges"), nil
}

// ─── Duration Distribution ────────────────────────────────────────────────────
// event.duration: nanoseconds → range dalam nanoseconds

func (r *FlowAnalysisRepositoryImpl) GetDurationDistribution(ctx context.Context, tr model.TimeRange) ([]model.FlowDistribution, error) {
	// Threshold dalam nanoseconds (detik × nsToSec)
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"duration_ranges": map[string]interface{}{
				"range": map[string]interface{}{
					"field": "event.duration",
					"ranges": []interface{}{
						map[string]interface{}{"to": 1 * nsToSec, "key": "< 1s"},
						map[string]interface{}{"from": 1 * nsToSec, "to": 10 * nsToSec, "key": "1-10s"},
						map[string]interface{}{"from": 10 * nsToSec, "to": 60 * nsToSec, "key": "10-60s"},
						map[string]interface{}{"from": 60 * nsToSec, "to": 300 * nsToSec, "key": "1-5 min"},
						map[string]interface{}{"from": 300 * nsToSec, "key": "> 5 min"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	return parseRangeDistribution(result, "duration_ranges"), nil
}

// ─── Top Sources ──────────────────────────────────────────────────────────────
// source.ip: type ip — tidak butuh .keyword

func (r *FlowAnalysisRepositoryImpl) GetTopSources(ctx context.Context, tr model.TimeRange, topN int) ([]model.TopSource, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"top_sources": map[string]interface{}{
				"terms": map[string]interface{}{
					// source.ip: type ip, tidak butuh .keyword
					"field": "source.ip",
					"size":  topN,
					"order": map[string]interface{}{"total_bytes": "desc"},
				},
				"aggs": map[string]interface{}{
					"flow_count": map[string]interface{}{
						"value_count": map[string]interface{}{"field": "event.id"},
					},
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
					// event.duration ns → avg, konversi ke detik di Go
					"avg_duration": map[string]interface{}{
						"avg": map[string]interface{}{"field": "event.duration"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "top_sources")
	sources := make([]model.TopSource, 0, len(buckets))

	for i, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		sourceIP := getString(bucket, "key")
		flowCount := int64(getMetricValue(bucket, "flow_count"))
		totalBytes := int64(getMetricValue(bucket, "total_bytes"))
		avgDurSec := getMetricValue(bucket, "avg_duration") / nsToSec

		hostname := fmt.Sprintf("host-%s", sourceIP)
		if len(sourceIP) > 3 {
			hostname = fmt.Sprintf("host-%s", sourceIP[len(sourceIP)-3:])
		}

		sources = append(sources, model.TopSource{
			Rank:        i + 1,
			SourceIP:    sourceIP,
			Hostname:    hostname,
			FlowCount:   flowCount,
			TotalBytes:  totalBytes,
			AvgDuration: roundTo(avgDurSec, 2),
		})
	}
	return sources, nil
}

// ─── Top Dest Ports ───────────────────────────────────────────────────────────
// destination.port: type long — pakai "key" sebagai float64

func (r *FlowAnalysisRepositoryImpl) GetTopDestPorts(ctx context.Context, tr model.TimeRange, topN int) ([]model.TopDestPort, error) {
	portToService := map[int]string{
		80: "HTTP", 443: "HTTPS", 22: "SSH", 21: "FTP",
		25: "SMTP", 53: "DNS", 3306: "MySQL", 5432: "PostgreSQL",
		6379: "Redis", 27017: "MongoDB", 8080: "HTTP-Alt", 8443: "HTTPS-Alt",
		3478: "STUN/TURN",
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"top_ports": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "destination.port",
					"size":  topN,
					"order": map[string]interface{}{"total_bytes": "desc"},
				},
				"aggs": map[string]interface{}{
					"flow_count": map[string]interface{}{
						"value_count": map[string]interface{}{"field": "event.id"},
					},
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{"field": "network.bytes"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	aggs, _ := result["aggregations"].(map[string]interface{})
	totalTraffic := getMetricValue(aggs, "total_traffic")

	buckets := extractBuckets(result, "top_ports")
	ports := make([]model.TopDestPort, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		port := int(getFloat(bucket, "key"))
		service, ok := portToService[port]
		if !ok {
			service = fmt.Sprintf("Port %d", port)
		}

		flowCount := int64(getMetricValue(bucket, "flow_count"))
		totalBytes := int64(getMetricValue(bucket, "total_bytes"))
		trafficPercent := 0.0
		if totalTraffic > 0 {
			trafficPercent = float64(totalBytes) / totalTraffic * 100
		}

		ports = append(ports, model.TopDestPort{
			Port:           port,
			Service:        service,
			FlowCount:      flowCount,
			TotalBytes:     totalBytes,
			TrafficPercent: roundTo(trafficPercent, 2),
		})
	}
	return ports, nil
}

// ─── Flow Patterns (Protocol Distribution) ────────────────────────────────────
// network.transport confirmed: "UDP" (suricata), normalisasi uppercase di Go

func (r *FlowAnalysisRepositoryImpl) GetFlowPatterns(ctx context.Context, tr model.TimeRange) ([]model.FlowPattern, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"protocols": map[string]interface{}{
				"terms": map[string]interface{}{
					// network.transport: keyword, tidak butuh .keyword suffix
					"field": "network.transport",
					"size":  10,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "protocols")
	total := int64(0)
	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		total += int64(getFloat(bucket, "doc_count"))
	}

	patterns := make([]model.FlowPattern, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		patternType := getString(bucket, "key")
		count := int64(getFloat(bucket, "doc_count"))
		percentage := 0.0
		if total > 0 {
			percentage = float64(count) / float64(total) * 100
		}

		patterns = append(patterns, model.FlowPattern{
			PatternType: patternType,
			FlowCount:   count,
			Percentage:  roundTo(percentage, 2),
		})
	}
	return patterns, nil
}

// ─── Direction Distribution ───────────────────────────────────────────────────
// network.direction ada di mapping tapi TIDAK diisi oleh Logstash pipeline Suricata.
//
// Fallback: derive direction dari source.ip menggunakan CIDR matching.
//
// PENTING: OpenSearch `terms` query TIDAK mendukung CIDR notation.
// Hanya `term` (singular) yang bisa match CIDR pada field type `ip`.
// Untuk multiple CIDR ranges, gunakan bool/should dengan term per CIDR.
//
// Logika direction:
//   Outbound = source.ip dalam RFC1918 (internal host initiate koneksi)
//   Inbound  = source.ip bukan RFC1918 DAN destination.ip dalam RFC1918
//   Internal = source.ip RFC1918 DAN destination.ip RFC1918

func internalSrcFilter() map[string]interface{} {
	// bool/should dengan term per CIDR — SATU-SATUNYA cara di OpenSearch
	return map[string]interface{}{
		"bool": map[string]interface{}{
			"should": []interface{}{
				map[string]interface{}{"term": map[string]interface{}{"source.ip": "10.0.0.0/8"}},
				map[string]interface{}{"term": map[string]interface{}{"source.ip": "172.16.0.0/12"}},
				map[string]interface{}{"term": map[string]interface{}{"source.ip": "192.168.0.0/16"}},
			},
			"minimum_should_match": 1,
		},
	}
}

func internalDstFilter() map[string]interface{} {
	return map[string]interface{}{
		"bool": map[string]interface{}{
			"should": []interface{}{
				map[string]interface{}{"term": map[string]interface{}{"destination.ip": "10.0.0.0/8"}},
				map[string]interface{}{"term": map[string]interface{}{"destination.ip": "172.16.0.0/12"}},
				map[string]interface{}{"term": map[string]interface{}{"destination.ip": "192.168.0.0/16"}},
			},
			"minimum_should_match": 1,
		},
	}
}

func (r *FlowAnalysisRepositoryImpl) GetDirectionDistribution(ctx context.Context, tr model.TimeRange) ([]model.FlowDirection, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"directions": map[string]interface{}{
				"filters": map[string]interface{}{
					"filters": map[string]interface{}{
						// Outbound: source internal → destination manapun
						"Outbound": internalSrcFilter(),
						// Inbound: source external → destination internal
						"Inbound": map[string]interface{}{
							"bool": map[string]interface{}{
								"must_not": []interface{}{internalSrcFilter()},
								"must":     []interface{}{internalDstFilter()},
							},
						},
						// Internal: source internal → destination internal (east-west traffic)
						"Internal": map[string]interface{}{
							"bool": map[string]interface{}{
								"must": []interface{}{
									internalSrcFilter(),
									internalDstFilter(),
								},
							},
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return []model.FlowDirection{}, nil
	}

	dirAgg, ok := aggs["directions"].(map[string]interface{})
	if !ok {
		return []model.FlowDirection{}, nil
	}

	buckets, ok := dirAgg["buckets"].(map[string]interface{})
	if !ok {
		return []model.FlowDirection{}, nil
	}

	// Hitung total dari semua buckets
	total := int64(0)
	dirOrder := []string{"Outbound", "Inbound", "Internal"}
	counts := make(map[string]int64)
	for _, dir := range dirOrder {
		if b, ok := buckets[dir].(map[string]interface{}); ok {
			if dc, ok := b["doc_count"].(float64); ok {
				counts[dir] = int64(dc)
				total += int64(dc)
			}
		}
	}

	directions := make([]model.FlowDirection, 0, 3)
	for _, dir := range dirOrder {
		count := counts[dir]
		percent := 0.0
		if total > 0 {
			percent = float64(count) / float64(total) * 100
		}
		directions = append(directions, model.FlowDirection{
			Direction: dir,
			FlowCount: count,
			Percent:   roundTo(percent, 2),
		})
	}
	return directions, nil
}

// ─── Stats Summary ────────────────────────────────────────────────────────────

func (r *FlowAnalysisRepositoryImpl) GetStatsSummary(ctx context.Context) ([]model.FlowStatsSummary, error) {
	stats1h, _ := r.GetStats(ctx, model.TimeRange1H)
	stats24h, _ := r.GetStats(ctx, model.TimeRange24H)

	if stats1h == nil {
		stats1h = &model.FlowStats{}
	}
	if stats24h == nil {
		stats24h = &model.FlowStats{}
	}

	return []model.FlowStatsSummary{
		{
			Metric:        "Active Flows",
			CurrentValue:  fmt.Sprintf("%d", stats1h.ActiveFlows),
			OneHourAvg:    fmt.Sprintf("%d", stats1h.ActiveFlows),
			TwentyFourAvg: fmt.Sprintf("%d", stats24h.ActiveFlows),
		},
		{
			Metric:        "Flows/Second",
			CurrentValue:  fmt.Sprintf("%.4f", stats1h.FlowsPerSecond),
			OneHourAvg:    fmt.Sprintf("%.4f", stats1h.FlowsPerSecond),
			TwentyFourAvg: fmt.Sprintf("%.4f", stats24h.FlowsPerSecond),
		},
		{
			Metric:        "Avg Duration",
			CurrentValue:  fmt.Sprintf("%.2fs", stats1h.AvgFlowDuration),
			OneHourAvg:    fmt.Sprintf("%.2fs", stats1h.AvgFlowDuration),
			TwentyFourAvg: fmt.Sprintf("%.2fs", stats24h.AvgFlowDuration),
		},
		{
			Metric:        "Total Traffic",
			CurrentValue:  formatBytes(stats1h.TotalTrafficBytes),
			OneHourAvg:    formatBytes(stats1h.TotalTrafficBytes),
			TwentyFourAvg: formatBytes(stats24h.TotalTrafficBytes),
		},
	}, nil
}

// ─── Shared helper: parse range agg buckets ───────────────────────────────────

func parseRangeDistribution(result map[string]interface{}, aggName string) []model.FlowDistribution {
	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return []model.FlowDistribution{}
	}
	rangesAgg, ok := aggs[aggName].(map[string]interface{})
	if !ok {
		return []model.FlowDistribution{}
	}
	rawBuckets, ok := rangesAgg["buckets"].([]interface{})
	if !ok {
		return []model.FlowDistribution{}
	}

	total := int64(0)
	for _, b := range rawBuckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		total += int64(getFloat(bucket, "doc_count"))
	}

	dist := make([]model.FlowDistribution, 0, len(rawBuckets))
	for _, b := range rawBuckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		category := getString(bucket, "key")
		count := int64(getFloat(bucket, "doc_count"))
		percent := 0.0
		if total > 0 {
			percent = float64(count) / float64(total) * 100
		}
		dist = append(dist, model.FlowDistribution{
			Category: category,
			Count:    count,
			Percent:  roundTo(percent, 2),
		})
	}
	return dist
}

// ─── OpenSearch client ────────────────────────────────────────────────────────

func (r *FlowAnalysisRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("error encoding query: %w", err)
	}

	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex(index),
		r.osClient.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, fmt.Errorf("error executing search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("search error: %s - %s", res.Status(), string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}
	return result, nil
}

// ─── Utilities ────────────────────────────────────────────────────────────────

func extractBuckets(result map[string]interface{}, aggName string) []interface{} {
	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil
	}
	agg, ok := aggs[aggName].(map[string]interface{})
	if !ok {
		return nil
	}
	buckets, _ := agg["buckets"].([]interface{})
	return buckets
}

func getMetricValue(bucket map[string]interface{}, metricName string) float64 {
	if bucket == nil {
		return 0
	}
	metric, ok := bucket[metricName].(map[string]interface{})
	if !ok {
		return 0
	}
	val, _ := metric["value"].(float64)
	return val
}

func getFloat(m map[string]interface{}, key string) float64 {
	if m == nil {
		return 0
	}
	v, _ := m[key].(float64)
	return v
}

func getString(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	v, _ := m[key].(string)
	return v
}

func safeBucketToMap(b interface{}) (map[string]interface{}, bool) {
	if b == nil {
		return nil, false
	}
	bucket, ok := b.(map[string]interface{})
	return bucket, ok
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

func roundTo(val float64, precision int) float64 {
	ratio := 1.0
	for i := 0; i < precision; i++ {
		ratio *= 10
	}
	return float64(int(val*ratio+0.5)) / ratio
}
package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"backend/internal/bandwidth-analysis/model"
)

// ─── Index constants ──────────────────────────────────────────────────────────
const (
	// ndr-suricata-* untuk flow events
	indexSuricata = "ndr-suricata-*"
	// ndr-zeek-* untuk conn events
	indexZeek = "ndr-zeek-*"
	// Combined untuk query lintas sumber
	indexBoth = "ndr-suricata-*,ndr-zeek-*"
)

// ─── Event filter helpers ─────────────────────────────────────────────────────
//
// PENTING: suricata.event_type tidak pernah diisi oleh Logstash pipeline.
// Discriminator yang benar ada di event.dataset:
//   - Suricata flow events → event.dataset = "suricata.flow"
//   - Zeek conn events     → event.dataset = "zeek.conn"
//
// Bytes fields (ECS, confirmed populated):
//   - source.bytes      = bytes dikirim oleh source (upload/outbound)
//   - destination.bytes = bytes diterima oleh destination (download/inbound)
//   - network.bytes     = total bytes (source.bytes + destination.bytes)

// suricataFlowFilter filter untuk Suricata flow events (confirmed dari sample doc).
func suricataFlowFilter() map[string]interface{} {
	return map[string]interface{}{
		"term": map[string]interface{}{
			"event.dataset": "suricata.flow",
		},
	}
}

// zeekConnFilter filter untuk Zeek connection events (confirmed dari sample doc).
func zeekConnFilter() map[string]interface{} {
	return map[string]interface{}{
		"term": map[string]interface{}{
			"event.dataset": "zeek.conn",
		},
	}
}

// bothFlowFilter filter untuk combined query (suricata flow + zeek conn).
func bothFlowFilter() map[string]interface{} {
	return map[string]interface{}{
		"terms": map[string]interface{}{
			"event.dataset": []string{"suricata.flow", "zeek.conn"},
		},
	}
}

type BandwidthAnalysisRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewBandwidthAnalysisRepository(osClient *opensearch.Client) *BandwidthAnalysisRepositoryImpl {
	return &BandwidthAnalysisRepositoryImpl{osClient: osClient}
}

func (r *BandwidthAnalysisRepositoryImpl) GetBandwidthAnalysis(ctx context.Context, tr model.TimeRange) (*model.BandwidthAnalysisData, error) {
	stats, err := r.getStats(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting bandwidth stats: %w", err)
	}

	timeline, err := r.getTimeline(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting timeline: %w", err)
	}

	interfaces, err := r.getInterfaces(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting interfaces: %w", err)
	}

	protocolDist, err := r.getProtocolDistribution(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting protocol distribution: %w", err)
	}

	appDist, err := r.getApplicationDistribution(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting application distribution: %w", err)
	}

	topTalkers, err := r.getTopTalkers(ctx, tr, 5)
	if err != nil {
		return nil, fmt.Errorf("error getting top talkers: %w", err)
	}

	hourlyPattern, err := r.getHourlyPattern(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting hourly pattern: %w", err)
	}

	weeklyCompare, err := r.getWeeklyComparison(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting weekly comparison: %w", err)
	}

	return &model.BandwidthAnalysisData{
		Stats:           *stats,
		Timeline:        timeline,
		Interfaces:      interfaces,
		ProtocolDist:    protocolDist,
		ApplicationDist: appDist,
		TopTalkers:      topTalkers,
		HourlyPattern:   hourlyPattern,
		WeeklyCompare:   weeklyCompare,
		LastUpdate:      time.Now(),
	}, nil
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
		return "now-7d"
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
		return "now-14d", "now-7d"
	}
}

func histogramInterval(tr model.TimeRange) string {
	switch tr {
	case model.TimeRange1H:
		return "5m"
	case model.TimeRange6H:
		return "30m"
	case model.TimeRange24H:
		return "1h"
	case model.TimeRange7D:
		return "6h"
	case model.TimeRange30D:
		return "1d"
	default:
		return "6h"
	}
}

// ─── Stats ────────────────────────────────────────────────────────────────────
// Query ke ndr-suricata-* + ndr-zeek-* (combined).
// Filter: event.dataset in ["suricata.flow","zeek.conn"]
// Bytes: source.bytes (upload), destination.bytes (download), network.bytes (total)

func (r *BandwidthAnalysisRepositoryImpl) getStats(ctx context.Context, tr model.TimeRange) (*model.BandwidthStats, error) {
	prevGte, prevLte := trPrevBounds(tr)
	const CAPACITY_MBPS = 1250.0

	buildQuery := func(gte, lte string) map[string]interface{} {
		return map[string]interface{}{
			"query": map[string]interface{}{
				"bool": map[string]interface{}{
					"must": []interface{}{
						map[string]interface{}{
							"range": map[string]interface{}{
								"@timestamp": map[string]interface{}{"gte": gte, "lte": lte},
							},
						},
						bothFlowFilter(),
					},
				},
			},
			"size": 0,
			"aggs": map[string]interface{}{
				"hourly": map[string]interface{}{
					"date_histogram": map[string]interface{}{
						"field":    "@timestamp",
						"interval": "1h",
					},
					"aggs": map[string]interface{}{
						"bytes_in": map[string]interface{}{
							"sum": map[string]interface{}{"field": "destination.bytes"},
						},
						"bytes_out": map[string]interface{}{
							"sum": map[string]interface{}{"field": "source.bytes"},
						},
					},
				},
				"total_in": map[string]interface{}{
					"sum": map[string]interface{}{"field": "destination.bytes"},
				},
				"total_out": map[string]interface{}{
					"sum": map[string]interface{}{"field": "source.bytes"},
				},
			},
		}
	}

	resCurr, err := r.executeQuery(ctx, buildQuery(trToGte(tr), "now"), indexBoth)
	if err != nil {
		return nil, err
	}
	resPrev, err := r.executeQuery(ctx, buildQuery(prevGte, prevLte), indexBoth)
	if err != nil {
		return nil, err
	}

	aggs, ok := getAggregations(resCurr)
	if !ok || aggs == nil {
		return emptyStats(CAPACITY_MBPS), nil
	}

	totalIn := getMetricValue(aggs, "total_in")
	totalOut := getMetricValue(aggs, "total_out")
	totalBytes := int64(totalIn + totalOut)

	prevTotalBytes := int64(0)
	if prevAggs, prevOk := getAggregations(resPrev); prevOk && prevAggs != nil {
		prevTotalBytes = int64(getMetricValue(prevAggs, "total_in") + getMetricValue(prevAggs, "total_out"))
	}

	totalChangePct := 0.0
	if prevTotalBytes > 0 {
		totalChangePct = float64(totalBytes-prevTotalBytes) / float64(prevTotalBytes) * 100
	}

	buckets := extractBuckets(resCurr, "hourly")
	var peakBytes float64
	var peakTime string
	var sumBucketBytes float64

	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		bucketTotal := getMetricValue(bucket, "bytes_in") + getMetricValue(bucket, "bytes_out")
		sumBucketBytes += bucketTotal
		if bucketTotal > peakBytes {
			peakBytes = bucketTotal
			if keyVal, ok := bucket["key"].(float64); ok {
				peakTime = time.UnixMilli(int64(keyVal)).Format("15:04")
			}
		}
	}

	hourCount := len(buckets)
	if hourCount == 0 {
		hourCount = 1
	}

	bytesToMbps := func(bytesPerHour float64) float64 {
		return (bytesPerHour * 8) / 3600 / 1_000_000
	}

	avgBytesPerHour := sumBucketBytes / float64(hourCount)
	peakMbps := bytesToMbps(peakBytes)
	avgMbps := bytesToMbps(avgBytesPerHour)
	uploadMbps := bytesToMbps(totalOut / float64(hourCount))
	downloadMbps := bytesToMbps(totalIn / float64(hourCount))

	return &model.BandwidthStats{
		CurrentBandwidthMbps:  avgMbps,
		CapacityMbps:          CAPACITY_MBPS,
		UtilizationPercent:    (avgMbps / CAPACITY_MBPS) * 100,
		PeakBandwidthMbps:     peakMbps,
		PeakTime:              peakTime,
		AvgUtilizationPercent: (avgMbps / CAPACITY_MBPS) * 100,
		AvgChangePercent:      0,
		TotalTrafficBytes:     totalBytes,
		TotalChangePercent:    totalChangePct,
		UploadMbps:            uploadMbps,
		DownloadMbps:          downloadMbps,
	}, nil
}

func emptyStats(capacity float64) *model.BandwidthStats {
	return &model.BandwidthStats{
		CapacityMbps: capacity,
		PeakTime:     "N/A",
	}
}

// ─── Timeline ─────────────────────────────────────────────────────────────────

func (r *BandwidthAnalysisRepositoryImpl) getTimeline(ctx context.Context, tr model.TimeRange) ([]model.TimelinePoint, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
						},
					},
					bothFlowFilter(),
				},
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
					"bytes_in": map[string]interface{}{
						"sum": map[string]interface{}{"field": "destination.bytes"},
					},
					"bytes_out": map[string]interface{}{
						"sum": map[string]interface{}{"field": "source.bytes"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexBoth)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "timeline")
	points := make([]model.TimelinePoint, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		keyVal, ok := bucket["key"].(float64)
		if !ok {
			continue
		}
		points = append(points, model.TimelinePoint{
			Timestamp: time.UnixMilli(int64(keyVal)),
			InBytes:   int64(getMetricValue(bucket, "bytes_in")),
			OutBytes:  int64(getMetricValue(bucket, "bytes_out")),
		})
	}
	return points, nil
}

// ─── Interfaces ───────────────────────────────────────────────────────────────
// Group by observer.product — confirmed populated:
//   ndr-suricata-*: "Sentrione IDS/IPS"
//   ndr-zeek-*:     "Sentrione Security Monitoring"

func (r *BandwidthAnalysisRepositoryImpl) getInterfaces(ctx context.Context) ([]model.InterfaceStat, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": "now-5m", "lte": "now"},
						},
					},
					bothFlowFilter(),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"interfaces": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "observer.product",
					"size":  10,
				},
				"aggs": map[string]interface{}{
					"bytes_in": map[string]interface{}{
						"sum": map[string]interface{}{"field": "destination.bytes"},
					},
					"bytes_out": map[string]interface{}{
						"sum": map[string]interface{}{"field": "source.bytes"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexBoth)
	if err != nil {
		return nil, err
	}

	const CAPACITY_MBPS = 1250.0
	buckets := extractBuckets(result, "interfaces")
	ifaces := make([]model.InterfaceStat, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		name, ok := bucket["key"].(string)
		if !ok {
			continue
		}

		inBytes := int64(getMetricValue(bucket, "bytes_in"))
		outBytes := int64(getMetricValue(bucket, "bytes_out"))
		totalBytes := inBytes + outBytes
		currentMbps := float64(totalBytes*8) / 300 / 1_000_000
		utilizationPct := (currentMbps / CAPACITY_MBPS) * 100

		status := "up"
		if currentMbps < 1 {
			status = "down"
		}

		ifaces = append(ifaces, model.InterfaceStat{
			Name:            name,
			Label:           name,
			Status:          status,
			CurrentMbps:     currentMbps,
			InTrafficBytes:  inBytes,
			OutTrafficBytes: outBytes,
			UtilizationPct:  utilizationPct,
			ErrorRate:       0,
		})
	}
	return ifaces, nil
}

// ─── Protocol Distribution ────────────────────────────────────────────────────
// network.transport confirmed populated: "UDP" (suricata), "udp" (zeek)

func (r *BandwidthAnalysisRepositoryImpl) getProtocolDistribution(ctx context.Context, tr model.TimeRange) ([]model.ProtocolShare, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
						},
					},
					bothFlowFilter(),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"protocols": map[string]interface{}{
				"terms": map[string]interface{}{
					// network.transport confirmed populated: "UDP" (suricata), "udp" (zeek)
					// Normalisasi uppercase/lowercase dilakukan di Go setelah hasil diterima
					"field": "network.transport",
					"size":  8,
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexBoth)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "protocols")
	// Merge uppercase/lowercase (suricata="UDP", zeek="udp")
	merged := make(map[string]int64)
	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		proto, ok := bucket["key"].(string)
		if !ok {
			continue
		}
		// Normalise ke uppercase
		key := proto
		for i, c := range proto {
			if c >= 'a' && c <= 'z' {
				key = proto[:i] + string(c-32) + proto[i+1:]
			}
		}
		merged[key] += int64(getMetricValue(bucket, "total_bytes"))
	}

	dist := make([]model.ProtocolShare, 0, len(merged))
	for proto, byt := range merged {
		dist = append(dist, model.ProtocolShare{Protocol: proto, Bytes: byt})
	}
	return dist, nil
}

// ─── Application Distribution ─────────────────────────────────────────────────
// destination.port confirmed populated (e.g. port 22105 di sample doc suricata).

func (r *BandwidthAnalysisRepositoryImpl) getApplicationDistribution(ctx context.Context, tr model.TimeRange) ([]model.AppShare, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
						},
					},
					bothFlowFilter(),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"ports": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "destination.port",
					"size":  10,
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexBoth)
	if err != nil {
		return nil, err
	}

	portToApp := map[int]string{
		443: "HTTPS", 80: "HTTP", 53: "DNS", 22: "SSH",
		8443: "HTTPS-Alt", 3306: "MySQL", 5432: "PostgreSQL",
		6379: "Redis", 27017: "MongoDB", 25: "SMTP",
		465: "SMTPS", 110: "POP3", 143: "IMAP", 3478: "STUN/TURN",
	}

	buckets := extractBuckets(result, "ports")
	dist := make([]model.AppShare, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		portFloat, ok := bucket["key"].(float64)
		if !ok {
			continue
		}
		port := int(portFloat)
		name, exists := portToApp[port]
		if !exists {
			name = fmt.Sprintf("Port %d", port)
		}
		dist = append(dist, model.AppShare{
			Application: name,
			Bytes:       int64(getMetricValue(bucket, "total_bytes")),
		})
	}
	return dist, nil
}

// ─── Top Talkers ──────────────────────────────────────────────────────────────
// source.ip confirmed populated (type ip, tidak perlu .keyword).
// Sessions count by event.id (confirmed populated di kedua index).

func (r *BandwidthAnalysisRepositoryImpl) getTopTalkers(ctx context.Context, tr model.TimeRange, topN int) ([]model.TopTalker, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
						},
					},
					bothFlowFilter(),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"top_ips": map[string]interface{}{
				"terms": map[string]interface{}{
					// source.ip: type ip — tidak butuh .keyword
					"field": "source.ip",
					"size":  topN,
					"order": map[string]interface{}{"total_bytes": "desc"},
				},
				"aggs": map[string]interface{}{
					"bytes_in": map[string]interface{}{
						"sum": map[string]interface{}{"field": "destination.bytes"},
					},
					"bytes_out": map[string]interface{}{
						"sum": map[string]interface{}{"field": "source.bytes"},
					},
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
					// event.id confirmed di kedua index
					"sessions": map[string]interface{}{
						"value_count": map[string]interface{}{"field": "event.id"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexBoth)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "top_ips")
	talkers := make([]model.TopTalker, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		ip, ok := bucket["key"].(string)
		if !ok {
			continue
		}
		talkers = append(talkers, model.TopTalker{
			IP:            ip,
			Hostname:      fmt.Sprintf("host-%s", ip),
			TotalBytes:    int64(getMetricValue(bucket, "total_bytes")),
			UploadBytes:   int64(getMetricValue(bucket, "bytes_out")),
			DownloadBytes: int64(getMetricValue(bucket, "bytes_in")),
			Sessions:      int(getMetricValue(bucket, "sessions")),
		})
	}
	return talkers, nil
}

// ─── Hourly Pattern ───────────────────────────────────────────────────────────

func (r *BandwidthAnalysisRepositoryImpl) getHourlyPattern(ctx context.Context) ([]model.HourlyBucket, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": "now-24h", "lte": "now"},
						},
					},
					bothFlowFilter(),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"hours": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":    "@timestamp",
					"interval": "1h",
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexBoth)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "hours")
	pattern := make([]model.HourlyBucket, 0, 24)
	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		keyVal, ok := bucket["key"].(float64)
		if !ok {
			continue
		}
		ts := time.UnixMilli(int64(keyVal))
		pattern = append(pattern, model.HourlyBucket{
			Hour:  ts.Hour(),
			Bytes: int64(getMetricValue(bucket, "total_bytes")),
		})
	}
	return pattern, nil
}

// ─── Weekly Comparison ────────────────────────────────────────────────────────

func (r *BandwidthAnalysisRepositoryImpl) getWeeklyComparison(ctx context.Context) ([]model.DailyTotal, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": "now-7d", "lte": "now"},
						},
					},
					bothFlowFilter(),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"days": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":    "@timestamp",
					"interval": "1d",
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexBoth)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "days")
	days := make([]model.DailyTotal, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		keyVal, ok := bucket["key"].(float64)
		if !ok {
			continue
		}
		ts := time.UnixMilli(int64(keyVal))
		days = append(days, model.DailyTotal{
			DayLabel: ts.Format("Mon"),
			Bytes:    int64(getMetricValue(bucket, "total_bytes")),
		})
	}
	return days, nil
}

// ─── OpenSearch client ────────────────────────────────────────────────────────

func (r *BandwidthAnalysisRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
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

func getFloat(m map[string]interface{}, key string) float64 {
	v, _ := m[key].(float64)
	return v
}

func getMetricValue(bucket map[string]interface{}, metricName string) float64 {
	metric, ok := bucket[metricName].(map[string]interface{})
	if !ok {
		return 0
	}
	return getFloat(metric, "value")
}

func getAggregations(result map[string]interface{}) (map[string]interface{}, bool) {
	if result == nil {
		return nil, false
	}
	aggs, ok := result["aggregations"].(map[string]interface{})
	return aggs, ok
}

func safeBucketToMap(b interface{}) (map[string]interface{}, bool) {
	if b == nil {
		return nil, false
	}
	bucket, ok := b.(map[string]interface{})
	return bucket, ok
}
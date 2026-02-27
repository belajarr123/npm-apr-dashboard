package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"backend/internal/latency/model"
)

// ─── Index & field constants ──────────────────────────────────────────────────
//
// Index   : ndr-zeek-* (sebelumnya s1-engine1-*)
// Filter  : event.dataset = "zeek.conn"  (confirmed dari diagnostic sample doc)
// Latency : event.duration (ECS, type long, unit: NANOSECONDS)
//           → convert ke ms dengan membagi 1_000_000 di sisi Go.
//           Field "rtt" Zeek native tidak ada di ECS mapping ndr-zeek-*.
//
// Confirmed populated dari sample doc:
//   event.duration : 35157030761957 (ns)
//   event.dataset  : "zeek.conn"
//   source.ip / destination.ip / destination.port : ECS, type ip/long
//   network.bytes  : ECS, type long

const (
	indexZeek           = "ndr-zeek-*"
	datasetZeekConn     = "zeek.conn"
	nsToMs          = 1_000_000.0 // event.duration nanoseconds → milliseconds
)

// zeekConnFilter filter untuk Zeek connection events.
func zeekConnFilter() map[string]interface{} {
	return map[string]interface{}{
		"term": map[string]interface{}{
			"event.dataset": datasetZeekConn,
		},
	}
}

type LatencyRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewLatencyRepository(osClient *opensearch.Client) LatencyRepository {
	return &LatencyRepositoryImpl{osClient: osClient}
}

func (r *LatencyRepositoryImpl) GetLatencyData(ctx context.Context, tr model.TimeRange) (*model.LatencyData, error) {
	stats, err := r.getStats(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting latency stats: %w", err)
	}

	timeline, err := r.getTimeline(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting timeline: %w", err)
	}

	distribution, err := r.getDistribution(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting distribution: %w", err)
	}

	percentiles, err := r.getPercentiles(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting percentiles: %w", err)
	}

	endpoints, err := r.getEndpoints(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting endpoints: %w", err)
	}

	heatmap, err := r.getHeatmap(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting heatmap: %w", err)
	}

	trends, err := r.getTrends(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("error getting trends: %w", err)
	}

	return &model.LatencyData{
		Stats:        *stats,
		Timeline:     timeline,
		Distribution: distribution,
		Percentiles:  percentiles,
		Endpoints:    endpoints,
		Heatmap:      heatmap,
		Trends:       trends,
		LastUpdate:   time.Now().Format(time.RFC3339),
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
		return "now-24h"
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
		return "now-48h", "now-24h"
	}
}

func histogramInterval(tr model.TimeRange) string {
	switch tr {
	case model.TimeRange1H:
		return "1m"
	case model.TimeRange6H:
		return "5m"
	case model.TimeRange24H:
		return "30m"
	case model.TimeRange7D:
		return "6h"
	case model.TimeRange30D:
		return "1d"
	default:
		return "30m"
	}
}

// baseFilter menggabungkan time range + event.dataset filter + duration > 0.
// event.duration > 0 menggantikan rtt > 0 dari kode lama.
func baseFilter(gte, lte string) []map[string]interface{} {
	return []map[string]interface{}{
		{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": gte, "lte": lte},
			},
		},
		zeekConnFilter(),
		{
			// Hanya ambil koneksi yang punya durasi valid (> 0 ns)
			"range": map[string]interface{}{
				"event.duration": map[string]interface{}{"gt": 0},
			},
		},
	}
}

// ─── Stats ────────────────────────────────────────────────────────────────────
// Aggregasi avg/max/percentile/extended_stats pada event.duration (ns).
// Hasil dibagi nsToMs sebelum dikembalikan ke model.

func (r *LatencyRepositoryImpl) getStats(ctx context.Context, tr model.TimeRange) (*model.LatencyStats, error) {
	prevGte, prevLte := trPrevBounds(tr)

	buildQuery := func(gte, lte string, withExtended bool) map[string]interface{} {
		aggs := map[string]interface{}{
			"avg_dur": map[string]interface{}{
				"avg": map[string]interface{}{"field": "event.duration"},
			},
			"max_dur": map[string]interface{}{
				"max": map[string]interface{}{"field": "event.duration"},
			},
			"percentiles": map[string]interface{}{
				"percentiles": map[string]interface{}{
					"field":    "event.duration",
					"percents": []float64{50, 75, 95, 99},
				},
			},
		}
		if withExtended {
			aggs["stats_extended"] = map[string]interface{}{
				"extended_stats": map[string]interface{}{"field": "event.duration"},
			}
		}
		return map[string]interface{}{
			"query": map[string]interface{}{
				"bool": map[string]interface{}{
					"filter": baseFilter(gte, lte),
				},
			},
			"size": 0,
			"aggs": aggs,
		}
	}

	resCurr, err := r.executeQuery(ctx, buildQuery(trToGte(tr), "now", true), indexZeek)
	if err != nil {
		return nil, err
	}
	resPrev, err := r.executeQuery(ctx, buildQuery(prevGte, prevLte, false), indexZeek)
	if err != nil {
		return nil, err
	}

	aggs, ok := resCurr["aggregations"].(map[string]interface{})
	if !ok {
		return &model.LatencyStats{}, nil
	}

	// Convert ns → ms
	avgLatency := getMetricValue(aggs, "avg_dur") / nsToMs
	maxLatency := getMetricValue(aggs, "max_dur") / nsToMs

	p95Latency := 0.0
	if percAgg, ok := aggs["percentiles"].(map[string]interface{}); ok {
		if values, ok := percAgg["values"].(map[string]interface{}); ok {
			if v, ok := values["95.0"].(float64); ok {
				p95Latency = v / nsToMs
			}
		}
	}

	// Jitter dari std_deviation event.duration (convert ns → ms)
	jitter := 0.0
	if statsAgg, ok := aggs["stats_extended"].(map[string]interface{}); ok {
		if sd, ok := statsAgg["std_deviation"].(float64); ok {
			jitter = sd / nsToMs
		}
	}

	// Comparison dengan periode sebelumnya
	avgChange, p95Change := 0.0, 0.0
	if prevAggs, ok := resPrev["aggregations"].(map[string]interface{}); ok {
		prevAvg := getMetricValue(prevAggs, "avg_dur") / nsToMs
		if prevAvg > 0 {
			avgChange = ((avgLatency - prevAvg) / prevAvg) * 100
		}
		prevP95 := 0.0
		if percAgg, ok := prevAggs["percentiles"].(map[string]interface{}); ok {
			if values, ok := percAgg["values"].(map[string]interface{}); ok {
				if v, ok := values["95.0"].(float64); ok {
					prevP95 = v / nsToMs
				}
			}
		}
		if prevP95 > 0 {
			p95Change = ((p95Latency - prevP95) / prevP95) * 100
		}
	}

	return &model.LatencyStats{
		AvgLatency: roundTo(avgLatency, 2),
		P95Latency: roundTo(p95Latency, 2),
		MaxLatency: roundTo(maxLatency, 2),
		Jitter:     roundTo(jitter, 2),
		AvgChange:  roundTo(avgChange, 2),
		P95Change:  roundTo(p95Change, 2),
	}, nil
}

// ─── Timeline ─────────────────────────────────────────────────────────────────

func (r *LatencyRepositoryImpl) getTimeline(ctx context.Context, tr model.TimeRange) ([]model.LatencyPoint, error) {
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
					"avg_dur": map[string]interface{}{
						"avg": map[string]interface{}{"field": "event.duration"},
					},
					"std_dev": map[string]interface{}{
						"extended_stats": map[string]interface{}{"field": "event.duration"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexZeek)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "timeline")
	points := make([]model.LatencyPoint, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		keyVal, ok := bucket["key"].(float64)
		if !ok {
			continue
		}

		latency := getMetricValue(bucket, "avg_dur") / nsToMs

		jitter := 0.0
		if sdAgg, ok := bucket["std_dev"].(map[string]interface{}); ok {
			if sd, ok := sdAgg["std_deviation"].(float64); ok {
				jitter = sd / nsToMs
			}
		}

		points = append(points, model.LatencyPoint{
			Timestamp: time.UnixMilli(int64(keyVal)).Format(time.RFC3339),
			Latency:   roundTo(latency, 2),
			Jitter:    roundTo(jitter, 2),
		})
	}
	return points, nil
}

// ─── Distribution ─────────────────────────────────────────────────────────────
// Range filter dalam nanoseconds (threshold ms × nsToMs).

func (r *LatencyRepositoryImpl) getDistribution(ctx context.Context, tr model.TimeRange) ([]model.LatencyDistribution, error) {
	// Threshold in nanoseconds (ms × 1_000_000)
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"latency_ranges": map[string]interface{}{
				"range": map[string]interface{}{
					"field": "event.duration",
					"ranges": []map[string]interface{}{
						{"to": 10 * nsToMs},                             // < 10ms (Excellent)
						{"from": 10 * nsToMs, "to": 50 * nsToMs},       // 10–50ms (Good)
						{"from": 50 * nsToMs, "to": 100 * nsToMs},      // 50–100ms (Fair)
						{"from": 100 * nsToMs, "to": 200 * nsToMs},     // 100–200ms (Poor)
						{"from": 200 * nsToMs},                          // > 200ms (Critical)
					},
				},
			},
			"total": map[string]interface{}{
				"value_count": map[string]interface{}{"field": "event.duration"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexZeek)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return []model.LatencyDistribution{}, nil
	}

	total := getMetricValue(aggs, "total")
	if total == 0 {
		total = 1
	}

	rangeLabels := []string{"< 10ms", "10-50ms", "50-100ms", "100-200ms", "> 200ms"}
	dist := make([]model.LatencyDistribution, 0, 5)

	if rangesAgg, ok := aggs["latency_ranges"].(map[string]interface{}); ok {
		if buckets, ok := rangesAgg["buckets"].([]interface{}); ok {
			for i, b := range buckets {
				bucket, ok := safeBucketToMap(b)
				if !ok {
					continue
				}
				count := int64(0)
				if dc, ok := bucket["doc_count"].(float64); ok {
					count = int64(dc)
				}
				label := "Unknown"
				if i < len(rangeLabels) {
					label = rangeLabels[i]
				}
				dist = append(dist, model.LatencyDistribution{
					Range:   label,
					Count:   count,
					Percent: roundTo(float64(count)/total*100, 1),
				})
			}
		}
	}
	return dist, nil
}

// ─── Percentiles ──────────────────────────────────────────────────────────────

func (r *LatencyRepositoryImpl) getPercentiles(ctx context.Context, tr model.TimeRange) ([]model.LatencyPercentile, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"percentiles": map[string]interface{}{
				"percentiles": map[string]interface{}{
					"field":    "event.duration",
					"percents": []float64{50, 75, 95, 99, 99.9},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexZeek)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return []model.LatencyPercentile{}, nil
	}

	percentileLabels := map[string]string{
		"50.0": "P50 (Median)",
		"75.0": "P75",
		"95.0": "P95",
		"99.0": "P99",
		"99.9": "P99.9",
	}

	out := make([]model.LatencyPercentile, 0, len(percentileLabels))
	if percAgg, ok := aggs["percentiles"].(map[string]interface{}); ok {
		if values, ok := percAgg["values"].(map[string]interface{}); ok {
			for key, label := range percentileLabels {
				if raw, ok := values[key].(float64); ok {
					val := raw / nsToMs // convert ns → ms
					status := "Good"
					switch {
					case val > 200:
						status = "Poor"
					case val > 100:
						status = "Fair"
					case val < 20:
						status = "Excellent"
					}
					out = append(out, model.LatencyPercentile{
						Percentile: label,
						Latency:    roundTo(val, 2),
						Status:     status,
					})
				}
			}
		}
	}
	return out, nil
}

// ─── Endpoints ────────────────────────────────────────────────────────────────
// Group by destination.ip (ECS, type ip — confirmed populated).

func (r *LatencyRepositoryImpl) getEndpoints(ctx context.Context, tr model.TimeRange) ([]model.EndpointLatency, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": append(baseFilter(trToGte(tr), "now"),
					map[string]interface{}{
						"exists": map[string]interface{}{"field": "destination.ip"},
					},
				),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"endpoints": map[string]interface{}{
				"terms": map[string]interface{}{
					// destination.ip: type ip — tidak butuh .keyword
					"field": "destination.ip",
					"size":  10,
					"order": map[string]interface{}{"avg_dur": "desc"},
				},
				"aggs": map[string]interface{}{
					"avg_dur": map[string]interface{}{
						"avg": map[string]interface{}{"field": "event.duration"},
					},
					"min_dur": map[string]interface{}{
						"min": map[string]interface{}{"field": "event.duration"},
					},
					"max_dur": map[string]interface{}{
						"max": map[string]interface{}{"field": "event.duration"},
					},
					"std_dev": map[string]interface{}{
						"extended_stats": map[string]interface{}{"field": "event.duration"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexZeek)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "endpoints")
	endpoints := make([]model.EndpointLatency, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		endpoint, ok := bucket["key"].(string)
		if !ok {
			continue
		}

		// Convert ns → ms
		avgRTT := getMetricValue(bucket, "avg_dur") / nsToMs
		minRTT := getMetricValue(bucket, "min_dur") / nsToMs
		maxRTT := getMetricValue(bucket, "max_dur") / nsToMs

		jitter := 0.0
		if sdAgg, ok := bucket["std_dev"].(map[string]interface{}); ok {
			if sd, ok := sdAgg["std_deviation"].(float64); ok {
				jitter = sd / nsToMs
			}
		}

		status := "Healthy"
		switch {
		case avgRTT > 200:
			status = "Critical"
		case avgRTT > 100:
			status = "Degraded"
		case avgRTT > 50:
			status = "Warning"
		}

		endpoints = append(endpoints, model.EndpointLatency{
			Endpoint:   endpoint,
			Type:       "Network",
			CurrentRTT: roundTo(avgRTT, 2),
			AvgRTT:     roundTo(avgRTT, 2),
			MinRTT:     roundTo(minRTT, 2),
			MaxRTT:     roundTo(maxRTT, 2),
			Jitter:     roundTo(jitter, 2),
			Status:     status,
		})
	}
	return endpoints, nil
}

// ─── Heatmap ──────────────────────────────────────────────────────────────────

func (r *LatencyRepositoryImpl) getHeatmap(ctx context.Context, tr model.TimeRange) ([]model.HeatmapRow, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_time": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":    "@timestamp",
					"interval": "1h",
				},
				"aggs": map[string]interface{}{
					"avg_dur": map[string]interface{}{
						"avg": map[string]interface{}{"field": "event.duration"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexZeek)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "by_time")
	rows := make([]model.HeatmapRow, 0)

	cellsPerRow := 6
	currentRow := model.HeatmapRow{Cells: []float64{}}

	for i, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}

		avgMs := getMetricValue(bucket, "avg_dur") / nsToMs
		currentRow.Cells = append(currentRow.Cells, roundTo(avgMs, 1))

		if len(currentRow.Cells) >= cellsPerRow || i == len(buckets)-1 {
			if keyVal, ok := bucket["key"].(float64); ok {
				currentRow.TimeRange = time.UnixMilli(int64(keyVal)).Format("15:04")
			}
			rows = append(rows, currentRow)
			currentRow = model.HeatmapRow{Cells: []float64{}}
		}
	}
	return rows, nil
}

// ─── Trends ───────────────────────────────────────────────────────────────────

func (r *LatencyRepositoryImpl) getTrends(ctx context.Context, tr model.TimeRange) ([]model.LatencyTrend, error) {
	periods := []struct {
		label    string
		gte      string
		prevGte  string
		prevLte  string
	}{
		{"Last Hour", "now-1h", "now-2h", "now-1h"},
		{"Last 6 Hours", "now-6h", "now-12h", "now-6h"},
		{"Last 24 Hours", "now-24h", "now-48h", "now-24h"},
		{"Last 7 Days", "now-7d", "now-14d", "now-7d"},
	}

	trends := make([]model.LatencyTrend, 0, len(periods))

	for _, p := range periods {
		buildQ := func(gte, lte string) map[string]interface{} {
			return map[string]interface{}{
				"query": map[string]interface{}{
					"bool": map[string]interface{}{
						"filter": baseFilter(gte, lte),
					},
				},
				"size": 0,
				"aggs": map[string]interface{}{
					"avg_dur": map[string]interface{}{
						"avg": map[string]interface{}{"field": "event.duration"},
					},
				},
			}
		}

		resCurr, err := r.executeQuery(ctx, buildQ(p.gte, "now"), indexZeek)
		if err != nil {
			continue
		}
		resPrev, err := r.executeQuery(ctx, buildQ(p.prevGte, p.prevLte), indexZeek)
		if err != nil {
			continue
		}

		aggsCurr, ok := resCurr["aggregations"].(map[string]interface{})
		if !ok {
			continue
		}

		avgCurr := getMetricValue(aggsCurr, "avg_dur") / nsToMs
		change := 0.0

		if aggsPrev, ok := resPrev["aggregations"].(map[string]interface{}); ok {
			avgPrev := getMetricValue(aggsPrev, "avg_dur") / nsToMs
			if avgPrev > 0 {
				change = ((avgCurr - avgPrev) / avgPrev) * 100
			}
		}

		trends = append(trends, model.LatencyTrend{
			Period: p.label,
			Value:  roundTo(avgCurr, 2),
			Change: roundTo(change, 2),
		})
	}
	return trends, nil
}

// ─── OpenSearch client ────────────────────────────────────────────────────────

func (r *LatencyRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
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
	metric, ok := bucket[metricName].(map[string]interface{})
	if !ok {
		return 0
	}
	val, _ := metric["value"].(float64)
	return val
}

func safeBucketToMap(b interface{}) (map[string]interface{}, bool) {
	if b == nil {
		return nil, false
	}
	bucket, ok := b.(map[string]interface{})
	return bucket, ok
}

func roundTo(val float64, precision int) float64 {
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return 0
	}
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}
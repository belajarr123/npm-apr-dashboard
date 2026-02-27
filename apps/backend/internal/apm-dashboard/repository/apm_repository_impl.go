package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"backend/internal/apm-dashboard/model"
)

type APMRepository struct {
	client *opensearch.Client
}

// Internal structs for intermediate data processing
type UXMetricsInternal struct {
	PageLoadTime    int64
	TimeToInteract  int64
	FirstContentful int64
	ApdexScore      float64
}

type ResourceUsageInternal struct {
	CPU     int
	Memory  int
	Disk    int
	Network int
}

type ResponseTimeData struct {
	Timestamp time.Time
	Average   int64
	P95       int64
	P99       int64 // P99 tersimpan terpisah untuk ResponseTimeline
}

type ErrorDistributionInternal struct {
	ErrorType  string
	Count      int
	Percentage float64
}

func NewAPMRepository(client *opensearch.Client) *APMRepository {
	return &APMRepository{
		client: client,
	}
}

func (r *APMRepository) GetAPMDashboard(ctx context.Context) (*model.APMDashboard, error) {
	stats, err := r.GetAPMStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting APM stats: %w", err)
	}

	appHealth, err := r.GetApplicationHealth(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting application health: %w", err)
	}

	topTrans, err := r.GetTopTransactions(ctx, 10)
	if err != nil {
		return nil, fmt.Errorf("error getting top transactions: %w", err)
	}

	extServices, err := r.GetExternalServices(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting external services: %w", err)
	}

	uxMetrics, err := r.GetUXMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting UX metrics: %w", err)
	}

	resourceUsage, err := r.GetResourceUsage(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting resource usage: %w", err)
	}

	respTimeline, err := r.GetResponseTimeline(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting response timeline: %w", err)
	}

	errorDist, err := r.GetErrorDistribution(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting error distribution: %w", err)
	}

	throughput, err := r.GetThroughput(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting throughput: %w", err)
	}

	recentErrors, err := r.GetRecentErrors(ctx, 20)
	if err != nil {
		recentErrors = []model.ErrorEntry{}
	}

	dbPerf, err := r.GetDatabasePerformance(ctx)
	if err != nil {
		dbPerf = []model.DatabasePerf{}
	}

	uxMetricsSlice := []model.UXMetric{}
	if uxMetrics != nil {
		// UX metrics dari event.duration apm-s1-engine1-*
		// calculateUXPercentage: semakin kecil durasi semakin baik (berbeda dari resource)
		uxMetricsSlice = []model.UXMetric{
			{
				Name:        "Apdex Score",
				Value:       int64(uxMetrics.ApdexScore * 1000), // simpan sebagai integer, frontend bagi 1000 untuk dapat 0.94
				Percentage:  int(uxMetrics.ApdexScore * 100),
				Description: fmt.Sprintf("%.2f", uxMetrics.ApdexScore), // format desimal untuk display
				Status:      getApdexStatus(uxMetrics.ApdexScore),
			},
			{
				Name:        "Page Load Time",
				Value:       uxMetrics.PageLoadTime,
				Percentage:  calculateUXPercentage(uxMetrics.PageLoadTime, 3000),
				Description: formatDurationMs(uxMetrics.PageLoadTime), // format: "1.8s" atau "850ms"
				Status:      getStatusFromDuration(uxMetrics.PageLoadTime),
			},
			{
				Name:        "Time to Interactive",
				Value:       uxMetrics.TimeToInteract,
				Percentage:  calculateUXPercentage(uxMetrics.TimeToInteract, 5000),
				Description: formatDurationMs(uxMetrics.TimeToInteract),
				Status:      getStatusFromDuration(uxMetrics.TimeToInteract),
			},
			{
				Name:        "First Contentful Paint",
				Value:       uxMetrics.FirstContentful,
				Percentage:  calculateUXPercentage(uxMetrics.FirstContentful, 2000),
				Description: formatDurationMs(uxMetrics.FirstContentful),
				Status:      getStatusFromDuration(uxMetrics.FirstContentful),
			},
		}
	}

	resourceUsageSlice := []model.ResourceUsage{}
	if resourceUsage != nil {
		resourceUsageSlice = []model.ResourceUsage{
			{
				Name:       "CPU",
				Percentage: resourceUsage.CPU,
				Detail:     fmt.Sprintf("%d%%", resourceUsage.CPU),
				Value:      float64(resourceUsage.CPU),
				Total:      100,
			},
			{
				Name:       "Memory",
				Percentage: resourceUsage.Memory,
				Detail:     fmt.Sprintf("%d%%", resourceUsage.Memory),
				Value:      float64(resourceUsage.Memory),
				Total:      100,
			},
			{
				Name:       "Disk",
				Percentage: resourceUsage.Disk,
				Detail:     fmt.Sprintf("%d%%", resourceUsage.Disk),
				Value:      float64(resourceUsage.Disk),
				Total:      100,
			},
			{
				Name:       "Network",
				Percentage: resourceUsage.Network,
				Detail:     fmt.Sprintf("%d%%", resourceUsage.Network),
				Value:      float64(resourceUsage.Network),
				Total:      100,
			},
		}
	}

	respTimelineSlice := []model.ResponseTimeline{}
	for _, rt := range respTimeline {
		respTimelineSlice = append(respTimelineSlice, model.ResponseTimeline{
			Timestamp:   rt.Timestamp,
			AvgResponse: rt.Average,
			P95Response: rt.P95,
			P99Response: rt.P99, // P99 dari percentiles_response
		})
	}

	errorDistSlice := []model.ErrorDistribution{}
	for _, ed := range errorDist {
		errorDistSlice = append(errorDistSlice, model.ErrorDistribution{
			ErrorType: ed.ErrorType,
			Count:     ed.Count,
		})
	}

	dashboard := &model.APMDashboard{
		Stats:               stats,
		ApplicationHealth:   appHealth,
		TopTransactions:     topTrans,
		ExternalServices:    extServices,
		UXMetrics:           uxMetricsSlice,
		ResourceUsage:       resourceUsageSlice,
		ResponseTimeline:    respTimelineSlice,
		ErrorDistribution:   errorDistSlice,
		Throughput:          throughput,
		RecentErrors:        recentErrors,
		DatabasePerformance: dbPerf,
		LastUpdate:          time.Now(),
	}

	return dashboard, nil
}

// query ke apm-s1-engine2-* — alert.severity hanya ada di engine2 (Suricata)
func (r *APMRepository) GetAPMStats(ctx context.Context) (*model.APMStats, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-1h/m",
								"lte": "now/m",
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"avg_response": map[string]interface{}{
				"avg": map[string]interface{}{
					"field": "event.duration",
				},
			},
			// error_rate: alert.severity dari apm-s1-engine2-* (1=Critical, 2=High) sebagai proxy
			"error_rate": map[string]interface{}{
				"filter": map[string]interface{}{
					"terms": map[string]interface{}{
						"alert.severity": []int{1, 2},
					},
				},
			},
			// active_users: cardinality source.ip — ✓ apm-s1-engine2-*
			"active_users": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field":               "source.ip",
					"precision_threshold": 40000,
				},
			},
			"prev_hour": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"@timestamp": map[string]interface{}{
							"gte": "now-2h/m",
							"lt":  "now-1h/m",
						},
					},
				},
				"aggs": map[string]interface{}{
					"avg_resp": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.duration",
						},
					},
					"errors": map[string]interface{}{
						"filter": map[string]interface{}{
							"terms": map[string]interface{}{
								"alert.severity": []int{1, 2},
							},
						},
					},
					"prev_users": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "source.ip",
						},
					},
				},
			},
		},
		"track_total_hits": true,
	}

	// query ke apm-s1-engine2-* — alert.severity hanya ada di engine2 (Suricata)
	result, err := r.executeQuery(ctx, query, "apm-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("error executing GetAPMStats query: %w", err)
	}

	aggs := getAggregations(result)
	totalHits := getTotalHits(result)

	// event.duration di ECS adalah nanoseconds, konversi ke milliseconds
	avgResp := nsToMs(int64(getFloatValue(aggs, "avg_response", "value")))
	errorCount := int(getFloatValue(aggs, "error_rate", "doc_count"))
	activeUsers := int(getFloatValue(aggs, "active_users", "value"))

	errorRate := 0.0
	if totalHits > 0 {
		errorRate = float64(errorCount) / float64(totalHits) * 100
	}
	overallHealth := 100 - errorRate

	prevHour := getMapValue(aggs, "prev_hour")
	prevResp := nsToMs(int64(getFloatValue(prevHour, "avg_resp", "value")))
	prevErrors := int(getFloatValue(prevHour, "errors", "doc_count"))
	prevUsers := int(getFloatValue(prevHour, "prev_users", "value"))

	prevTotal := getFloatValue(prevHour, "doc_count")
	prevErrorRate := 0.0
	if prevTotal > 0 {
		prevErrorRate = float64(prevErrors) / prevTotal * 100
	}

	stats := &model.APMStats{
		OverallHealth:    overallHealth,
		HealthChange:     overallHealth - (100 - prevErrorRate),
		AvgResponseTime:  avgResp,
		ResponseChange:   prevResp - avgResp,
		ErrorRate:        errorRate,
		ErrorRateChange:  errorRate - prevErrorRate,
		ActiveUsers:      activeUsers,
		ActiveUserChange: activeUsers - prevUsers,
	}

	return stats, nil
}

// GetApplicationHealth berdasarkan url.domain sebagai identifikasi endpoint/service.
// url.domain ✓ apm-s1-engine1-* (Zeek/APM).
// alert.severity TIDAK ada di engine1 — "healthy" didefinisikan dari
// http.response.status_code < 400 (HTTP 1xx/2xx/3xx = success).
func (r *APMRepository) GetApplicationHealth(ctx context.Context) ([]model.ApplicationHealth, error) {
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
					// Hanya HTTP traffic dengan url.domain — ✓ apm-s1-engine1-*
					{
						"exists": map[string]interface{}{
							"field": "url.domain",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"services": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "url.domain", // ✓ apm-s1-engine1-*
					"size":  10,
				},
				"aggs": map[string]interface{}{
					// healthy_requests: http.response.status_code < 400 (2xx/3xx = sukses).
					// alert.severity TIDAK ada di apm-s1-engine1-* — tidak boleh dipakai di sini.
					"healthy_requests": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"http.response.status_code": map[string]interface{}{
									"gte": 100,
									"lt":  400, // ✓ apm-s1-engine1-*
								},
							},
						},
					},
					"last_check": map[string]interface{}{
						"max": map[string]interface{}{
							"field": "@timestamp",
						},
					},
				},
			},
		},
	}

	// apm-s1-engine1-*: url.domain dan http.response.status_code tersedia di Zeek/APM mapping
	result, err := r.executeQuery(ctx, query, "apm-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("error executing GetApplicationHealth query: %w", err)
	}

	aggs := getAggregations(result)
	buckets := getBuckets(aggs, "services")

	apps := make([]model.ApplicationHealth, 0, len(buckets))
	for _, bucket := range buckets {
		name := getStringValue(bucket, "key")
		total := int(getFloatValue(bucket, "doc_count"))
		healthyCount := int(getFloatValue(bucket, "healthy_requests", "doc_count"))

		uptime := 0.0
		if total > 0 {
			uptime = float64(healthyCount) / float64(total) * 100
		}

		lastCheckMs := int64(getFloatValue(bucket, "last_check", "value"))
		lastCheck := time.Unix(lastCheckMs/1000, 0)

		status := "healthy"
		if uptime < 99.0 {
			status = "warning"
		}
		if uptime < 95.0 {
			status = "critical"
		}

		apps = append(apps, model.ApplicationHealth{
			Name:      name,
			Status:    status,
			Uptime:    uptime,
			LastCheck: lastCheck,
		})
	}

	return apps, nil
}

// GetTopTransactions: group by url.path (endpoint HTTP) dari apm-s1-engine1-*
// url.path ada di kedua mapping dan merepresentasikan endpoint HTTP
func (r *APMRepository) GetTopTransactions(ctx context.Context, limit int) ([]model.TopTransaction, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-1h/m",
								"lte": "now/m",
							},
						},
					},
					// Hanya HTTP traffic yang punya url.path
					{
						"exists": map[string]interface{}{
							"field": "url.path",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"transactions": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "url.path",
					"size":  limit,
					"order": map[string]string{
						"_count": "desc",
					},
				},
				"aggs": map[string]interface{}{
					"avg_duration": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.duration",
						},
					},
					// P95 dan P99 dalam satu percentiles aggregation
					"percentiles_duration": map[string]interface{}{
						"percentiles": map[string]interface{}{
							"field":    "event.duration",
							"percents": []int{95, 99},
						},
					},
					// error proxy: http.response.status_code >= 400 — ✓ apm-s1-engine1-*
					// Gunakan http.response.status_code >= 400 sebagai proxy error
					"error_count": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"http.response.status_code": map[string]interface{}{
									"gte": 400,
								},
							},
						},
					},
				},
			},
		},
	}

	// url.path ✓ apm-s1-engine1-* (Zeek/APM) — HTTP connection data
	result, err := r.executeQuery(ctx, query, "apm-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("error executing GetTopTransactions query: %w", err)
	}

	aggs := getAggregations(result)
	buckets := getBuckets(aggs, "transactions")

	transactions := make([]model.TopTransaction, 0, len(buckets))
	for _, bucket := range buckets {
		name := getStringValue(bucket, "key")
		rpm := int(getFloatValue(bucket, "doc_count"))
		// event.duration (long, nanoseconds ECS) → milliseconds
		avgDuration := nsToMs(int64(getFloatValue(bucket, "avg_duration", "value")))

		// P95 dari percentiles_duration
		percMap := getMapValue(bucket, "percentiles_duration", "values")
		p95Duration := nsToMs(int64(getFloatValue(percMap, "95.0")))

		errorCount := int(getFloatValue(bucket, "error_count", "doc_count"))

		errorRate := 0.0
		if rpm > 0 {
			errorRate = float64(errorCount) / float64(rpm) * 100
		}

		apdex := calculateApdex(avgDuration)

		transactions = append(transactions, model.TopTransaction{
			Name:            name,
			RequestsPerMin:  rpm,
			AvgResponseTime: avgDuration,
			AvgResponse:     avgDuration,
			P95ResponseTime: p95Duration,
			P95Latency:      p95Duration,
			ErrorRate:       errorRate,
			Apdex:           apdex,
			ApdexScore:      apdex,
			Status:          getStatusFromDuration(avgDuration),
		})
	}

	return transactions, nil
}

// GetExternalServices: group by url.domain dari apm-s1-engine1-*
// url.domain ada di kedua mapping dan lebih bermakna dari raw IP
func (r *APMRepository) GetExternalServices(ctx context.Context) ([]model.ExternalService, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-1h/m",
								"lte": "now/m",
							},
						},
					},
					// Hanya traffic dengan domain tujuan yang teridentifikasi
					{
						"exists": map[string]interface{}{
							"field": "url.domain",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"services": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "url.domain",
					"size":  10,
				},
				"aggs": map[string]interface{}{
					"avg_response": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.duration",
						},
					},
					// error proxy: http.response.status_code >= 400 — ✓ apm-s1-engine1-*
					"error_count": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"http.response.status_code": map[string]interface{}{
									"gte": 400,
								},
							},
						},
					},
				},
			},
		},
	}

	// url.domain ✓ apm-s1-engine1-* (Zeek/APM) — HTTP connection data
	result, err := r.executeQuery(ctx, query, "apm-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("error executing GetExternalServices query: %w", err)
	}

	aggs := getAggregations(result)
	buckets := getBuckets(aggs, "services")

	services := make([]model.ExternalService, 0, len(buckets))
	for _, bucket := range buckets {
		name := getStringValue(bucket, "key")
		callCount := int(getFloatValue(bucket, "doc_count"))
		avgLatency := nsToMs(int64(getFloatValue(bucket, "avg_response", "value")))
		errorCount := int(getFloatValue(bucket, "error_count", "doc_count"))

		errorRate := 0.0
		if callCount > 0 {
			errorRate = float64(errorCount) / float64(callCount) * 100
		}

		services = append(services, model.ExternalService{
			Service:        name,
			RequestsPerMin: callCount,
			AvgLatency:     avgLatency,
			SuccessRate:    100.0 - errorRate,
			Status:         getStatusFromDuration(avgLatency),
		})
	}

	return services, nil
}

// GetUXMetrics: Apdex, Page Load Time, TTI, FCP dari event.duration (apm-s1-engine1-*)
// Sesuai HTML referensi: Apdex, Page Load Time, Time to Interactive, First Contentful Paint
func (r *APMRepository) GetUXMetrics(ctx context.Context) (*UXMetricsInternal, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-1h/m",
								"lte": "now/m",
							},
						},
					},
					// Hanya HTTP traffic
					{
						"exists": map[string]interface{}{
							"field": "event.duration",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			// Page Load Time: avg event.duration semua request
			"page_load": map[string]interface{}{
				"avg": map[string]interface{}{
					"field": "event.duration",
				},
			},
			// Time to Interactive: P75 event.duration (lebih lambat dari avg → proxy TTI)
			"time_to_interactive": map[string]interface{}{
				"percentiles": map[string]interface{}{
					"field":    "event.duration",
					"percents": []int{75},
				},
			},
			// First Contentful Paint: P25 event.duration (request-response cepat pertama)
			"first_contentful": map[string]interface{}{
				"percentiles": map[string]interface{}{
					"field":    "event.duration",
					"percents": []int{25},
				},
			},
			// Apdex: hitung dari threshold 500ms
			"apdex_satisfied": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"event.duration": map[string]interface{}{
							"lte": 500000000, // 500ms dalam nanoseconds
						},
					},
				},
			},
			"apdex_tolerating": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"event.duration": map[string]interface{}{
							"gt":  500000000,  // > 500ms
							"lte": 2000000000, // <= 2s
						},
					},
				},
			},
			"total_requests": map[string]interface{}{
				"value_count": map[string]interface{}{
					"field": "event.duration",
				},
			},
		},
	}

	// url.path dan event.duration ada di kedua mapping, query zeek untuk HTTP
	result, err := r.executeQuery(ctx, query, "apm-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("error executing GetUXMetrics query: %w", err)
	}

	aggs := getAggregations(result)

	pageLoad := int64(getFloatValue(aggs, "page_load", "value"))

	ttiMap := getMapValue(aggs, "time_to_interactive", "values")
	timeToInteract := int64(getFloatValue(ttiMap, "75.0"))

	fcpMap := getMapValue(aggs, "first_contentful", "values")
	firstContentful := int64(getFloatValue(fcpMap, "25.0"))

	// Hitung Apdex: (satisfied + tolerating/2) / total
	satisfied := getFloatValue(aggs, "apdex_satisfied", "doc_count")
	tolerating := getFloatValue(aggs, "apdex_tolerating", "doc_count")
	total := getFloatValue(aggs, "total_requests", "value")

	apdex := 0.0
	if total > 0 {
		apdex = (satisfied + tolerating/2) / total
		if apdex > 1.0 {
			apdex = 1.0
		}
	}

	// Convert nanoseconds ke milliseconds jika perlu
	// event.duration di mapping bertipe long, asumsikan nanoseconds (konvensi ECS)
	toMs := func(ns int64) int64 {
		if ns > 1000000 {
			return ns / 1000000
		}
		return ns
	}

	return &UXMetricsInternal{
		PageLoadTime:    toMs(pageLoad),
		TimeToInteract:  toMs(timeToInteract),
		FirstContentful: toMs(firstContentful),
		ApdexScore:      apdex,
	}, nil
}

// GetResourceUsage — hanya network.bytes tersedia di mapping (CPU/Memory/Disk tidak ada)
// CPU/Memory/Disk tidak tersedia di mapping, hanya network.bytes yang bisa dihitung
func (r *APMRepository) GetResourceUsage(ctx context.Context) (*ResourceUsageInternal, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-5m",
								"lte": "now",
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"network_bytes": map[string]interface{}{
				"sum": map[string]interface{}{
					"field": "network.bytes",
				},
			},
			"source_bytes": map[string]interface{}{
				"sum": map[string]interface{}{
					"field": "source.bytes",
				},
			},
			"dest_bytes": map[string]interface{}{
				"sum": map[string]interface{}{
					"field": "destination.bytes",
				},
			},
			// Hitung max bytes dalam window sebagai baseline kapasitas
			"max_bytes_per_doc": map[string]interface{}{
				"max": map[string]interface{}{
					"field": "network.bytes",
				},
			},
		},
	}

	// network.bytes ada di kedua mapping
	result, err := r.executeQuery(ctx, query, "apm-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("error executing GetResourceUsage query: %w", err)
	}

	aggs := getAggregations(result)

	networkBytes := getFloatValue(aggs, "network_bytes", "value")
	sourceBytes := getFloatValue(aggs, "source_bytes", "value")
	destBytes := getFloatValue(aggs, "dest_bytes", "value")

	totalBytes := networkBytes + sourceBytes + destBytes

	// network usage: baseline 1Gbps selama 5 menit (125MB/s × 300s = 37.5GB)
	// Gunakan 1 Gbps (125MB/s) selama 5 menit sebagai baseline kapasitas maksimum
	// 125 * 1024 * 1024 * 300 = 39,321,600,000 bytes (5 menit @ 1Gbps)
	const capacityBytes5min = float64(39321600000)
	networkPct := 0
	if capacityBytes5min > 0 {
		pct := int(totalBytes / capacityBytes5min * 100)
		if pct > 100 {
			pct = 100
		}
		networkPct = pct
	}

	return &ResourceUsageInternal{
		CPU:     0, // Tidak tersedia di mapping
		Memory:  0, // Tidak tersedia di mapping
		Disk:    0, // Tidak tersedia di mapping
		Network: networkPct,
	}, nil
}

// GetResponseTimeline: avg, P95, P99 per menit dari event.duration
func (r *APMRepository) GetResponseTimeline(ctx context.Context) ([]ResponseTimeData, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-1h/m",
								"lte": "now/m",
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": "1m",
					"min_doc_count":     0,
				},
				"aggs": map[string]interface{}{
					"avg_response": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.duration",
						},
					},
					// P95 dan P99 dalam satu percentiles aggregation
					"percentiles_response": map[string]interface{}{
						"percentiles": map[string]interface{}{
							"field":    "event.duration",
							"percents": []int{95, 99},
						},
					},
				},
			},
		},
	}

	// event.duration ada di kedua mapping
	result, err := r.executeQuery(ctx, query, "apm-s1-engine1-*")
	if err != nil {
		return []ResponseTimeData{}, fmt.Errorf("error executing GetResponseTimeline query: %w", err)
	}

	aggs := getAggregations(result)
	buckets := getBuckets(aggs, "timeline")

	timeline := make([]ResponseTimeData, 0, len(buckets))
	for _, bucket := range buckets {
		timestamp := time.Unix(int64(getFloatValue(bucket, "key"))/1000, 0)
		// event.duration (long, nanoseconds ECS) → milliseconds
		avg := nsToMs(int64(getFloatValue(bucket, "avg_response", "value")))

		// P95 dan P99 dari percentiles_response
		percMap := getMapValue(bucket, "percentiles_response", "values")
		p95 := nsToMs(int64(getFloatValue(percMap, "95.0")))
		p99 := nsToMs(int64(getFloatValue(percMap, "99.0")))

		timeline = append(timeline, ResponseTimeData{
			Timestamp: timestamp,
			Average:   avg,
			P95:       p95,
			P99:       p99,
		})
	}

	return timeline, nil
}

// GetErrorDistribution — field alert.* hanya di suricata
func (r *APMRepository) GetErrorDistribution(ctx context.Context) ([]ErrorDistributionInternal, error) {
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
					{
						"terms": map[string]interface{}{
							"alert.severity": []int{1, 2, 3},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"error_types": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "alert.category",
					"size":  10,
				},
			},
		},
	}

	// alert.severity dan alert.category hanya ada di apm-s1-engine2-* (Suricata)
	result, err := r.executeQuery(ctx, query, "apm-s1-engine2-*")
	if err != nil {
		return []ErrorDistributionInternal{}, fmt.Errorf("error executing GetErrorDistribution query: %w", err)
	}

	aggs := getAggregations(result)
	buckets := getBuckets(aggs, "error_types")

	if len(buckets) == 0 {
		return []ErrorDistributionInternal{}, nil
	}

	total := 0
	for _, bucket := range buckets {
		total += int(getFloatValue(bucket, "doc_count"))
	}

	distribution := make([]ErrorDistributionInternal, 0, len(buckets))
	for _, bucket := range buckets {
		errorType := getStringValue(bucket, "key")
		count := int(getFloatValue(bucket, "doc_count"))

		percentage := 0.0
		if total > 0 {
			percentage = float64(count) / float64(total) * 100
		}

		distribution = append(distribution, ErrorDistributionInternal{
			ErrorType:  errorType,
			Count:      count,
			Percentage: percentage,
		})
	}

	return distribution, nil
}

func (r *APMRepository) GetThroughput(ctx context.Context) ([]model.ThroughputData, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-1h/m",
								"lte": "now/m",
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": "1m",
					"min_doc_count":     0,
				},
			},
		},
	}

	// event count dari zeek untuk throughput jaringan
	result, err := r.executeQuery(ctx, query, "apm-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("error executing GetThroughput query: %w", err)
	}

	aggs := getAggregations(result)
	buckets := getBuckets(aggs, "timeline")

	throughput := make([]model.ThroughputData, 0, len(buckets))
	for _, bucket := range buckets {
		timestamp := time.Unix(int64(getFloatValue(bucket, "key"))/1000, 0)
		count := int(getFloatValue(bucket, "doc_count"))

		throughput = append(throughput, model.ThroughputData{
			Timestamp:      timestamp,
			RequestsPerSec: count / 60,
		})
	}

	return throughput, nil
}

// GetRecentErrors: alert.* hanya ada di apm-s1-engine2-* (Suricata)
// parsing nested field menggunakan getMapValue
func (r *APMRepository) GetRecentErrors(ctx context.Context, limit int) ([]model.ErrorEntry, error) {
	query := map[string]interface{}{
		"size": limit,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-1h/m",
								"lte": "now/m",
							},
						},
					},
					{
						"terms": map[string]interface{}{
							"alert.severity": []int{1, 2},
						},
					},
					// Pastikan ada source.ip dan alert.signature (network alert, bukan engine alert)
					{"exists": map[string]interface{}{"field": "source.ip"}},
					{"exists": map[string]interface{}{"field": "alert.signature"}},
				},
			},
		},
		"sort": []map[string]interface{}{
			{
				"@timestamp": map[string]string{
					"order": "desc",
				},
			},
		},
		"_source": []string{
			"@timestamp",
			"alert.signature",  // ✓ apm-s1-engine2-*
			"alert.category",   // ✓ apm-s1-engine2-*
			"alert.severity",   // ✓ apm-s1-engine2-*
			"destination.ip",   // ✓ apm-s1-engine2-*
			"source.ip",        // ✓ apm-s1-engine2-*
			"url.domain",       // ✓ apm-s1-engine2-*
			// observer.product dihapus — tidak ada di apm-s1-engine2-* mapping
		},
	}

	// query ke apm-s1-engine2-* — alert.* hanya ada di engine2 (Suricata)
	result, err := r.executeQuery(ctx, query, "apm-s1-engine2-*")
	if err != nil {
		return []model.ErrorEntry{}, nil
	}

	hits := getHits(result)
	errors := make([]model.ErrorEntry, 0, len(hits))

	for _, hit := range hits {
		source := getMapValue(hit, "_source")

		timestamp := getTimestamp(source, "@timestamp")

		// baca nested field menggunakan getMapValue
		alertObj := getMapValue(source, "alert")
		errorType := getStringValue(alertObj, "signature")
		alertCategory := getStringValue(alertObj, "category")
		severity := int(getFloatValue(alertObj, "severity"))

		destObj := getMapValue(source, "destination")
		endpoint := getStringValue(destObj, "ip")

		// Gunakan url.domain jika ada sebagai endpoint yang lebih bermakna
		if urlObj, ok := source["url"].(map[string]interface{}); ok {
			if domain := getStringValue(urlObj, "domain"); domain != "" {
				endpoint = domain
			}
		}

		category := categorizeError(alertCategory)

		userImpact := "low"
		if severity == 1 {
			userImpact = "high"
		} else if severity == 2 {
			userImpact = "medium"
		}

		errors = append(errors, model.ErrorEntry{
			Timestamp:  timestamp,
			ErrorType:  errorType,
			Category:   category,
			Endpoint:   endpoint,
			Message:    errorType,
			Count:      1,
			UserImpact: userImpact,
		})
	}

	return errors, nil
}

// GetDatabasePerformance: db.* tersedia di apm-s1-engine1-* (Zeek/APM mapping)
// zeek mapping punya: db.operation, db.statement, db.rows_affected
func (r *APMRepository) GetDatabasePerformance(ctx context.Context) ([]model.DatabasePerf, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-1h/m",
								"lte": "now/m",
							},
						},
					},
					// Hanya dokumen yang punya db.operation
					{
						"exists": map[string]interface{}{
							"field": "db.operation",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"databases": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "db.operation",
					"size":  10,
				},
				"aggs": map[string]interface{}{
					"avg_query_time": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.duration",
						},
					},
					// Slow queries: duration > 1 detik (1,000,000,000 nanoseconds)
					"slow_queries": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"event.duration": map[string]interface{}{
									"gt": 1000000000,
								},
							},
						},
					},
				},
			},
		},
	}

	// db.* hanya ada di apm-s1-engine1-* (Zeek/APM)
	result, err := r.executeQuery(ctx, query, "apm-s1-engine1-*")
	if err != nil {
		return []model.DatabasePerf{}, nil
	}

	aggs := getAggregations(result)
	buckets := getBuckets(aggs, "databases")

	if len(buckets) == 0 {
		return []model.DatabasePerf{}, nil
	}

	dbPerfs := make([]model.DatabasePerf, 0, len(buckets))
	for _, bucket := range buckets {
		operation := getStringValue(bucket, "key")
		totalCount := getFloatValue(bucket, "doc_count")
		avgQueryTimeNs := getFloatValue(bucket, "avg_query_time", "value")
		slowCount := int(getFloatValue(bucket, "slow_queries", "doc_count"))

		// Convert nanoseconds ke milliseconds
		avgQueryTimeMs := float64(nsToMs(int64(avgQueryTimeNs)))

		// QPS = total count dalam 1 jam dibagi 3600
		qps := totalCount / 3600

		status := "healthy"
		if slowCount > 10 {
			status = "warning"
		}
		if slowCount > 50 {
			status = "critical"
		}

		dbPerfs = append(dbPerfs, model.DatabasePerf{
			Database:      operation,
			QueriesPerSec: qps,
			AvgQueryTime:  avgQueryTimeMs,
			SlowQueries:   slowCount,
			Status:        status,
		})
	}

	return dbPerfs, nil
}

func (r *APMRepository) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("error encoding query: %w", err)
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex(index),
		r.client.Search.WithBody(&buf),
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

// ─── Helper functions ────────────────────────────────────────────────────────

func getAggregations(result map[string]interface{}) map[string]interface{} {
	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		return aggs
	}
	return make(map[string]interface{})
}

func getTotalHits(result map[string]interface{}) float64 {
	if hits, ok := result["hits"].(map[string]interface{}); ok {
		if total, ok := hits["total"].(map[string]interface{}); ok {
			if value, ok := total["value"].(float64); ok {
				return value
			}
		}
	}
	return 0
}

func getFloatValue(m map[string]interface{}, keys ...string) float64 {
	current := m
	for i, key := range keys {
		if i == len(keys)-1 {
			if val, ok := current[key].(float64); ok {
				return val
			}
			return 0
		}
		if next, ok := current[key].(map[string]interface{}); ok {
			current = next
		} else {
			return 0
		}
	}
	return 0
}

func getMapValue(m map[string]interface{}, keys ...string) map[string]interface{} {
	current := m
	for _, key := range keys {
		if next, ok := current[key].(map[string]interface{}); ok {
			current = next
		} else {
			return make(map[string]interface{})
		}
	}
	return current
}

func getStringValue(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

func getBuckets(aggs map[string]interface{}, key string) []map[string]interface{} {
	if agg, ok := aggs[key].(map[string]interface{}); ok {
		if buckets, ok := agg["buckets"].([]interface{}); ok {
			result := make([]map[string]interface{}, 0, len(buckets))
			for _, b := range buckets {
				if bucket, ok := b.(map[string]interface{}); ok {
					result = append(result, bucket)
				}
			}
			return result
		}
	}
	return []map[string]interface{}{}
}

func getHits(result map[string]interface{}) []map[string]interface{} {
	if hits, ok := result["hits"].(map[string]interface{}); ok {
		if hitArray, ok := hits["hits"].([]interface{}); ok {
			res := make([]map[string]interface{}, 0, len(hitArray))
			for _, h := range hitArray {
				if hit, ok := h.(map[string]interface{}); ok {
					res = append(res, hit)
				}
			}
			return res
		}
	}
	return []map[string]interface{}{}
}

func getTimestamp(m map[string]interface{}, key string) time.Time {
	if val, ok := m[key].(string); ok {
		if t, err := time.Parse(time.RFC3339, val); err == nil {
			return t
		}
		if t, err := time.Parse(time.RFC3339Nano, val); err == nil {
			return t
		}
	}
	if val, ok := m[key].(float64); ok {
		return time.Unix(int64(val)/1000, 0)
	}
	return time.Now()
}

func calculateApdex(responseTime int64) float64 {
	threshold := int64(500)
	if responseTime <= threshold {
		return 1.0
	} else if responseTime <= threshold*4 {
		return 0.5
	}
	return 0.0
}

// calculateUXPercentage: semakin kecil duration semakin baik (100%=instan, 0%=melebihi threshold)
func calculateUXPercentage(value, thresholdMs int64) int {
	if thresholdMs == 0 {
		return 0
	}
	if value <= 0 {
		return 100
	}
	if value >= thresholdMs {
		return 0
	}
	return int(100 - (float64(value)/float64(thresholdMs))*100)
}

func getStatusFromDuration(duration int64) string {
	if duration < 200 {
		return "excellent"
	} else if duration < 500 {
		return "good"
	} else if duration < 1000 {
		return "fair"
	}
	return "poor"
}

func getApdexStatus(score float64) string {
	if score >= 0.94 {
		return "excellent"
	} else if score >= 0.85 {
		return "good"
	} else if score >= 0.70 {
		return "fair"
	}
	return "poor"
}

// formatDurationMs: format milliseconds ke string yang readable ("1.8s" atau "850ms")
func formatDurationMs(ms int64) string {
	if ms <= 0 {
		return "N/A"
	}
	if ms >= 1000 {
		return fmt.Sprintf("%.1fs", float64(ms)/1000)
	}
	return fmt.Sprintf("%dms", ms)
}

// nsToMs: konversi nanoseconds ke milliseconds (ECS: event.duration dalam nanoseconds)
func nsToMs(ns int64) int64 {
	if ns <= 0 {
		return 0
	}
	ms := ns / 1000000
	if ms == 0 && ns > 0 {
		// Jika sudah dalam ms (nilai kecil), kembalikan apa adanya
		return ns
	}
	return ms
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func categorizeError(category string) string {
	switch category {
	case "Network Scan", "Port Scan":
		return "network"
	case "Web Application Attack", "SQL Injection", "Attempted Information Leak":
		return "database"
	case "Attempted User Privilege Gain", "Attempted Administrator Privilege Gain":
		return "security"
	case "Connection timeout", "Request timeout":
		return "timeout"
	default:
		return "runtime"
	}
}
package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/memory-usage/model"
)

type MemoryUsageRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewMemoryUsageRepository(osClient *opensearch.Client) MemoryUsageRepository {
	return &MemoryUsageRepositoryImpl{osClient: osClient}
}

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
		return "2m"
	case model.TimeRange6H:
		return "10m"
	case model.TimeRange24H:
		return "30m"
	case model.TimeRange7D:
		return "2h"
	case model.TimeRange30D:
		return "6h"
	default:
		return "30m"
	}
}

func (r *MemoryUsageRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("error encoding query: %w", err)
	}

	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex("s1-engine1-*"),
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

func roundTo(val float64, precision int) float64 {
	ratio := 1.0
	for i := 0; i < precision; i++ {
		ratio *= 10
	}
	return float64(int(val*ratio+0.5)) / ratio
}

func bytesToGB(bytes float64) float64 {
	return roundTo(bytes/(1024*1024*1024), 1)
}

func (r *MemoryUsageRepositoryImpl) GetStats(ctx context.Context, tr model.TimeRange) (*model.MemoryStats, error) {
	prevGte, prevLte := trPrevBounds(tr)

	queryCurrent := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"avg_mem_used": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.used.bytes"},
			},
			"avg_mem_total": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.total"},
			},
			"avg_mem_available": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.available"},
			},
			"avg_swap_used": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.swap.used.bytes"},
			},
			"avg_swap_total": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.swap.total"},
			},
			"avg_page_faults": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.page_faults"},
			},
		},
	}

	queryPrev := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": prevGte, "lte": prevLte},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"avg_page_faults": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.page_faults"},
			},
		},
	}

	resCurr, err := r.executeQuery(ctx, queryCurrent)
	if err != nil {
		return nil, err
	}
	resPrev, err := r.executeQuery(ctx, queryPrev)
	if err != nil {
		return nil, err
	}

	aggs, ok := resCurr["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("missing aggregations")
	}

	memUsedBytes := getMetricValue(aggs, "avg_mem_used")
	memTotalBytes := getMetricValue(aggs, "avg_mem_total")
	memAvailableBytes := getMetricValue(aggs, "avg_mem_available")
	swapUsedBytes := getMetricValue(aggs, "avg_swap_used")
	swapTotalBytes := getMetricValue(aggs, "avg_swap_total")
	pageFaults := int64(getMetricValue(aggs, "avg_page_faults"))

	prevAggs, ok := resPrev["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("missing previous aggregations")
	}
	prevPageFaults := int64(getMetricValue(prevAggs, "avg_page_faults"))

	memUsagePercent := (memUsedBytes / memTotalBytes) * 100
	swapUsagePercent := 0.0
	if swapTotalBytes > 0 {
		swapUsagePercent = (swapUsedBytes / swapTotalBytes) * 100
	}
	availablePercent := (memAvailableBytes / memTotalBytes) * 100

	return &model.MemoryStats{
		MemoryUsagePercent: roundTo(memUsagePercent, 1),
		MemoryUsedGB:       bytesToGB(memUsedBytes),
		MemoryTotalGB:      bytesToGB(memTotalBytes),
		AvailableGB:        bytesToGB(memAvailableBytes),
		AvailablePercent:   roundTo(availablePercent, 1),
		SwapUsagePercent:   roundTo(swapUsagePercent, 1),
		SwapUsedGB:         bytesToGB(swapUsedBytes),
		SwapTotalGB:        bytesToGB(swapTotalBytes),
		PageFaultsPerSec:   pageFaults,
		PageFaultsChange:   pageFaults - prevPageFaults,
	}, nil
}

func (r *MemoryUsageRepositoryImpl) GetOverview(ctx context.Context) (*model.MemoryOverview, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-5m", "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"avg_used": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.used.bytes"},
			},
			"avg_cache": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.cached"},
			},
			"avg_buffers": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.buffers"},
			},
			"avg_free": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.free"},
			},
			"avg_total": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.total"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("missing aggregations")
	}

	return &model.MemoryOverview{
		UsedGB:    bytesToGB(getMetricValue(aggs, "avg_used")),
		CacheGB:   bytesToGB(getMetricValue(aggs, "avg_cache")),
		BuffersGB: bytesToGB(getMetricValue(aggs, "avg_buffers")),
		FreeGB:    bytesToGB(getMetricValue(aggs, "avg_free")),
		TotalGB:   bytesToGB(getMetricValue(aggs, "avg_total")),
	}, nil
}

func (r *MemoryUsageRepositoryImpl) GetTimeline(ctx context.Context, tr model.TimeRange) ([]model.MemoryTimelinePoint, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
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
					"mem_used": map[string]interface{}{
						"avg": map[string]interface{}{"field": "system.memory.used.bytes"},
					},
					"mem_total": map[string]interface{}{
						"avg": map[string]interface{}{"field": "system.memory.total"},
					},
					"mem_cache": map[string]interface{}{
						"avg": map[string]interface{}{"field": "system.memory.cached"},
					},
					"mem_buffers": map[string]interface{}{
						"avg": map[string]interface{}{"field": "system.memory.buffers"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "timeline")
	timeline := make([]model.MemoryTimelinePoint, 0, len(buckets))
	
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := bucket["key"].(float64)
		ts := time.UnixMilli(int64(key))

		memUsed := getMetricValue(bucket, "mem_used")
		memTotal := getMetricValue(bucket, "mem_total")
		memCache := getMetricValue(bucket, "mem_cache")
		memBuffers := getMetricValue(bucket, "mem_buffers")

		usedPercent := 0.0
		cachePercent := 0.0
		bufferPercent := 0.0
		if memTotal > 0 {
			usedPercent = (memUsed / memTotal) * 100
			cachePercent = (memCache / memTotal) * 100
			bufferPercent = (memBuffers / memTotal) * 100
		}

		timeline = append(timeline, model.MemoryTimelinePoint{
			Timestamp:     ts.Format(time.RFC3339),
			UsedPercent:   roundTo(usedPercent, 1),
			CachePercent:  roundTo(cachePercent, 1),
			BufferPercent: roundTo(bufferPercent, 1),
		})
	}

	return timeline, nil
}

func (r *MemoryUsageRepositoryImpl) GetBreakdown(ctx context.Context) ([]model.MemoryBreakdown, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-5m", "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"avg_used": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.used.bytes"},
			},
			"avg_cache": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.cached"},
			},
			"avg_buffers": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.buffers"},
			},
			"avg_shared": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.shared"},
			},
			"avg_free": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.free"},
			},
			"avg_total": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.total"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("missing aggregations")
	}

	totalBytes := getMetricValue(aggs, "avg_total")
	
	items := []struct {
		category string
		bytes    float64
	}{
		{"Used Memory", getMetricValue(aggs, "avg_used")},
		{"Cache", getMetricValue(aggs, "avg_cache")},
		{"Buffers", getMetricValue(aggs, "avg_buffers")},
		{"Shared", getMetricValue(aggs, "avg_shared")},
		{"Free", getMetricValue(aggs, "avg_free")},
	}

	breakdown := make([]model.MemoryBreakdown, 0, len(items))
	for _, item := range items {
		percentage := 0.0
		if totalBytes > 0 {
			percentage = (item.bytes / totalBytes) * 100
		}

		status := "excellent"
		if item.category == "Used Memory" {
			if percentage > 80 {
				status = "critical"
			} else if percentage > 60 {
				status = "warning"
			} else {
				status = "good"
			}
		} else {
			status = "excellent"
		}

		breakdown = append(breakdown, model.MemoryBreakdown{
			Category:   item.category,
			SizeGB:     bytesToGB(item.bytes),
			Percentage: roundTo(percentage, 1),
			Status:     status,
		})
	}

	return breakdown, nil
}

func (r *MemoryUsageRepositoryImpl) GetTopProcesses(ctx context.Context, limit int) ([]model.TopMemoryProcess, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-5m", "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"top_processes": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "process.name.keyword",
					"size":  limit,
					"order": map[string]interface{}{"avg_mem": "desc"},
				},
				"aggs": map[string]interface{}{
					"avg_mem": map[string]interface{}{
						"avg": map[string]interface{}{"field": "process.memory.rss"},
					},
					"avg_virt": map[string]interface{}{
						"avg": map[string]interface{}{"field": "process.memory.virtual"},
					},
					"avg_shared": map[string]interface{}{
						"avg": map[string]interface{}{"field": "process.memory.shared"},
					},
					"latest_details": map[string]interface{}{
						"top_hits": map[string]interface{}{
							"size": 1,
							"_source": []string{"process.pid", "process.user", "process.memory.pct"},
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "top_processes")
	processes := make([]model.TopMemoryProcess, 0, len(buckets))
	
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		processName, _ := bucket["key"].(string)
		memRSS := int64(getMetricValue(bucket, "avg_mem"))
		virtMem := int64(getMetricValue(bucket, "avg_virt"))
		shared := int64(getMetricValue(bucket, "avg_shared"))

		pid := 0
		user := "unknown"
		memPct := 0.0

		if topHits, ok := bucket["latest_details"].(map[string]interface{}); ok {
			if hits, ok := topHits["hits"].(map[string]interface{}); ok {
				if hitArray, ok := hits["hits"].([]interface{}); ok && len(hitArray) > 0 {
					if hit, ok := hitArray[0].(map[string]interface{}); ok {
						if source, ok := hit["_source"].(map[string]interface{}); ok {
							if procMap, ok := source["process"].(map[string]interface{}); ok {
								pid = int(getFloat(procMap, "pid"))
								user, _ = procMap["user"].(string)
								if memMap, ok := procMap["memory"].(map[string]interface{}); ok {
									memPct = getFloat(memMap, "pct") * 100
								}
							}
						}
					}
				}
			}
		}

		processes = append(processes, model.TopMemoryProcess{
			PID:           pid,
			ProcessName:   processName,
			User:          user,
			MemoryRSS:     memRSS,
			VirtualMemory: virtMem,
			Shared:        shared,
			MemoryPercent: roundTo(memPct, 1),
		})
	}

	return processes, nil
}

func (r *MemoryUsageRepositoryImpl) GetSwapDetails(ctx context.Context) (*model.SwapDetails, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-5m", "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"avg_swap_total": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.swap.total"},
			},
			"avg_swap_used": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.swap.used.bytes"},
			},
			"avg_swap_in": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.swap.in.bytes"},
			},
			"avg_swap_out": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.swap.out.bytes"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("missing aggregations")
	}

	swapTotalBytes := getMetricValue(aggs, "avg_swap_total")
	swapUsedBytes := getMetricValue(aggs, "avg_swap_used")
	swapInBytes := getMetricValue(aggs, "avg_swap_in")
	swapOutBytes := getMetricValue(aggs, "avg_swap_out")

	freeBytes := swapTotalBytes - swapUsedBytes
	usedPercent := 0.0
	if swapTotalBytes > 0 {
		usedPercent = (swapUsedBytes / swapTotalBytes) * 100
	}

	return &model.SwapDetails{
		TotalGB:     bytesToGB(swapTotalBytes),
		UsedGB:      bytesToGB(swapUsedBytes),
		FreeGB:      bytesToGB(freeBytes),
		UsedPercent: roundTo(usedPercent, 1),
		SwapInKB:    int64(swapInBytes / 1024),
		SwapOutKB:   int64(swapOutBytes / 1024),
		Swappiness:  60, // Default value, can be read from sysctl
	}, nil
}

func (r *MemoryUsageRepositoryImpl) GetPerformance(ctx context.Context) (*model.MemoryPerformance, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-5m", "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"avg_page_faults": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.page_faults"},
			},
			"avg_major_faults": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.major_faults"},
			},
			"avg_cache_hit": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.cache_hit_rate"},
			},
			"avg_mem_used": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.used.bytes"},
			},
			"avg_mem_total": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.memory.total"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("missing aggregations")
	}

	pageFaults := int64(getMetricValue(aggs, "avg_page_faults"))
	majorFaults := int64(getMetricValue(aggs, "avg_major_faults"))
	cacheHitRate := getMetricValue(aggs, "avg_cache_hit")
	memUsed := getMetricValue(aggs, "avg_mem_used")
	memTotal := getMetricValue(aggs, "avg_mem_total")

	memPressure := "Low"
	if memTotal > 0 {
		usagePercent := (memUsed / memTotal) * 100
		if usagePercent > 85 {
			memPressure = "High"
		} else if usagePercent > 70 {
			memPressure = "Medium"
		}
	}

	return &model.MemoryPerformance{
		PageFaultsPerSec:  pageFaults,
		MajorFaultsPerSec: majorFaults,
		CacheHitRate:      roundTo(cacheHitRate*100, 1),
		MemoryPressure:    memPressure,
	}, nil
}

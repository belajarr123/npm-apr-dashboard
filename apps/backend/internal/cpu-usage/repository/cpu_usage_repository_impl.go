package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/cpu-usage/model"
)

type CPUUsageRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewCPUUsageRepository(osClient *opensearch.Client) CPUUsageRepository {
	return &CPUUsageRepositoryImpl{osClient: osClient}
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

func (r *CPUUsageRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}) (map[string]interface{}, error) {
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

func (r *CPUUsageRepositoryImpl) GetStats(ctx context.Context, tr model.TimeRange) (*model.CPUStats, error) {
	prevGte, prevLte := trPrevBounds(tr)

	queryCurrent := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"avg_cpu": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.cpu.usage"},
			},
			"avg_load": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.load.1m"},
			},
			"avg_user": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.cpu.user"},
			},
			"avg_system": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.cpu.system"},
			},
			"cores": map[string]interface{}{
				"max": map[string]interface{}{"field": "system.cpu.cores"},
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
			"avg_cpu": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.cpu.usage"},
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

	overallUsage := getMetricValue(aggs, "avg_cpu") * 100
	systemLoad := getMetricValue(aggs, "avg_load")
	userCPU := getMetricValue(aggs, "avg_user") * 100
	systemCPU := getMetricValue(aggs, "avg_system") * 100
	cores := int(getMetricValue(aggs, "cores"))

	prevAggs, ok := resPrev["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("missing previous aggregations")
	}
	prevUsage := getMetricValue(prevAggs, "avg_cpu") * 100

	usageChange := overallUsage - prevUsage

	return &model.CPUStats{
		OverallUsage:   roundTo(overallUsage, 1),
		UsageChange:    roundTo(usageChange, 1),
		SystemLoad1m:   roundTo(systemLoad, 2),
		CoresAvailable: cores,
		UserCPU:        roundTo(userCPU, 1),
		SystemCPU:      roundTo(systemCPU, 1),
	}, nil
}

func (r *CPUUsageRepositoryImpl) GetTimeline(ctx context.Context, tr model.TimeRange) ([]model.CPUTimelinePoint, error) {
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
					"cpu_usage": map[string]interface{}{
						"avg": map[string]interface{}{"field": "system.cpu.usage"},
					},
					"cpu_user": map[string]interface{}{
						"avg": map[string]interface{}{"field": "system.cpu.user"},
					},
					"cpu_system": map[string]interface{}{
						"avg": map[string]interface{}{"field": "system.cpu.system"},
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
	timeline := make([]model.CPUTimelinePoint, 0, len(buckets))
	
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := bucket["key"].(float64)
		ts := time.UnixMilli(int64(key))

		timeline = append(timeline, model.CPUTimelinePoint{
			Timestamp: ts.Format(time.RFC3339),
			Usage:     roundTo(getMetricValue(bucket, "cpu_usage")*100, 1),
			User:      roundTo(getMetricValue(bucket, "cpu_user")*100, 1),
			System:    roundTo(getMetricValue(bucket, "cpu_system")*100, 1),
		})
	}

	return timeline, nil
}

func (r *CPUUsageRepositoryImpl) GetCores(ctx context.Context) ([]model.CPUCore, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-5m", "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"cores": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "system.cpu.core_id",
					"size":  64,
				},
				"aggs": map[string]interface{}{
					"core_usage": map[string]interface{}{
						"avg": map[string]interface{}{"field": "system.cpu.core_usage"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "cores")
	cores := make([]model.CPUCore, 0, len(buckets))
	
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		coreID := int(getFloat(bucket, "key"))
		usage := getMetricValue(bucket, "core_usage") * 100

		status := "low"
		if usage > 75 {
			status = "high"
		} else if usage > 50 {
			status = "medium"
		}

		cores = append(cores, model.CPUCore{
			CoreID: coreID,
			Usage:  roundTo(usage, 1),
			Status: status,
		})
	}

	return cores, nil
}

func (r *CPUUsageRepositoryImpl) GetTopProcesses(ctx context.Context, limit int) ([]model.TopProcess, error) {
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
					"order": map[string]interface{}{"avg_cpu": "desc"},
				},
				"aggs": map[string]interface{}{
					"avg_cpu": map[string]interface{}{
						"avg": map[string]interface{}{"field": "process.cpu.pct"},
					},
					"avg_mem": map[string]interface{}{
						"avg": map[string]interface{}{"field": "process.memory.size"},
					},
					"latest_pid": map[string]interface{}{
						"top_hits": map[string]interface{}{
							"size": 1,
							"_source": []string{"process.pid", "process.user", "process.threads", "process.uptime"},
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
	processes := make([]model.TopProcess, 0, len(buckets))
	
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		processName, _ := bucket["key"].(string)
		cpuPct := getMetricValue(bucket, "avg_cpu") * 100
		memory := int64(getMetricValue(bucket, "avg_mem"))

		// Extract from top_hits
		pid := 0
		user := "unknown"
		threads := 0
		uptime := "0h"

		if topHits, ok := bucket["latest_pid"].(map[string]interface{}); ok {
			if hits, ok := topHits["hits"].(map[string]interface{}); ok {
				if hitArray, ok := hits["hits"].([]interface{}); ok && len(hitArray) > 0 {
					if hit, ok := hitArray[0].(map[string]interface{}); ok {
						if source, ok := hit["_source"].(map[string]interface{}); ok {
							if procMap, ok := source["process"].(map[string]interface{}); ok {
								pid = int(getFloat(procMap, "pid"))
								user, _ = procMap["user"].(string)
								threads = int(getFloat(procMap, "threads"))
								if uptimeVal := getFloat(procMap, "uptime"); uptimeVal > 0 {
									days := int(uptimeVal / 86400)
									hours := int((uptimeVal - float64(days*86400)) / 3600)
									uptime = fmt.Sprintf("%dd %dh", days, hours)
								}
							}
						}
					}
				}
			}
		}

		processes = append(processes, model.TopProcess{
			PID:         pid,
			ProcessName: processName,
			User:        user,
			CPUPercent:  roundTo(cpuPct, 1),
			Memory:      memory,
			Threads:     threads,
			Uptime:      uptime,
		})
	}

	return processes, nil
}

func (r *CPUUsageRepositoryImpl) GetBreakdown(ctx context.Context) (*model.CPUBreakdown, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-5m", "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"user": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.cpu.user"},
			},
			"system": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.cpu.system"},
			},
			"iowait": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.cpu.iowait"},
			},
			"irq": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.cpu.irq"},
			},
			"steal": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.cpu.steal"},
			},
			"idle": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.cpu.idle"},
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

	return &model.CPUBreakdown{
		UserSpace: roundTo(getMetricValue(aggs, "user")*100, 1),
		System:    roundTo(getMetricValue(aggs, "system")*100, 1),
		IOWait:    roundTo(getMetricValue(aggs, "iowait")*100, 1),
		IRQ:       roundTo(getMetricValue(aggs, "irq")*100, 1),
		Steal:     roundTo(getMetricValue(aggs, "steal")*100, 1),
		Idle:      roundTo(getMetricValue(aggs, "idle")*100, 1),
	}, nil
}

func (r *CPUUsageRepositoryImpl) GetSystemActivity(ctx context.Context) (*model.SystemActivity, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-5m", "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"context_switches": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.context_switches"},
			},
			"interrupts": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.interrupts"},
			},
			"running": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.processes.running"},
			},
			"blocked": map[string]interface{}{
				"avg": map[string]interface{}{"field": "system.processes.blocked"},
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

	return &model.SystemActivity{
		ContextSwitches:  int64(getMetricValue(aggs, "context_switches")),
		Interrupts:       int64(getMetricValue(aggs, "interrupts")),
		RunningProcesses: int(getMetricValue(aggs, "running")),
		BlockedProcesses: int(getMetricValue(aggs, "blocked")),
	}, nil
}

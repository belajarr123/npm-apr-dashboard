package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/transaction-tracing/model"
)

type TransactionTracingRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewTransactionTracingRepository(osClient *opensearch.Client) TransactionTracingRepository {
	return &TransactionTracingRepositoryImpl{osClient: osClient}
}

func trToGte(tr model.TimeRange) string {
	switch tr {
	case model.TimeRange15M:
		return "now-15m"
	case model.TimeRange1H:
		return "now-1h"
	case model.TimeRange6H:
		return "now-6h"
	case model.TimeRange24H:
		return "now-24h"
	default:
		return "now-1h"
	}
}

func getString(source map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if val := getNestedValue(source, key); val != nil {
			if str, ok := val.(string); ok && str != "" {
				return str
			}
		}
	}
	return ""
}

func getFloat64(source map[string]interface{}, keys ...string) float64 {
	for _, key := range keys {
		if val := getNestedValue(source, key); val != nil {
			if num, ok := val.(float64); ok {
				return num
			}
		}
	}
	return 0
}

func getNestedValue(data map[string]interface{}, path string) interface{} {
	keys := parseFieldPath(path)
	current := interface{}(data)
	
	for _, key := range keys {
		if m, ok := current.(map[string]interface{}); ok {
			current = m[key]
		} else {
			return nil
		}
	}
	return current
}

func parseFieldPath(path string) []string {
	result := []string{}
	current := ""
	for _, ch := range path {
		if ch == '.' {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func (r *TransactionTracingRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, indices []string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("error encoding query: %w", err)
	}

	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex(indices...),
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

func (r *TransactionTracingRepositoryImpl) GetTraceStats(ctx context.Context, timeRange model.TimeRange) (*model.TraceStats, error) {
	gte := trToGte(timeRange)
	
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": gte,
								"lte": "now",
							},
						},
					},
					{
						"exists": map[string]interface{}{
							"field": "network.community_id",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"total_traces": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "network.community_id",
				},
			},
			"avg_duration": map[string]interface{}{
				"avg": map[string]interface{}{
					"field": "event.duration",
				},
			},
			"slow_traces": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"event.duration": map[string]interface{}{
							"gte": 1000000000,
						},
					},
				},
				"aggs": map[string]interface{}{
					"count": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "network.community_id",
						},
					},
				},
			},
			"failed_traces": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"http.response.status_code": map[string]interface{}{
							"gte": 400,
						},
					},
				},
				"aggs": map[string]interface{}{
					"count": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "network.community_id",
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	totalTraces := int(aggs["total_traces"].(map[string]interface{})["value"].(float64))
	
	avgDurationNano := aggs["avg_duration"].(map[string]interface{})["value"].(float64)
	avgDuration := avgDurationNano / 1000000
	
	slowTraces := int(aggs["slow_traces"].(map[string]interface{})["count"].(map[string]interface{})["value"].(float64))
	failedTraces := int(aggs["failed_traces"].(map[string]interface{})["count"].(map[string]interface{})["value"].(float64))

	slowTracesPercent := float64(0)
	if totalTraces > 0 {
		slowTracesPercent = float64(slowTraces) / float64(totalTraces) * 100
	}

	failedPercent := float64(0)
	if totalTraces > 0 {
		failedPercent = float64(failedTraces) / float64(totalTraces) * 100
	}

	stats := &model.TraceStats{
		ActiveTraces:      totalTraces,
		AvgDuration:       avgDuration,
		SlowTraces:        slowTraces,
		SlowTracesPercent: slowTracesPercent,
		FailedTraces:      failedTraces,
		FailedPercent:     failedPercent,
	}

	return stats, nil
}

func (r *TransactionTracingRepositoryImpl) SearchTraces(ctx context.Context, req model.TraceSearchRequest) ([]model.Trace, error) {
	gte := trToGte(req.TimeRange)
	
	mustClauses := []map[string]interface{}{
		{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": gte,
					"lte": "now",
				},
			},
		},
		{
			"exists": map[string]interface{}{
				"field": "network.community_id",
			},
		},
	}

	if req.Service != "" && req.Service != "All Services" {
		mustClauses = append(mustClauses, map[string]interface{}{
			"term": map[string]interface{}{
				"destination.ip": req.Service,
			},
		})
	}

	if req.Operation != "" && req.Operation != "All Operations" {
		mustClauses = append(mustClauses, map[string]interface{}{
			"term": map[string]interface{}{
				"http.request.method": req.Operation,
			},
		})
	}

	if req.Status == model.TraceStatusError {
		mustClauses = append(mustClauses, map[string]interface{}{
			"range": map[string]interface{}{
				"http.response.status_code": map[string]interface{}{
					"gte": 400,
				},
			},
		})
	} else if req.Status == model.TraceStatusSuccess {
		mustClauses = append(mustClauses, map[string]interface{}{
			"range": map[string]interface{}{
				"http.response.status_code": map[string]interface{}{
					"gte": 200,
					"lt":  400,
				},
			},
		})
	}

	if req.TraceID != "" {
		mustClauses = append(mustClauses, map[string]interface{}{
			"term": map[string]interface{}{
				"network.community_id": req.TraceID,
			},
		})
	}

	if req.MinDuration > 0 || req.MaxDuration > 0 {
		rangeClause := map[string]interface{}{}
		if req.MinDuration > 0 {
			rangeClause["gte"] = int64(req.MinDuration) * 1000000
		}
		if req.MaxDuration > 0 {
			rangeClause["lte"] = int64(req.MaxDuration) * 1000000
		}
		mustClauses = append(mustClauses, map[string]interface{}{
			"range": map[string]interface{}{
				"event.duration": rangeClause,
			},
		})
	}

	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": mustClauses,
			},
		},
		"aggs": map[string]interface{}{
			"traces": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "network.community_id",
					"size":  100,
				},
				"aggs": map[string]interface{}{
					"latest_timestamp": map[string]interface{}{
						"max": map[string]interface{}{
							"field": "@timestamp",
						},
					},
					"total_duration": map[string]interface{}{
						"max": map[string]interface{}{
							"field": "event.duration",
						},
					},
					"span_count": map[string]interface{}{
						"value_count": map[string]interface{}{
							"field": "_id",
						},
					},
					"service": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "destination.ip",
							"size":  1,
						},
					},
					"operation": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "http.request.method",
							"size":  1,
						},
					},
					"status": map[string]interface{}{
						"max": map[string]interface{}{
							"field": "http.response.status_code",
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	traces := []model.Trace{}
	aggs := result["aggregations"].(map[string]interface{})
	buckets := aggs["traces"].(map[string]interface{})["buckets"].([]interface{})

	for _, bucket := range buckets {
		b := bucket.(map[string]interface{})
		traceID := b["key"].(string)
		
		timestamp := time.Unix(0, int64(b["latest_timestamp"].(map[string]interface{})["value"].(float64))*int64(time.Millisecond))
		
		durationNano := b["total_duration"].(map[string]interface{})["value"].(float64)
		duration := durationNano / 1000000
		
		spanCount := int(b["span_count"].(map[string]interface{})["value"].(float64))
		
		serviceBuckets := b["service"].(map[string]interface{})["buckets"].([]interface{})
		service := ""
		if len(serviceBuckets) > 0 {
			service = serviceBuckets[0].(map[string]interface{})["key"].(string)
		}
		
		operationBuckets := b["operation"].(map[string]interface{})["buckets"].([]interface{})
		operation := ""
		if len(operationBuckets) > 0 {
			operation = operationBuckets[0].(map[string]interface{})["key"].(string)
		}
		
		statusCode := int(b["status"].(map[string]interface{})["value"].(float64))
		status := model.TraceStatusSuccess
		if statusCode >= 400 {
			status = model.TraceStatusError
		}

		traces = append(traces, model.Trace{
			TraceID:   traceID,
			Service:   service,
			Operation: operation,
			Duration:  duration,
			SpanCount: spanCount,
			Status:    status,
			Timestamp: timestamp,
		})
	}

	return traces, nil
}

func (r *TransactionTracingRepositoryImpl) GetTraceDetails(ctx context.Context, traceID string) (*model.TraceDetails, error) {
	query := map[string]interface{}{
		"size": 1000,
		"query": map[string]interface{}{
			"term": map[string]interface{}{
				"network.community_id": traceID,
			},
		},
		"sort": []map[string]interface{}{
			{
				"event.start": map[string]interface{}{
					"order": "asc",
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	hits := result["hits"].(map[string]interface{})["hits"].([]interface{})
	if len(hits) == 0 {
		return nil, fmt.Errorf("trace not found")
	}

	spans := []model.Span{}
	services := make(map[string]bool)
	var minStartTime time.Time
	var maxDuration float64
	var status model.TraceStatus = model.TraceStatusSuccess

	for i, hit := range hits {
		source := hit.(map[string]interface{})["_source"].(map[string]interface{})
		
		spanID := hit.(map[string]interface{})["_id"].(string)
		parentID := getString(source, "event.id")
		
		service := getString(source, "destination.ip")
		if service == "" {
			service = "unknown"
		}
		services[service] = true
		
		operation := getString(source, "http.request.method")
		if operation == "" {
			operation = "unknown"
		}
		
		durationNano := getFloat64(source, "event.duration")
		duration := durationNano / 1000000
		
		startTime := time.Now()
		if startStr := getString(source, "event.start"); startStr != "" {
			startTime, _ = time.Parse(time.RFC3339, startStr)
		} else if tsStr := getString(source, "@timestamp"); tsStr != "" {
			startTime, _ = time.Parse(time.RFC3339, tsStr)
		}
		
		if i == 0 {
			minStartTime = startTime
		}
		
		if duration > maxDuration {
			maxDuration = duration
		}
		
		statusCode := int(getFloat64(source, "http.response.status_code"))
		spanStatus := model.TraceStatusSuccess
		if statusCode >= 400 {
			spanStatus = model.TraceStatusError
			status = model.TraceStatusError
		}
		
		tags := make(map[string]string)
		tags["source_ip"] = getString(source, "source.ip")
		tags["destination_ip"] = getString(source, "destination.ip")
		tags["source_port"] = fmt.Sprintf("%d", int(getFloat64(source, "source.port")))
		tags["destination_port"] = fmt.Sprintf("%d", int(getFloat64(source, "destination.port")))
		tags["protocol"] = getString(source, "network.protocol")
		tags["status_code"] = fmt.Sprintf("%d", statusCode)
		
		errorMsg := ""
		if statusCode >= 400 {
			errorMsg = fmt.Sprintf("HTTP %d error", statusCode)
		}
		
		startOffset := startTime.Sub(minStartTime).Milliseconds()
		
		spans = append(spans, model.Span{
			SpanID:      spanID,
			ParentID:    parentID,
			Service:     service,
			Operation:   operation,
			Duration:    duration,
			StartTime:   startTime,
			Status:      spanStatus,
			Tags:        tags,
			Error:       errorMsg,
			StartOffset: float64(startOffset),
		})
	}

	details := &model.TraceDetails{
		TraceID:          traceID,
		TotalDuration:    maxDuration,
		TotalSpans:       len(spans),
		ServicesInvolved: len(services),
		Status:           status,
		StartedAt:        minStartTime,
		Spans:            spans,
	}

	return details, nil
}

func (r *TransactionTracingRepositoryImpl) GetServiceDependencies(ctx context.Context, timeRange model.TimeRange) ([]model.ServiceDependency, error) {
	gte := trToGte(timeRange)
	
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": gte,
								"lte": "now",
							},
						},
					},
					{
						"exists": map[string]interface{}{
							"field": "destination.ip",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"services": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "destination.ip",
					"size":  20,
				},
				"aggs": map[string]interface{}{
					"request_count": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "network.community_id",
						},
					},
					"avg_duration": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.duration",
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	dependencies := []model.ServiceDependency{}
	aggs := result["aggregations"].(map[string]interface{})
	buckets := aggs["services"].(map[string]interface{})["buckets"].([]interface{})

	for _, bucket := range buckets {
		b := bucket.(map[string]interface{})
		service := b["key"].(string)
		requestCount := int(b["request_count"].(map[string]interface{})["value"].(float64))
		
		avgDurationNano := b["avg_duration"].(map[string]interface{})["value"].(float64)
		avgDuration := avgDurationNano / 1000000

		dependencies = append(dependencies, model.ServiceDependency{
			Service:      service,
			RequestCount: requestCount,
			AvgDuration:  avgDuration,
		})
	}

	return dependencies, nil
}

func (r *TransactionTracingRepositoryImpl) GetDurationDistribution(ctx context.Context, timeRange model.TimeRange) ([]model.DurationBucket, error) {
	gte := trToGte(timeRange)
	
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": gte,
								"lte": "now",
							},
						},
					},
					{
						"exists": map[string]interface{}{
							"field": "event.duration",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"duration_ranges": map[string]interface{}{
				"range": map[string]interface{}{
					"field": "event.duration",
					"ranges": []map[string]interface{}{
						{"key": "0-100ms", "to": 100000000},
						{"key": "100-500ms", "from": 100000000, "to": 500000000},
						{"key": "500ms-1s", "from": 500000000, "to": 1000000000},
						{"key": "1-2s", "from": 1000000000, "to": 2000000000},
						{"key": "2-5s", "from": 2000000000, "to": 5000000000},
						{"key": ">5s", "from": 5000000000},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	buckets := []model.DurationBucket{}
	aggs := result["aggregations"].(map[string]interface{})
	rangeBuckets := aggs["duration_ranges"].(map[string]interface{})["buckets"].([]interface{})

	for _, bucket := range rangeBuckets {
		b := bucket.(map[string]interface{})
		rangeKey := b["key"].(string)
		count := int(b["doc_count"].(float64))

		buckets = append(buckets, model.DurationBucket{
			Range: rangeKey,
			Count: count,
		})
	}

	return buckets, nil
}

func (r *TransactionTracingRepositoryImpl) GetDashboard(ctx context.Context, timeRange model.TimeRange) (*model.TracingDashboard, error) {
	stats, err := r.GetTraceStats(ctx, timeRange)
	if err != nil {
		return nil, err
	}

	req := model.TraceSearchRequest{
		TimeRange: timeRange,
		Status:    model.TraceStatusAll,
	}
	traces, err := r.SearchTraces(ctx, req)
	if err != nil {
		return nil, err
	}

	dependencies, err := r.GetServiceDependencies(ctx, timeRange)
	if err != nil {
		return nil, err
	}

	distribution, err := r.GetDurationDistribution(ctx, timeRange)
	if err != nil {
		return nil, err
	}

	dashboard := &model.TracingDashboard{
		Stats:                *stats,
		RecentTraces:         traces,
		ServiceDependencies:  dependencies,
		DurationDistribution: distribution,
	}

	return dashboard, nil
}
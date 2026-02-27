package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"backend/internal/response-time/model"

	"github.com/opensearch-project/opensearch-go/v2"
	"go.uber.org/zap"
)

type ResponseTimeRepositoryImpl struct {
	osClient *opensearch.Client
	logger   *zap.Logger
}

func NewResponseTimeRepository(osClient *opensearch.Client, logger *zap.Logger) ResponseTimeRepository {
	return &ResponseTimeRepositoryImpl{
		osClient: osClient,
		logger:   logger,
	}
}

// Helper functions
func safeString(s string, defaultValue string) string {
	if s == "" {
		return defaultValue
	}
	return s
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

func getInt(source map[string]interface{}, keys ...string) int {
	return int(getFloat64(source, keys...))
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

func trToGte(tr model.TimeRange) string {
	m := map[model.TimeRange]string{
		model.TimeRange1H: "now-1h", model.TimeRange6H: "now-6h", model.TimeRange24H: "now-24h",
		model.TimeRange7D: "now-7d", model.TimeRange30D: "now-30d",
	}
	if v, ok := m[tr]; ok {
		return v
	}
	return "now-1h"
}

func histogramInterval(tr model.TimeRange) string {
	m := map[model.TimeRange]string{
		model.TimeRange1H: "2m", model.TimeRange6H: "10m", model.TimeRange24H: "30m",
		model.TimeRange7D: "2h", model.TimeRange30D: "6h",
	}
	if v, ok := m[tr]; ok {
		return v
	}
	return "5m"
}

func (r *ResponseTimeRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}) (map[string]interface{}, error) {
	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(query)
	
	indices := []string{"ndr-suricata-*", "ndr-zeek-*"}
	
	r.logger.Debug("executing response time query", 
		zap.Strings("indices", indices),
		zap.String("query", buf.String()))
	
	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx), 
		r.osClient.Search.WithIndex(indices...),
		r.osClient.Search.WithBody(&buf),
	)
	if err != nil {
		r.logger.Error("opensearch search failed", zap.Error(err))
		return nil, err
	}
	defer res.Body.Close()
	
	if res.IsError() {
		bodyBytes, _ := io.ReadAll(res.Body)
		r.logger.Error("opensearch returned error", 
			zap.Int("status", res.StatusCode),
			zap.String("body", string(bodyBytes)))
		return nil, fmt.Errorf("OpenSearch error: %s", string(bodyBytes))
	}
	
	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		r.logger.Error("failed to decode response", zap.Error(err))
		return nil, err
	}
	
	if hits, ok := result["hits"].(map[string]interface{}); ok {
		if total, ok := hits["total"].(map[string]interface{}); ok {
			if value, ok := total["value"].(float64); ok {
				r.logger.Info("query result", zap.Float64("total_hits", value))
			}
		}
	}
	
	return result, nil
}

func (r *ResponseTimeRepositoryImpl) buildHttpQuery(timeRange model.TimeRange) map[string]interface{} {
	return map[string]interface{}{
		"bool": map[string]interface{}{
			"must": []interface{}{
				map[string]interface{}{
					"range": map[string]interface{}{
						"@timestamp": map[string]interface{}{
							"gte": trToGte(timeRange),
						},
					},
				},
			},
			"should": []interface{}{
				map[string]interface{}{
					"exists": map[string]interface{}{
						"field": "http.response.status_code",
					},
				},
				map[string]interface{}{
					"exists": map[string]interface{}{
						"field": "event.duration",
					},
				},
			},
			"minimum_should_match": 1,
		},
	}
}

func (r *ResponseTimeRepositoryImpl) GetStats(ctx context.Context, timeRange model.TimeRange) (*model.ResponseTimeStats, error) {
	query := map[string]interface{}{
		"query": r.buildHttpQuery(timeRange),
		"size":  0,
		"aggs": map[string]interface{}{
			"total_requests": map[string]interface{}{
				"value_count": map[string]interface{}{
					"field": "_id",
				},
			},
			"avg_response_time": map[string]interface{}{
				"avg": map[string]interface{}{
					"field":   "event.duration",
					"missing": 0,
				},
			},
			"p50": map[string]interface{}{
				"percentiles": map[string]interface{}{
					"field":    "event.duration",
					"percents": []float64{50},
					"missing":  0,
				},
			},
			"p95": map[string]interface{}{
				"percentiles": map[string]interface{}{
					"field":    "event.duration",
					"percents": []float64{95},
					"missing":  0,
				},
			},
			"p99": map[string]interface{}{
				"percentiles": map[string]interface{}{
					"field":    "event.duration",
					"percents": []float64{99},
					"missing":  0,
				},
			},
			"slow_requests": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"event.duration": map[string]interface{}{
							"gt": 1000000000,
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

	aggs, _ := result["aggregations"].(map[string]interface{})
	
	totalRequests := int64(0)
	if tr, ok := aggs["total_requests"].(map[string]interface{}); ok {
		if val, ok := tr["value"].(float64); ok {
			totalRequests = int64(val)
		}
	}

	avgResponseTime := float64(0)
	if avg, ok := aggs["avg_response_time"].(map[string]interface{}); ok {
		if val, ok := avg["value"].(float64); ok {
			avgResponseTime = val / 1000000
		}
	}

	p50 := float64(0)
	if p50Agg, ok := aggs["p50"].(map[string]interface{}); ok {
		if values, ok := p50Agg["values"].(map[string]interface{}); ok {
			if val, ok := values["50.0"].(float64); ok {
				p50 = val / 1000000
			}
		}
	}

	p95 := float64(0)
	if p95Agg, ok := aggs["p95"].(map[string]interface{}); ok {
		if values, ok := p95Agg["values"].(map[string]interface{}); ok {
			if val, ok := values["95.0"].(float64); ok {
				p95 = val / 1000000
			}
		}
	}

	p99 := float64(0)
	if p99Agg, ok := aggs["p99"].(map[string]interface{}); ok {
		if values, ok := p99Agg["values"].(map[string]interface{}); ok {
			if val, ok := values["99.0"].(float64); ok {
				p99 = val / 1000000
			}
		}
	}

	slowRequests := int64(0)
	if slow, ok := aggs["slow_requests"].(map[string]interface{}); ok {
		if count, ok := slow["doc_count"].(float64); ok {
			slowRequests = int64(count)
		}
	}

	return &model.ResponseTimeStats{
		TotalRequests:   totalRequests,
		AvgResponseTime: avgResponseTime,
		P50:             p50,
		P95:             p95,
		P99:             p99,
		SlowRequests:    slowRequests,
	}, nil
}

func (r *ResponseTimeRepositoryImpl) GetTimeline(ctx context.Context, timeRange model.TimeRange) ([]model.ResponseTimePoint, error) {
	query := map[string]interface{}{
		"query": r.buildHttpQuery(timeRange),
		"size":  0,
		"aggs": map[string]interface{}{
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":           "@timestamp",
					"fixed_interval":  histogramInterval(timeRange),
					"min_doc_count":   0,
					"extended_bounds": map[string]interface{}{
						"min": trToGte(timeRange),
						"max": "now",
					},
				},
				"aggs": map[string]interface{}{
					"avg_response_time": map[string]interface{}{
						"avg": map[string]interface{}{
							"field":   "event.duration",
							"missing": 0,
						},
					},
					"p95_response_time": map[string]interface{}{
						"percentiles": map[string]interface{}{
							"field":    "event.duration",
							"percents": []float64{95},
							"missing":  0,
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return []model.ResponseTimePoint{}, nil
	}

	timeline := []model.ResponseTimePoint{}
	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		if timelineAgg, ok := aggs["timeline"].(map[string]interface{}); ok {
			if buckets, ok := timelineAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket := b.(map[string]interface{})
					timestamp := bucket["key_as_string"].(string)

					avgResponseTime := float64(0)
					if avg, ok := bucket["avg_response_time"].(map[string]interface{}); ok {
						if val, ok := avg["value"].(float64); ok {
							avgResponseTime = val / 1000000
						}
					}

					p95ResponseTime := float64(0)
					if p95, ok := bucket["p95_response_time"].(map[string]interface{}); ok {
						if values, ok := p95["values"].(map[string]interface{}); ok {
							if val, ok := values["95.0"].(float64); ok {
								p95ResponseTime = val / 1000000
							}
						}
					}

					timeline = append(timeline, model.ResponseTimePoint{
						Timestamp:       timestamp,
						AvgResponseTime: avgResponseTime,
						P95ResponseTime: p95ResponseTime,
					})
				}
			}
		}
	}

	return timeline, nil
}

func (r *ResponseTimeRepositoryImpl) GetPercentiles(ctx context.Context, timeRange model.TimeRange) (*model.ResponseTimePercentiles, error) {
	query := map[string]interface{}{
		"query": r.buildHttpQuery(timeRange),
		"size":  0,
		"aggs": map[string]interface{}{
			"percentiles": map[string]interface{}{
				"percentiles": map[string]interface{}{
					"field":    "event.duration",
					"percents": []float64{50, 75, 90, 95, 99},
					"missing":  0,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	percentiles := &model.ResponseTimePercentiles{}
	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		if percentilesAgg, ok := aggs["percentiles"].(map[string]interface{}); ok {
			if values, ok := percentilesAgg["values"].(map[string]interface{}); ok {
				if val, ok := values["50.0"].(float64); ok {
					percentiles.P50 = val / 1000000
				}
				if val, ok := values["75.0"].(float64); ok {
					percentiles.P75 = val / 1000000
				}
				if val, ok := values["90.0"].(float64); ok {
					percentiles.P90 = val / 1000000
				}
				if val, ok := values["95.0"].(float64); ok {
					percentiles.P95 = val / 1000000
				}
				if val, ok := values["99.0"].(float64); ok {
					percentiles.P99 = val / 1000000
				}
			}
		}
	}

	return percentiles, nil
}

func (r *ResponseTimeRepositoryImpl) GetSlowRequests(ctx context.Context, timeRange model.TimeRange, threshold int, limit int) ([]model.SlowRequest, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": trToGte(timeRange),
							},
						},
					},
					map[string]interface{}{
						"range": map[string]interface{}{
							"event.duration": map[string]interface{}{
								"gt": int64(threshold) * 1000000,
							},
						},
					},
				},
			},
		},
		"size": limit,
		"sort": []interface{}{
			map[string]interface{}{
				"event.duration": map[string]interface{}{
					"order": "desc",
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return []model.SlowRequest{}, nil
	}

	slowRequests := []model.SlowRequest{}

	if hits, ok := result["hits"].(map[string]interface{}); ok {
		if hitsList, ok := hits["hits"].([]interface{}); ok {
			for _, h := range hitsList {
				hit := h.(map[string]interface{})
				source := hit["_source"].(map[string]interface{})

				timestamp := getString(source, "@timestamp")
				if timestamp == "" {
					timestamp = time.Now().Format(time.RFC3339)
				}

				method := getString(source, "http.request.method")
				method = safeString(method, "GET")

				urlDomain := getString(source, "url.domain")
				urlPath := getString(source, "url.path", "url.original")
				
				endpoint := ""
				if urlDomain != "" && urlPath != "" {
					endpoint = urlDomain + urlPath
				} else if urlPath != "" {
					endpoint = urlPath
				} else {
					endpoint = "/"
				}

				duration := getFloat64(source, "event.duration")
				responseTime := int(duration / 1000000)
				statusCode := getInt(source, "http.response.status_code")

				slowRequests = append(slowRequests, model.SlowRequest{
					Timestamp:    timestamp,
					Method:       method,
					Endpoint:     endpoint,
					ResponseTime: responseTime,
					StatusCode:   statusCode,
				})
			}
		}
	}

	return slowRequests, nil
}

func (r *ResponseTimeRepositoryImpl) GetEndpointPerformance(ctx context.Context, timeRange model.TimeRange) ([]model.EndpointPerformance, error) {
	query := map[string]interface{}{
		"query": r.buildHttpQuery(timeRange),
		"size":  0,
		"aggs": map[string]interface{}{
			"endpoints": map[string]interface{}{
				"terms": map[string]interface{}{
					"script": map[string]interface{}{
						"source": "def domain = doc.containsKey('url.domain.keyword') && doc['url.domain.keyword'].size() > 0 ? doc['url.domain.keyword'].value : ''; def path = doc.containsKey('url.path.keyword') && doc['url.path.keyword'].size() > 0 ? doc['url.path.keyword'].value : (doc.containsKey('url.original.keyword') && doc['url.original.keyword'].size() > 0 ? doc['url.original.keyword'].value : '/'); return domain + path;",
						"lang":   "painless",
					},
					"size": 20,
				},
				"aggs": map[string]interface{}{
					"avg_response_time": map[string]interface{}{
						"avg": map[string]interface{}{
							"field":   "event.duration",
							"missing": 0,
						},
					},
					"p95_response_time": map[string]interface{}{
						"percentiles": map[string]interface{}{
							"field":    "event.duration",
							"percents": []float64{95},
							"missing":  0,
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query)
	if err != nil {
		return []model.EndpointPerformance{}, nil
	}

	performances := []model.EndpointPerformance{}

	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		if endpointsAgg, ok := aggs["endpoints"].(map[string]interface{}); ok {
			if buckets, ok := endpointsAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket := b.(map[string]interface{})
					endpoint := safeString(bucket["key"].(string), "/")
					requestCount := int64(bucket["doc_count"].(float64))

					avgResponseTime := float64(0)
					if avg, ok := bucket["avg_response_time"].(map[string]interface{}); ok {
						if val, ok := avg["value"].(float64); ok {
							avgResponseTime = val / 1000000
						}
					}

					p95ResponseTime := float64(0)
					if p95, ok := bucket["p95_response_time"].(map[string]interface{}); ok {
						if values, ok := p95["values"].(map[string]interface{}); ok {
							if val, ok := values["95.0"].(float64); ok {
								p95ResponseTime = val / 1000000
							}
						}
					}

					performances = append(performances, model.EndpointPerformance{
						Endpoint:        endpoint,
						RequestCount:    requestCount,
						AvgResponseTime: avgResponseTime,
						P95ResponseTime: p95ResponseTime,
					})
				}
			}
		}
	}

	return performances, nil
}

func (r *ResponseTimeRepositoryImpl) GetResponseTimeData(ctx context.Context, timeRange model.TimeRange) (*model.ResponseTimeData, error) {
	stats, err := r.GetStats(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	timeline, err := r.GetTimeline(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get timeline: %w", err)
	}

	percentiles, err := r.GetPercentiles(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get percentiles: %w", err)
	}

	slowRequests, err := r.GetSlowRequests(ctx, timeRange, 1000, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get slow requests: %w", err)
	}

	endpointPerformance, err := r.GetEndpointPerformance(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get endpoint performance: %w", err)
	}

	return &model.ResponseTimeData{
		Stats:               *stats,
		Timeline:            timeline,
		Percentiles:         *percentiles,
		SlowRequests:        slowRequests,
		EndpointPerformance: endpointPerformance,
	}, nil
}
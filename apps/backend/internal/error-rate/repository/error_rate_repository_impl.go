package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"backend/internal/error-rate/model"

	"github.com/opensearch-project/opensearch-go/v2"
	"go.uber.org/zap"
)

type ErrorRateRepositoryImpl struct {
	osClient *opensearch.Client
	logger   *zap.Logger
}

func NewErrorRateRepository(osClient *opensearch.Client, logger *zap.Logger) ErrorRateRepository {
	return &ErrorRateRepositoryImpl{
		osClient: osClient,
		logger:   logger,
	}
}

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

func searchTimeout(tr model.TimeRange) string {
	m := map[model.TimeRange]string{
		model.TimeRange1H: "10s", 
		model.TimeRange6H: "20s", 
		model.TimeRange24H: "30s",
		model.TimeRange7D: "45s", 
		model.TimeRange30D: "60s",
	}
	if v, ok := m[tr]; ok {
		return v
	}
	return "30s"
}

func (r *ErrorRateRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, timeRange model.TimeRange) (map[string]interface{}, error) {
	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(query)
	
	indices := []string{"ndr-suricata-*", "ndr-zeek-*"}
	timeout := searchTimeout(timeRange)
	
	r.logger.Debug("executing error rate query", 
		zap.Strings("indices", indices),
		zap.String("timeout", timeout),
		zap.String("time_range", string(timeRange)),
		zap.String("query", buf.String()))
	
	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx), 
		r.osClient.Search.WithIndex(indices...),
		r.osClient.Search.WithBody(&buf),
		r.osClient.Search.WithTimeout(time.Duration(60)*time.Second),
		r.osClient.Search.WithRequestCache(true),
	)
	if err != nil {
		r.logger.Error("opensearch search failed", 
			zap.Error(err),
			zap.String("time_range", string(timeRange)))
		return nil, err
	}
	defer res.Body.Close()
	
	if res.IsError() {
		bodyBytes, _ := io.ReadAll(res.Body)
		r.logger.Error("opensearch returned error", 
			zap.Int("status", res.StatusCode),
			zap.String("body", string(bodyBytes)),
			zap.String("time_range", string(timeRange)))
		return nil, fmt.Errorf("OpenSearch error: %s", string(bodyBytes))
	}
	
	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		r.logger.Error("failed to decode response", zap.Error(err))
		return nil, err
	}
	
	if took, ok := result["took"].(float64); ok {
		r.logger.Info("query executed", 
			zap.Float64("took_ms", took),
			zap.String("time_range", string(timeRange)))
	}
	
	if hits, ok := result["hits"].(map[string]interface{}); ok {
		if total, ok := hits["total"].(map[string]interface{}); ok {
			if value, ok := total["value"].(float64); ok {
				r.logger.Info("query result", 
					zap.Float64("total_hits", value),
					zap.String("time_range", string(timeRange)))
			}
		}
	}
	
	return result, nil
}

func (r *ErrorRateRepositoryImpl) buildHttpErrorQuery(timeRange model.TimeRange) map[string]interface{} {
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
				map[string]interface{}{
					"range": map[string]interface{}{
						"http.response.status_code": map[string]interface{}{
							"gte": 400,
						},
					},
				},
			},
		},
	}
}

func (r *ErrorRateRepositoryImpl) buildAllHttpQuery(timeRange model.TimeRange) map[string]interface{} {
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
				map[string]interface{}{
					"exists": map[string]interface{}{
						"field": "http.response.status_code",
					},
				},
			},
		},
	}
}

func (r *ErrorRateRepositoryImpl) GetStats(ctx context.Context, timeRange model.TimeRange) (*model.ErrorRateStats, error) {
	baseAggs := map[string]interface{}{
		"total_requests": map[string]interface{}{
			"value_count": map[string]interface{}{
				"field": "_id",
			},
		},
		"total_errors": map[string]interface{}{
			"filter": map[string]interface{}{
				"range": map[string]interface{}{
					"http.response.status_code": map[string]interface{}{
						"gte": 400,
					},
				},
			},
		},
		"status_4xx": map[string]interface{}{
			"filter": map[string]interface{}{
				"range": map[string]interface{}{
					"http.response.status_code": map[string]interface{}{
						"gte": 400,
						"lt":  500,
					},
				},
			},
		},
		"status_5xx": map[string]interface{}{
			"filter": map[string]interface{}{
				"range": map[string]interface{}{
					"http.response.status_code": map[string]interface{}{
						"gte": 500,
					},
				},
			},
		},
		"avg_response_time": map[string]interface{}{
			"avg": map[string]interface{}{
				"field":   "event.duration",
				"missing": 0,
			},
		},
	}

	query := map[string]interface{}{
		"query":   r.buildAllHttpQuery(timeRange),
		"size":    0,
		"timeout": searchTimeout(timeRange),
		"aggs":    baseAggs,
	}

	result, err := r.executeQuery(ctx, query, timeRange)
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

	totalErrors := int64(0)
	if te, ok := aggs["total_errors"].(map[string]interface{}); ok {
		if count, ok := te["doc_count"].(float64); ok {
			totalErrors = int64(count)
		}
	}

	status4xx := int64(0)
	if s4, ok := aggs["status_4xx"].(map[string]interface{}); ok {
		if count, ok := s4["doc_count"].(float64); ok {
			status4xx = int64(count)
		}
	}

	status5xx := int64(0)
	if s5, ok := aggs["status_5xx"].(map[string]interface{}); ok {
		if count, ok := s5["doc_count"].(float64); ok {
			status5xx = int64(count)
		}
	}

	avgResponseTime := float64(0)
	if avg, ok := aggs["avg_response_time"].(map[string]interface{}); ok {
		if val, ok := avg["value"].(float64); ok {
			avgResponseTime = val / 1000000
		}
	}

	errorRate := float64(0)
	if totalRequests > 0 {
		errorRate = float64(totalErrors) / float64(totalRequests) * 100
	}

	return &model.ErrorRateStats{
		TotalRequests:   totalRequests,
		TotalErrors:     totalErrors,
		ErrorRate:       errorRate,
		Status4xx:       status4xx,
		Status5xx:       status5xx,
		AvgResponseTime: avgResponseTime,
	}, nil
}

func (r *ErrorRateRepositoryImpl) GetTimeline(ctx context.Context, timeRange model.TimeRange) ([]model.ErrorRatePoint, error) {
	query := map[string]interface{}{
		"query": r.buildAllHttpQuery(timeRange),
		"size":  0,
		"timeout": searchTimeout(timeRange),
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
					"errors": map[string]interface{}{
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

	result, err := r.executeQuery(ctx, query, timeRange)
	if err != nil {
		r.logger.Warn("failed to get timeline, returning empty", zap.Error(err))
		return []model.ErrorRatePoint{}, nil
	}

	timeline := []model.ErrorRatePoint{}
	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		if timelineAgg, ok := aggs["timeline"].(map[string]interface{}); ok {
			if buckets, ok := timelineAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, ok := b.(map[string]interface{})
					if !ok {
						continue
					}

					timestamp := bucket["key_as_string"].(string)
					requestCount := int64(bucket["doc_count"].(float64))

					errorCount := int64(0)
					if errors, ok := bucket["errors"].(map[string]interface{}); ok {
						if ec, ok := errors["doc_count"].(float64); ok {
							errorCount = int64(ec)
						}
					}

					errorRate := float64(0)
					if requestCount > 0 {
						errorRate = float64(errorCount) / float64(requestCount) * 100
					}

					timeline = append(timeline, model.ErrorRatePoint{
						Timestamp:    timestamp,
						ErrorCount:   errorCount,
						RequestCount: requestCount,
						ErrorRate:    errorRate,
					})
				}
			}
		}
	}

	return timeline, nil
}

func (r *ErrorRateRepositoryImpl) GetErrorsByStatus(ctx context.Context, timeRange model.TimeRange) ([]model.ErrorStatusDistribution, error) {
	query := map[string]interface{}{
		"query": r.buildHttpErrorQuery(timeRange),
		"size":  0,
		"timeout": searchTimeout(timeRange),
		"aggs": map[string]interface{}{
			"status_codes": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "http.response.status_code",
					"size":  20,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, timeRange)
	if err != nil {
		r.logger.Warn("failed to get errors by status, returning empty", zap.Error(err))
		return []model.ErrorStatusDistribution{}, nil
	}

	totalErrors := int64(0)
	statusCounts := make(map[int]int64)

	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		if statusAgg, ok := aggs["status_codes"].(map[string]interface{}); ok {
			if buckets, ok := statusAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, ok := b.(map[string]interface{})
					if !ok {
						continue
					}
					statusCode := int(bucket["key"].(float64))
					count := int64(bucket["doc_count"].(float64))
					statusCounts[statusCode] = count
					totalErrors += count
				}
			}
		}
	}

	errorsByStatus := []model.ErrorStatusDistribution{}
	for statusCode, count := range statusCounts {
		percentage := float64(0)
		if totalErrors > 0 {
			percentage = float64(count) / float64(totalErrors) * 100
		}
		errorsByStatus = append(errorsByStatus, model.ErrorStatusDistribution{
			StatusCode: statusCode,
			Count:      count,
			Percentage: percentage,
		})
	}

	return errorsByStatus, nil
}

func (r *ErrorRateRepositoryImpl) GetErrorsByType(ctx context.Context, timeRange model.TimeRange) ([]model.ErrorTypeDistribution, error) {
	query := map[string]interface{}{
		"query": r.buildHttpErrorQuery(timeRange),
		"size":  0,
		"timeout": searchTimeout(timeRange),
		"aggs": map[string]interface{}{
			"error_types": map[string]interface{}{
				"range": map[string]interface{}{
					"field": "http.response.status_code",
					"ranges": []interface{}{
						map[string]interface{}{
							"key": "4xx Client Errors",
							"from": 400,
							"to":   500,
						},
						map[string]interface{}{
							"key": "5xx Server Errors",
							"from": 500,
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, timeRange)
	if err != nil {
		r.logger.Warn("failed to get errors by type, returning empty", zap.Error(err))
		return []model.ErrorTypeDistribution{}, nil
	}

	totalErrors := int64(0)
	typeCounts := make(map[string]int64)

	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		if typeAgg, ok := aggs["error_types"].(map[string]interface{}); ok {
			if buckets, ok := typeAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, ok := b.(map[string]interface{})
					if !ok {
						continue
					}
					errorType := bucket["key"].(string)
					count := int64(bucket["doc_count"].(float64))
					typeCounts[errorType] = count
					totalErrors += count
				}
			}
		}
	}

	errorsByType := []model.ErrorTypeDistribution{}
	for errorType, count := range typeCounts {
		percentage := float64(0)
		if totalErrors > 0 {
			percentage = float64(count) / float64(totalErrors) * 100
		}
		errorsByType = append(errorsByType, model.ErrorTypeDistribution{
			ErrorType:  errorType,
			Count:      count,
			Percentage: percentage,
		})
	}

	return errorsByType, nil
}

func (r *ErrorRateRepositoryImpl) GetRecentErrors(ctx context.Context, timeRange model.TimeRange, limit int) ([]model.RecentError, error) {
	query := map[string]interface{}{
		"query": r.buildHttpErrorQuery(timeRange),
		"size":  limit,
		"timeout": searchTimeout(timeRange),
		"sort": []interface{}{
			map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"order": "desc",
				},
			},
		},
		"_source": []string{
			"@timestamp", "http.response.status_code", "http.request.method",
			"url.domain", "url.path", "url.original", "source.ip", "user_agent.original",
		},
	}

	result, err := r.executeQuery(ctx, query, timeRange)
	if err != nil {
		r.logger.Warn("failed to get recent errors, returning empty", zap.Error(err))
		return []model.RecentError{}, nil
	}

	recentErrors := []model.RecentError{}

	if hits, ok := result["hits"].(map[string]interface{}); ok {
		if hitsList, ok := hits["hits"].([]interface{}); ok {
			for _, h := range hitsList {
				hit, ok := h.(map[string]interface{})
				if !ok {
					continue
				}
				
				source, ok := hit["_source"].(map[string]interface{})
				if !ok {
					continue
				}

				timestamp := getString(source, "@timestamp")
				if timestamp == "" {
					timestamp = time.Now().Format(time.RFC3339)
				}
				
				statusCode := getInt(source, "http.response.status_code")
				if statusCode == 0 {
					statusCode = 500
				}

				method := getString(source, "http.request.method")
				if method == "" {
					method = "GET"
				}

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

				sourceIP := getString(source, "source.ip")
				if sourceIP == "" {
					sourceIP = "0.0.0.0"
				}

				userAgent := getString(source, "user_agent.original")
				if userAgent == "" {
					userAgent = "Unknown"
				}

				message := fmt.Sprintf("HTTP %d %s", statusCode, method)

				recentErrors = append(recentErrors, model.RecentError{
					Timestamp:  timestamp,
					StatusCode: statusCode,
					Method:     method,
					Endpoint:   endpoint,
					Message:    message,
					SourceIP:   sourceIP,
					UserAgent:  userAgent,
				})
			}
		}
	}

	return recentErrors, nil
}

func (r *ErrorRateRepositoryImpl) GetEndpointErrorRates(ctx context.Context, timeRange model.TimeRange) ([]model.EndpointErrorRate, error) {
	aggSize := 20
	if timeRange == model.TimeRange7D || timeRange == model.TimeRange30D {
		aggSize = 10
	}
	
	query := map[string]interface{}{
		"query": r.buildAllHttpQuery(timeRange),
		"size":  0,
		"timeout": searchTimeout(timeRange),
		"aggs": map[string]interface{}{
			"endpoints": map[string]interface{}{
				"terms": map[string]interface{}{
					"script": map[string]interface{}{
						"source": "def domain = doc.containsKey('url.domain.keyword') && doc['url.domain.keyword'].size() > 0 ? doc['url.domain.keyword'].value : ''; def path = doc.containsKey('url.path.keyword') && doc['url.path.keyword'].size() > 0 ? doc['url.path.keyword'].value : (doc.containsKey('url.original.keyword') && doc['url.original.keyword'].size() > 0 ? doc['url.original.keyword'].value : '/'); return domain + path;",
						"lang":   "painless",
					},
					"size": aggSize,
				},
				"aggs": map[string]interface{}{
					"errors": map[string]interface{}{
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

	result, err := r.executeQuery(ctx, query, timeRange)
	if err != nil {
		r.logger.Warn("failed to get endpoint error rates, returning empty", zap.Error(err))
		return []model.EndpointErrorRate{}, nil
	}

	endpointErrorRates := []model.EndpointErrorRate{}

	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		if endpointsAgg, ok := aggs["endpoints"].(map[string]interface{}); ok {
			if buckets, ok := endpointsAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, ok := b.(map[string]interface{})
					if !ok {
						continue
					}
					
					endpoint := "/"
					if key, ok := bucket["key"].(string); ok && key != "" {
						endpoint = key
					}
					
					totalCount := int64(0)
					if dc, ok := bucket["doc_count"].(float64); ok {
						totalCount = int64(dc)
					}

					errorCount := int64(0)
					if errors, ok := bucket["errors"].(map[string]interface{}); ok {
						if ec, ok := errors["doc_count"].(float64); ok {
							errorCount = int64(ec)
						}
					}

					errorRate := float64(0)
					if totalCount > 0 {
						errorRate = float64(errorCount) / float64(totalCount) * 100
					}

					endpointErrorRates = append(endpointErrorRates, model.EndpointErrorRate{
						Endpoint:   endpoint,
						ErrorCount: errorCount,
						TotalCount: totalCount,
						ErrorRate:  errorRate,
					})
				}
			}
		}
	}

	return endpointErrorRates, nil
}

func (r *ErrorRateRepositoryImpl) GetTopErrorMessages(ctx context.Context, timeRange model.TimeRange) ([]model.TopErrorMessage, error) {
	query := map[string]interface{}{
		"query": r.buildHttpErrorQuery(timeRange),
		"size":  0,
		"timeout": searchTimeout(timeRange),
		"aggs": map[string]interface{}{
			"error_messages": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "http.response.status_code",
					"size":  10,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, timeRange)
	if err != nil {
		r.logger.Warn("failed to get top error messages, returning empty", zap.Error(err))
		return []model.TopErrorMessage{}, nil
	}

	topErrorMessages := []model.TopErrorMessage{}

	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		if messagesAgg, ok := aggs["error_messages"].(map[string]interface{}); ok {
			if buckets, ok := messagesAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, ok := b.(map[string]interface{})
					if !ok {
						continue
					}
					statusCode := int(bucket["key"].(float64))
					count := int64(bucket["doc_count"].(float64))
					message := fmt.Sprintf("HTTP %d", statusCode)
					
					topErrorMessages = append(topErrorMessages, model.TopErrorMessage{
						Message: message,
						Count:   count,
					})
				}
			}
		}
	}

	return topErrorMessages, nil
}

func (r *ErrorRateRepositoryImpl) GetAlerts(ctx context.Context, timeRange model.TimeRange) ([]model.ErrorAlert, error) {
	endpointRates, err := r.GetEndpointErrorRates(ctx, timeRange)
	if err != nil {
		r.logger.Warn("failed to get alerts, returning empty", zap.Error(err))
		return []model.ErrorAlert{}, nil
	}

	alerts := []model.ErrorAlert{}
	for _, e := range endpointRates {
		endpoint := e.Endpoint
		if endpoint == "" {
			endpoint = "/"
		}
		
		if e.ErrorRate > 50 {
			alerts = append(alerts, model.ErrorAlert{
				Timestamp: time.Now().Format(time.RFC3339),
				Severity:  "critical",
				Message:   fmt.Sprintf("High error rate detected: %.1f%%", e.ErrorRate),
				Endpoint:  endpoint,
				ErrorRate: e.ErrorRate,
			})
		} else if e.ErrorRate > 20 {
			alerts = append(alerts, model.ErrorAlert{
				Timestamp: time.Now().Format(time.RFC3339),
				Severity:  "warning",
				Message:   fmt.Sprintf("Elevated error rate: %.1f%%", e.ErrorRate),
				Endpoint:  endpoint,
				ErrorRate: e.ErrorRate,
			})
		}
	}

	return alerts, nil
}

func (r *ErrorRateRepositoryImpl) GetErrorRateData(ctx context.Context, timeRange model.TimeRange) (*model.ErrorRateData, error) {
	stats, err := r.GetStats(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	timeline, err := r.GetTimeline(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get timeline: %w", err)
	}

	errorsByStatus, err := r.GetErrorsByStatus(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get errors by status: %w", err)
	}

	errorsByType, err := r.GetErrorsByType(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get errors by type: %w", err)
	}

	recentErrors, err := r.GetRecentErrors(ctx, timeRange, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent errors: %w", err)
	}

	endpointErrorRates, err := r.GetEndpointErrorRates(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get endpoint error rates: %w", err)
	}

	topErrorMessages, err := r.GetTopErrorMessages(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get top error messages: %w", err)
	}

	alerts, err := r.GetAlerts(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts: %w", err)
	}

	return &model.ErrorRateData{
		Stats:              *stats,
		Timeline:           timeline,
		ErrorsByStatus:     errorsByStatus,
		ErrorsByType:       errorsByType,
		RecentErrors:       recentErrors,
		EndpointErrorRates: endpointErrorRates,
		TopErrorMessages:   topErrorMessages,
		Alerts:             alerts,
	}, nil
}
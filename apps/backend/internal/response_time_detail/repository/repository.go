package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/opensearch-project/opensearch-go/v2/opensearchapi"

	"backend/internal/response_time_detail/model"
)

// ResponseTimeRepository — interface
type ResponseTimeRepository interface {
	GetRequests(ctx context.Context, req model.ResponseTimeRequest) (*model.ResponseTimeResponse, error)
}

type responseTimeRepositoryImpl struct {
	client *opensearch.Client
}

func NewResponseTimeRepository(client *opensearch.Client) ResponseTimeRepository {
	return &responseTimeRepositoryImpl{client: client}
}

// ─────────────────────────────────────────────────────────────
// GetRequests — query HTTP logs dari Zeek (ndr-s1-engine1-*)
// Zeek http.log memetakan ke ECS: url.path, http.request.method,
// http.response.status_code, event.duration (ns), source.ip, destination.ip
// ─────────────────────────────────────────────────────────────
func (r *responseTimeRepositoryImpl) GetRequests(
	ctx context.Context,
	req model.ResponseTimeRequest,
) (*model.ResponseTimeResponse, error) {
	// Sanitize
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 200 {
		req.PageSize = 25
	}
	if req.TimeRange == "" {
		req.TimeRange = "24h"
	}
	from := (req.Page - 1) * req.PageSize
	gte := timeRangeGTE(req.TimeRange)

	// ── Filter clauses ───────────────────────────────────────
	filter := []map[string]interface{}{
		// Hanya HTTP log dari Zeek
		{"term": map[string]interface{}{"event.dataset": "zeek.http"}},
		// Time range
		{"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
		// Harus ada URL path
		{"exists": map[string]interface{}{"field": "url.path"}},
	}

	// Filter HTTP method
	if req.Method != "" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{
				"http.request.method": strings.ToUpper(req.Method),
			},
		})
	}

	// Filter status code class (2xx, 3xx, 4xx, 5xx)
	if req.StatusCode != "" {
		if r2 := statusCodeRange(req.StatusCode); r2 != nil {
			filter = append(filter, map[string]interface{}{
				"range": map[string]interface{}{
					"http.response.status_code": r2,
				},
			})
		}
	}

	// Filter latency band
	if req.Latency != "" {
		if lr := latencyRange(req.Latency); lr != nil {
			// event.duration di Zeek dalam nanoseconds
			filter = append(filter, map[string]interface{}{
				"range": map[string]interface{}{
					"event.duration": lr,
				},
			})
		}
	}

	// Filter service (server.name atau destination.service.name)
	if req.Service != "" {
		filter = append(filter, map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []map[string]interface{}{
					{"match_phrase": map[string]interface{}{"server.name": req.Service}},
					{"match_phrase": map[string]interface{}{"destination.service.name": req.Service}},
				},
				"minimum_should_match": 1,
			},
		})
	}

	// ── Bool query ───────────────────────────────────────────
	boolQuery := map[string]interface{}{"filter": filter}

	// Free-text search
	if req.Search != "" {
		boolQuery["must"] = []map[string]interface{}{
			{
				"query_string": map[string]interface{}{
					"query": req.Search,
					"fields": []string{
						"url.path^3",
						"server.name^2",
						"destination.service.name^2",
						"source.ip",
						"destination.ip",
						"user_agent.original",
					},
					"default_operator": "AND",
					"lenient":          true,
				},
			},
		}
	}

	// ── Full query with aggs for avg/percentile latency ──────
	query := map[string]interface{}{
		"query": map[string]interface{}{"bool": boolQuery},
		"from":  from,
		"size":  req.PageSize,
		"sort": []map[string]interface{}{
			{"@timestamp": map[string]interface{}{"order": "desc"}},
		},
		"track_total_hits": true,
		// Aggregations: avg latency + percentile untuk seluruh result set
		"aggs": map[string]interface{}{
			"avg_duration": map[string]interface{}{
				"avg": map[string]interface{}{"field": "event.duration"},
			},
			"latency_percentiles": map[string]interface{}{
				"percentiles": map[string]interface{}{
					"field":    "event.duration",
					"percents": []float64{95, 99},
				},
			},
		},
		"_source": []string{
			"@timestamp",
			"event.dataset", "event.duration",
			"url.path", "url.full",
			"http.request.method",
			"http.response.status_code",
			"http.request.body.bytes",
			"http.response.body.bytes",
			"network.protocol", "network.community_id",
			"server.name", "destination.service.name",
			"source.ip", "source.port",
			"destination.ip", "destination.port",
			"user_agent.original",
			"http.request.referrer",
			"zeek.uid",
		},
	}

	// ── Execute ──────────────────────────────────────────────
	body, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("marshal query: %w", err)
	}

	start := time.Now()
	osReq := opensearchapi.SearchRequest{
		Index:      []string{"ndr-s1-engine1-*"},
		Body:       bytes.NewReader(body),
		Preference: "_local",
	}
	res, err := osReq.Do(ctx, r.client)
	took := time.Since(start).Milliseconds()
	if err != nil {
		return nil, fmt.Errorf("opensearch connection error: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var raw map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	// ── Extract hits ─────────────────────────────────────────
	hitsObj, _ := raw["hits"].(map[string]interface{})
	total := extractTotalHits(hitsObj)
	hitArr, _ := hitsObj["hits"].([]interface{})

	requests := make([]model.ResponseTimeItem, 0, len(hitArr))
	for _, h := range hitArr {
		hit := h.(map[string]interface{})
		src, _ := hit["_source"].(map[string]interface{})
		id, _ := hit["_id"].(string)
		requests = append(requests, parseRequest(id, src))
	}

	// ── Extract aggregations ─────────────────────────────────
	aggs, _ := raw["aggregations"].(map[string]interface{})
	avgLatencyMs, p95Ms, p99Ms := extractLatencyAggs(aggs)

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize != 0 {
		totalPages++
	}

	return &model.ResponseTimeResponse{
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
		TookMs:     took,
		TimeRange:  req.TimeRange,
		AvgLatency: avgLatencyMs,
		P95Latency: p95Ms,
		P99Latency: p99Ms,
		Requests:   requests,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// parseRequest — map Zeek http.log hit → ResponseTimeItem
// ─────────────────────────────────────────────────────────────
func parseRequest(id string, src map[string]interface{}) model.ResponseTimeItem {
	// event.duration dari Zeek = nanoseconds → konversi ke ms
	durationNs := float64Field(src, "event.duration")
	latencyMs  := durationNs / 1_000_000

	// Fallback: kalau event.duration tidak ada, coba http response latency field lain
	if latencyMs == 0 {
		if ms := float64Field(src, "http.response.duration_ms", "zeek.http.duration"); ms > 0 {
			latencyMs = ms
		}
	}

	statusCode := intField(src, "http.response.status_code")
	endpoint   := strField(src, "url.path", "url.full")
	if endpoint == "" {
		endpoint = "/"
	}

	// Service: pakai server.name → destination.service.name → destination.ip
	service := strField(src, "server.name", "destination.service.name")
	if service == "" {
		service = inferService(strField(src, "destination.ip"), intField(src, "destination.port"))
	}

	ts := strField(src, "@timestamp")

	return model.ResponseTimeItem{
		ID:           id,
		Timestamp:    ts,
		Endpoint:     endpoint,
		Method:       strings.ToUpper(strField(src, "http.request.method")),
		StatusCode:   statusCode,
		StatusClass:  statusClass(statusCode),
		LatencyMs:    math.Round(latencyMs*100) / 100,
		LatencyLabel: latencyLabel(latencyMs),
		Service:      service,
		ServerIP:     strField(src, "destination.ip"),
		ServerPort:   intField(src, "destination.port"),
		ClientIP:     strField(src, "source.ip"),
		ClientPort:   intField(src, "source.port"),
		RequestSize:  int64Field(src, "http.request.body.bytes"),
		ResponseSize: int64Field(src, "http.response.body.bytes"),
		UserAgent:    strField(src, "user_agent.original"),
		Referrer:     strField(src, "http.request.referrer"),
		Protocol:     strField(src, "network.protocol"),
		CommunityID:  strField(src, "network.community_id"),
		ZeekUID:      strField(src, "zeek.uid"),
	}
}

// ─────────────────────────────────────────────────────────────
// Aggregation extraction
// ─────────────────────────────────────────────────────────────
func extractLatencyAggs(aggs map[string]interface{}) (avg, p95, p99 float64) {
	if aggs == nil {
		return 0, 0, 0
	}

	// avg_duration (nanoseconds → ms)
	if ad, ok := aggs["avg_duration"].(map[string]interface{}); ok {
		if v, ok := ad["value"].(float64); ok {
			avg = math.Round(v/1_000_000*100) / 100
		}
	}

	// percentiles
	if lp, ok := aggs["latency_percentiles"].(map[string]interface{}); ok {
		if vals, ok := lp["values"].(map[string]interface{}); ok {
			if v, ok := vals["95.0"].(float64); ok {
				p95 = math.Round(v/1_000_000*100) / 100
			}
			if v, ok := vals["99.0"].(float64); ok {
				p99 = math.Round(v/1_000_000*100) / 100
			}
		}
	}
	return avg, p95, p99
}

// ─────────────────────────────────────────────────────────────
// Mapping helpers
// ─────────────────────────────────────────────────────────────

func statusClass(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "2xx"
	case code >= 300 && code < 400:
		return "3xx"
	case code >= 400 && code < 500:
		return "4xx"
	case code >= 500:
		return "5xx"
	}
	return "unknown"
}

func latencyLabel(ms float64) string {
	switch {
	case ms < 100:
		return "fast"
	case ms < 500:
		return "normal"
	case ms < 1000:
		return "slow"
	default:
		return "critical"
	}
}

// statusCodeRange — OpenSearch range filter untuk status class
func statusCodeRange(class string) map[string]interface{} {
	switch class {
	case "2xx":
		return map[string]interface{}{"gte": 200, "lt": 300}
	case "3xx":
		return map[string]interface{}{"gte": 300, "lt": 400}
	case "4xx":
		return map[string]interface{}{"gte": 400, "lt": 500}
	case "5xx":
		return map[string]interface{}{"gte": 500, "lt": 600}
	}
	return nil
}

// latencyRange — range filter dalam nanoseconds (Zeek event.duration)
func latencyRange(label string) map[string]interface{} {
	const msToNs = 1_000_000
	switch label {
	case "fast":   // < 100ms
		return map[string]interface{}{"lt": 100 * msToNs}
	case "normal": // 100ms–500ms
		return map[string]interface{}{"gte": 100 * msToNs, "lt": 500 * msToNs}
	case "slow":   // 500ms–1s
		return map[string]interface{}{"gte": 500 * msToNs, "lt": 1000 * msToNs}
	case "critical": // > 1s
		return map[string]interface{}{"gte": 1000 * msToNs}
	}
	return nil
}

// inferService — heuristic service name dari destination
func inferService(destIP string, destPort int) string {
	switch destPort {
	case 80, 8080:
		return "HTTP Service"
	case 443, 8443:
		return "HTTPS Service"
	case 3000:
		return "Frontend"
	case 8000, 8001:
		return "API Gateway"
	case 9200, 9300:
		return "OpenSearch"
	case 6379:
		return "Redis"
	}
	if destIP != "" {
		return destIP
	}
	return "Unknown"
}

func timeRangeGTE(tr string) string {
	switch tr {
	case "7d":
		return "now-7d/d"
	case "30d":
		return "now-30d/d"
	default:
		return "now-24h/h"
	}
}

func extractTotalHits(hits map[string]interface{}) int64 {
	if hits == nil {
		return 0
	}
	if tv, ok := hits["total"]; ok {
		switch t := tv.(type) {
		case map[string]interface{}:
			if v, ok := t["value"].(float64); ok {
				return int64(v)
			}
		case float64:
			return int64(t)
		}
	}
	return 0
}

func strField(src map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		parts := strings.SplitN(k, ".", 2)
		if len(parts) == 1 {
			if v, ok := src[k].(string); ok && v != "" {
				return v
			}
			continue
		}
		if nested, ok := src[parts[0]].(map[string]interface{}); ok {
			if v := strField(nested, parts[1]); v != "" {
				return v
			}
		}
	}
	return ""
}

func intField(src map[string]interface{}, keys ...string) int {
	for _, k := range keys {
		parts := strings.SplitN(k, ".", 2)
		if len(parts) == 1 {
			switch v := src[k].(type) {
			case float64:
				return int(v)
			case int:
				return v
			}
			continue
		}
		if nested, ok := src[parts[0]].(map[string]interface{}); ok {
			if v := intField(nested, parts[1]); v != 0 {
				return v
			}
		}
	}
	return 0
}

func int64Field(src map[string]interface{}, keys ...string) int64 {
	for _, k := range keys {
		parts := strings.SplitN(k, ".", 2)
		if len(parts) == 1 {
			if v, ok := src[k].(float64); ok {
				return int64(v)
			}
			continue
		}
		if nested, ok := src[parts[0]].(map[string]interface{}); ok {
			if v := int64Field(nested, parts[1]); v != 0 {
				return v
			}
		}
	}
	return 0
}

func float64Field(src map[string]interface{}, keys ...string) float64 {
	for _, k := range keys {
		parts := strings.SplitN(k, ".", 2)
		if len(parts) == 1 {
			if v, ok := src[k].(float64); ok {
				return v
			}
			continue
		}
		if nested, ok := src[parts[0]].(map[string]interface{}); ok {
			if v := float64Field(nested, parts[1]); v != 0 {
				return v
			}
		}
	}
	return 0
}

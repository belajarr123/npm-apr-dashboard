package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/opensearch-project/opensearch-go/v2/opensearchapi"

	"backend/internal/records/model"
)

// Index patterns yang dicari — gabungan Suricata + Zeek
const (
	suricataIndex = "logs-suricata-*"
	zeekIndex     = "logs-zeek-*"
	combinedIndex = "logs-suricata-*,logs-zeek-*"
)

type recordsRepositoryImpl struct {
	client *opensearch.Client
}

func NewRecordsRepositoryImpl(client *opensearch.Client) RecordsRepository {
	return &recordsRepositoryImpl{client: client}
}

// ──────────────────────────────────────────────
// PUBLIC: GetRecords
// ──────────────────────────────────────────────

func (r *recordsRepositoryImpl) GetRecords(ctx context.Context, req model.RecordsRequest) (*model.RecordsResponse, error) {
	// Validate & set defaults
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 1000 {
		req.PageSize = 25
	}
	if req.SortField == "" {
		req.SortField = "@timestamp"
	}
	if req.SortOrder == "" {
		req.SortOrder = "desc"
	}

	// Build query
	query, err := r.buildQuery(req)
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	// Execute search
	from := (req.Page - 1) * req.PageSize
	body := map[string]interface{}{
		"query": query,
		"from":  from,
		"size":  req.PageSize,
		"sort": []map[string]interface{}{
			{req.SortField: map[string]string{"order": req.SortOrder}},
		},
		// Source filtering: ambil semua field yang relevan
		"_source": []string{
			"@timestamp",
			"event.kind",
			"observer.product",
			"alert.signature", "alert.signature_id", "alert.category", "alert.action", "alert.severity",
			"source.ip", "source.port", "destination.ip", "destination.port",
			"network.transport", "network.community_id",
			"zeek.uid", "zeek.log_type",
			"source.bytes", "destination.bytes", "network.packets",
			"event.duration",
			"source.geo.country_name", "source.geo.city_name",
			"source.as.organization.name",
			"threat.tactic.id", "threat.tactic.name",
			"threat.technique.id", "threat.technique.name",
			"observer.name", "observer.ip",
			"rule.name", "rule.id", "rule.category",
		},
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query body: %w", err)
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex(combinedIndex),
		r.client.Search.WithBody(bytes.NewReader(bodyBytes)),
		r.client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, fmt.Errorf("opensearch search error: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		bodyData, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("opensearch error response [%s]: %s", res.Status(), string(bodyData))
	}

	// Parse response
	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode opensearch response: %w", err)
	}

	return r.parseResponse(result, req.Page, req.PageSize)
}

// ──────────────────────────────────────────────
// QUERY BUILDER
// ──────────────────────────────────────────────

func (r *recordsRepositoryImpl) buildQuery(req model.RecordsRequest) (map[string]interface{}, error) {
	mustClauses := []interface{}{}
	shouldClauses := []interface{}{}
	filterClauses := []interface{}{}

	// 1. Time range filter
	timeFilter, err := r.buildTimeFilter(req)
	if err != nil {
		return nil, err
	}
	filterClauses = append(filterClauses, timeFilter)

	// 2. Manual KQL/Lucene query
	if req.ManualQuery != "" {
		mustClauses = append(mustClauses, map[string]interface{}{
			"query_string": map[string]interface{}{
				"query":            req.ManualQuery,
				"default_operator": "AND",
				"analyze_wildcard": true,
			},
		})
	}

	// 3. Filter conditions dari UI filter builder
	for i, f := range req.Filters {
		clause, err := r.buildFilterClause(f)
		if err != nil {
			return nil, fmt.Errorf("filter[%d] error: %w", i, err)
		}
		if clause == nil {
			continue
		}

		if i == 0 || f.Logic == "AND" {
			mustClauses = append(mustClauses, clause)
		} else {
			// OR — kita wrap seluruh shouldClauses ke dalam bool
			shouldClauses = append(shouldClauses, clause)
		}
	}

	// Compose final bool query
	boolQuery := map[string]interface{}{}

	allMust := []interface{}{}
	if len(mustClauses) > 0 {
		allMust = append(allMust, mustClauses...)
	}
	if len(allMust) > 0 {
		boolQuery["must"] = allMust
	}
	if len(shouldClauses) > 0 {
		boolQuery["should"] = shouldClauses
		boolQuery["minimum_should_match"] = 1
	}
	if len(filterClauses) > 0 {
		boolQuery["filter"] = filterClauses
	}

	if len(boolQuery) == 0 {
		return map[string]interface{}{"match_all": map[string]interface{}{}}, nil
	}

	return map[string]interface{}{"bool": boolQuery}, nil
}

func (r *recordsRepositoryImpl) buildTimeFilter(req model.RecordsRequest) (map[string]interface{}, error) {
	var from, to string

	if req.TimeFrom != "" && req.TimeTo != "" {
		from = req.TimeFrom
		to = req.TimeTo
	} else {
		to = "now"
		switch req.TimeRange {
		case "15m":
			from = "now-15m"
		case "1h":
			from = "now-1h"
		case "7d":
			from = "now-7d"
		case "30d":
			from = "now-30d"
		default: // "24h" atau default
			from = "now-24h"
		}
	}

	return map[string]interface{}{
		"range": map[string]interface{}{
			"@timestamp": map[string]string{
				"gte": from,
				"lte": to,
			},
		},
	}, nil
}

func (r *recordsRepositoryImpl) buildFilterClause(f model.FilterCondition) (map[string]interface{}, error) {
	if f.Field == "" {
		return nil, nil
	}

	switch f.Operator {
	case "equals", "":
		return map[string]interface{}{
			"term": map[string]interface{}{
				f.Field: f.Value,
			},
		}, nil

	case "not_equals":
		return map[string]interface{}{
			"bool": map[string]interface{}{
				"must_not": map[string]interface{}{
					"term": map[string]interface{}{f.Field: f.Value},
				},
			},
		}, nil

	case "contains":
		return map[string]interface{}{
			"wildcard": map[string]interface{}{
				f.Field: map[string]string{"value": "*" + f.Value + "*"},
			},
		}, nil

	case "starts_with":
		return map[string]interface{}{
			"prefix": map[string]interface{}{
				f.Field: f.Value,
			},
		}, nil

	case "regex":
		return map[string]interface{}{
			"regexp": map[string]interface{}{
				f.Field: map[string]string{"value": f.Value},
			},
		}, nil

	case "exists":
		return map[string]interface{}{
			"exists": map[string]interface{}{
				"field": f.Field,
			},
		}, nil

	case "gt":
		return map[string]interface{}{
			"range": map[string]interface{}{
				f.Field: map[string]interface{}{"gt": f.Value},
			},
		}, nil

	case "lt":
		return map[string]interface{}{
			"range": map[string]interface{}{
				f.Field: map[string]interface{}{"lt": f.Value},
			},
		}, nil

	default:
		return nil, fmt.Errorf("unknown operator: %s", f.Operator)
	}
}

// ──────────────────────────────────────────────
// RESPONSE PARSER
// ──────────────────────────────────────────────

func (r *recordsRepositoryImpl) parseResponse(result map[string]interface{}, page, pageSize int) (*model.RecordsResponse, error) {
	took, _ := result["took"].(float64)

	hitsObj, ok := result["hits"].(map[string]interface{})
	if !ok {
		return &model.RecordsResponse{Page: page, PageSize: pageSize}, nil
	}

	// Total hits
	var total int64
	if totalObj, ok := hitsObj["total"].(map[string]interface{}); ok {
		if v, ok := totalObj["value"].(float64); ok {
			total = int64(v)
		}
	}

	// Parse hits
	hitsArr, _ := hitsObj["hits"].([]interface{})
	records := make([]model.Record, 0, len(hitsArr))

	for _, h := range hitsArr {
		hit, ok := h.(map[string]interface{})
		if !ok {
			continue
		}

		id, _ := hit["_id"].(string)
		src, _ := hit["_source"].(map[string]interface{})
		if src == nil {
			continue
		}

		rec := r.parseHitSource(id, src)
		records = append(records, rec)
	}

	return &model.RecordsResponse{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Records:  records,
		Took:     int(took),
	}, nil
}

func (r *recordsRepositoryImpl) parseHitSource(id string, src map[string]interface{}) model.Record {
	rec := model.Record{ID: id}

	// Timestamp
	if ts, ok := src["@timestamp"].(string); ok {
		if t, err := time.Parse(time.RFC3339Nano, ts); err == nil {
			rec.Timestamp = t
		}
	}

	// Log type
	if prod := r.getNestedString(src, "observer.product"); prod != "" {
		rec.LogType = strings.ToLower(prod)
	} else if kind := r.getNestedString(src, "event.kind"); kind != "" {
		rec.LogType = kind
	}

	// Alert fields
	rec.AlertSignature = r.getNestedString(src, "alert.signature")
	if rec.AlertSignature == "" {
		rec.AlertSignature = r.getNestedString(src, "rule.name")
	}

	if sid, ok := r.getNestedFloat(src, "alert.signature_id"); ok {
		rec.AlertSignatureID = int64(sid)
	}
	if sid, ok := r.getNestedFloat(src, "rule.id"); ok && rec.AlertSignatureID == 0 {
		rec.AlertSignatureID = int64(sid)
	}

	rec.AlertCategory = r.getNestedString(src, "alert.category")
	if rec.AlertCategory == "" {
		rec.AlertCategory = r.getNestedString(src, "rule.category")
	}
	rec.AlertAction = r.getNestedString(src, "alert.action")

	if sev, ok := r.getNestedFloat(src, "alert.severity"); ok {
		rec.AlertSeverity = int(sev)
	}

	// Network
	rec.SrcIP = r.getNestedString(src, "source.ip")
	rec.DestIP = r.getNestedString(src, "destination.ip")
	rec.Proto = r.getNestedString(src, "network.transport")
	if rec.Proto == "" {
		rec.Proto = r.getNestedString(src, "network.protocol")
	}

	if p, ok := r.getNestedFloat(src, "source.port"); ok {
		rec.SrcPort = int(p)
	}
	if p, ok := r.getNestedFloat(src, "destination.port"); ok {
		rec.DestPort = int(p)
	}

	// Zeek enrichment
	rec.CommunityID = r.getNestedString(src, "network.community_id")
	rec.ZeekUID = r.getNestedString(src, "zeek.uid")
	rec.ZeekLogType = r.getNestedString(src, "zeek.log_type")

	if v, ok := r.getNestedFloat(src, "source.bytes"); ok {
		rec.FlowBytesSent = int64(v)
	}
	if v, ok := r.getNestedFloat(src, "destination.bytes"); ok {
		rec.FlowBytesReceived = int64(v)
	}
	if v, ok := r.getNestedFloat(src, "network.packets"); ok {
		rec.FlowPackets = int64(v)
	}
	if v, ok := r.getNestedFloat(src, "event.duration"); ok {
		// OpenSearch stores duration in nanoseconds
		rec.FlowDurationMs = v / 1_000_000
	}

	// Geo
	rec.SrcCountry = r.getNestedString(src, "source.geo.country_name")
	rec.SrcCity = r.getNestedString(src, "source.geo.city_name")
	rec.SrcASN = r.getNestedString(src, "source.as.organization.name")

	// MITRE ATT&CK
	rec.TacticID = r.getNestedString(src, "threat.tactic.id")
	rec.TacticName = r.getNestedString(src, "threat.tactic.name")
	rec.TechniqueID = r.getNestedString(src, "threat.technique.id")
	rec.TechniqueName = r.getNestedString(src, "threat.technique.name")

	// Observer / Sensor
	rec.SensorName = r.getNestedString(src, "observer.name")
	rec.SensorIP = r.getNestedString(src, "observer.ip")

	return rec
}

// ──────────────────────────────────────────────
// HELPERS
// ──────────────────────────────────────────────

// getNestedString mendukung dot-notation path seperti "alert.signature"
func (r *recordsRepositoryImpl) getNestedString(src map[string]interface{}, path string) string {
	val := r.getNestedValue(src, path)
	if val == nil {
		return ""
	}
	s, _ := val.(string)
	return s
}

func (r *recordsRepositoryImpl) getNestedFloat(src map[string]interface{}, path string) (float64, bool) {
	val := r.getNestedValue(src, path)
	if val == nil {
		return 0, false
	}
	f, ok := val.(float64)
	return f, ok
}

func (r *recordsRepositoryImpl) getNestedValue(src map[string]interface{}, path string) interface{} {
	parts := strings.SplitN(path, ".", 2)
	if len(parts) == 1 {
		return src[parts[0]]
	}

	// Support both nested objects AND flat dot-notation keys
	if nested, ok := src[parts[0]].(map[string]interface{}); ok {
		return r.getNestedValue(nested, parts[1])
	}

	// Try flat key
	if v, ok := src[path]; ok {
		return v
	}
	return nil
}

// Compile-time check
var _ RecordsRepository = (*recordsRepositoryImpl)(nil)

// ──────────────────────────────────────────────
// opensearchapi helper (compile shim)
// ──────────────────────────────────────────────
var _ = opensearchapi.SearchRequest{}

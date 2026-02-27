package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/opensearch-project/opensearch-go/v2/opensearchapi"

	"backend/internal/events_detail/model"
)

// EventsDetailRepository — interface untuk repository
type EventsDetailRepository interface {
	GetEvents(ctx context.Context, req model.EventsDetailRequest) (*model.EventsDetailResponse, error)
}

type eventsDetailRepositoryImpl struct {
	client *opensearch.Client
}

func NewEventsDetailRepository(client *opensearch.Client) EventsDetailRepository {
	return &eventsDetailRepositoryImpl{client: client}
}

// ─────────────────────────────────────────────────────────────
// GetEvents — query multi-index Suricata + Zeek lalu merge hits
// ─────────────────────────────────────────────────────────────
func (r *eventsDetailRepositoryImpl) GetEvents(
	ctx context.Context,
	req model.EventsDetailRequest,
) (*model.EventsDetailResponse, error) {
	// Sanitize pagination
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

	// Bangun query Suricata & Zeek secara parallel
	type result struct {
		events []model.EventDetail
		total  int64
		took   int64
		err    error
	}

	suricataCh := make(chan result, 1)
	zeekCh := make(chan result, 1)

	go func() {
		events, total, took, err := r.querySuricata(ctx, req, from)
		suricataCh <- result{events, total, took, err}
	}()
	go func() {
		events, total, took, err := r.queryZeek(ctx, req, from)
		zeekCh <- result{events, total, took, err}
	}()

	sr := <-suricataCh
	zr := <-zeekCh

	if sr.err != nil && zr.err != nil {
		return nil, fmt.Errorf("both engines failed: suricata=%w, zeek=%s", sr.err, zr.err)
	}

	// Merge events dari kedua engine: interleave berdasarkan urutan insert
	// Frontend tidak perlu re-sort karena kita minta desc dari masing-masing engine
	merged := mergeEvents(sr.events, zr.events, req.PageSize)
	total := sr.total + zr.total
	took := sr.took
	if zr.took > took {
		took = zr.took
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize != 0 {
		totalPages++
	}

	return &model.EventsDetailResponse{
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
		TookMs:     took,
		TimeRange:  req.TimeRange,
		Events:     merged,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// querySuricata — query ndr-s1-engine2-*
// ─────────────────────────────────────────────────────────────
func (r *eventsDetailRepositoryImpl) querySuricata(
	ctx context.Context,
	req model.EventsDetailRequest,
	from int,
) ([]model.EventDetail, int64, int64, error) {
	gte := timeRangeGTE(req.TimeRange)

	filter := []map[string]interface{}{
		{"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
	}

	// Filter by severity
	if sev := severityToInt(req.Severity); sev > 0 {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"event.severity": sev},
		})
	}

	// Source filter: kalau user minta hanya Zeek, skip Suricata
	if req.Source == "zeek" {
		return nil, 0, 0, nil
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": filter,
			},
		},
		"from": from,
		"size": req.PageSize,
		"sort": []map[string]interface{}{
			{"@timestamp": map[string]interface{}{"order": "desc"}},
		},
		"track_total_hits": true,
		"_source": []string{
			"@timestamp",
			"event.kind", "event.severity", "event.dataset",
			"rule.name", "rule.category",
			"source.ip", "source.port",
			"destination.ip", "destination.port",
			"network.transport", "network.community_id",
			"source.geo.country_name", "source.geo.country_iso_code",
			"threat.tactic.name", "threat.technique.name",
		},
	}

	// Free-text search
	if req.Search != "" {
		query["query"].(map[string]interface{})["bool"].(map[string]interface{})["must"] = []map[string]interface{}{
			{
				"query_string": map[string]interface{}{
					"query":            req.Search,
					"fields":           []string{"rule.name", "rule.category", "source.ip", "destination.ip", "network.transport"},
					"default_operator": "AND",
					"lenient":          true,
				},
			},
		}
	}

	start := time.Now()
	hits, total, err := r.execQuery(ctx, []string{"ndr-s1-engine2-*"}, query)
	took := time.Since(start).Milliseconds()
	if err != nil {
		return nil, 0, took, err
	}

	events := make([]model.EventDetail, 0, len(hits))
	for _, h := range hits {
		hit := h.(map[string]interface{})
		src, _ := hit["_source"].(map[string]interface{})
		id, _ := hit["_id"].(string)
		events = append(events, parseSuricataEvent(id, src))
	}

	return events, total, took, nil
}

// ─────────────────────────────────────────────────────────────
// queryZeek — query ndr-s1-engine1-*
// ─────────────────────────────────────────────────────────────
func (r *eventsDetailRepositoryImpl) queryZeek(
	ctx context.Context,
	req model.EventsDetailRequest,
	from int,
) ([]model.EventDetail, int64, int64, error) {
	gte := timeRangeGTE(req.TimeRange)

	// Severity filter: Zeek selalu "info", jika user filter severity tinggi → skip
	if req.Severity == "critical" || req.Severity == "high" || req.Severity == "medium" {
		return nil, 0, 0, nil
	}
	// Source filter
	if req.Source == "suricata" {
		return nil, 0, 0, nil
	}

	filter := []map[string]interface{}{
		{"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
		// Hanya ambil log yang punya source.ip (ada koneksi network)
		{"exists": map[string]interface{}{"field": "source.ip"}},
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": filter,
			},
		},
		"from": from,
		"size": req.PageSize,
		"sort": []map[string]interface{}{
			{"@timestamp": map[string]interface{}{"order": "desc"}},
		},
		"track_total_hits": true,
		"_source": []string{
			"@timestamp",
			"event.dataset", "event.kind",
			"log_type", "zeek.log_type",
			"source.ip", "source.port",
			"destination.ip", "destination.port",
			"network.transport", "network.protocol",
			"network.community_id", "zeek.uid",
			"source.geo.country_name", "source.geo.country_iso_code",
			"threat.tactic.name", "threat.technique.name",
		},
	}

	// Free-text search
	if req.Search != "" {
		query["query"].(map[string]interface{})["bool"].(map[string]interface{})["must"] = []map[string]interface{}{
			{
				"query_string": map[string]interface{}{
					"query":            req.Search,
					"fields":           []string{"source.ip", "destination.ip", "network.transport", "network.protocol", "log_type"},
					"default_operator": "AND",
					"lenient":          true,
				},
			},
		}
	}

	start := time.Now()
	hits, total, err := r.execQuery(ctx, []string{"ndr-s1-engine1-*"}, query)
	took := time.Since(start).Milliseconds()
	if err != nil {
		return nil, 0, took, err
	}

	events := make([]model.EventDetail, 0, len(hits))
	for _, h := range hits {
		hit := h.(map[string]interface{})
		src, _ := hit["_source"].(map[string]interface{})
		id, _ := hit["_id"].(string)
		events = append(events, parseZeekEvent(id, src))
	}

	return events, total, took, nil
}

// ─────────────────────────────────────────────────────────────
// execQuery — eksekusi query ke OpenSearch
// ─────────────────────────────────────────────────────────────
func (r *eventsDetailRepositoryImpl) execQuery(
	ctx context.Context,
	indices []string,
	query map[string]interface{},
) ([]interface{}, int64, error) {
	body, err := json.Marshal(query)
	if err != nil {
		return nil, 0, fmt.Errorf("marshal query: %w", err)
	}

	req := opensearchapi.SearchRequest{
		Index:      indices,
		Body:       bytes.NewReader(body),
		Preference: "_local",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, 0, fmt.Errorf("opensearch connection error: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, 0, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, 0, fmt.Errorf("decode response: %w", err)
	}

	hitsObj, _ := result["hits"].(map[string]interface{})
	total := extractTotalHits(hitsObj)

	var hits []interface{}
	if arr, ok := hitsObj["hits"].([]interface{}); ok {
		hits = arr
	}

	return hits, total, nil
}

// ─────────────────────────────────────────────────────────────
// Event parsers
// ─────────────────────────────────────────────────────────────

func parseSuricataEvent(id string, src map[string]interface{}) model.EventDetail {
	sev := intField(src, "event.severity")
	sevLabel := suricataSeverityLabel(sev)

	// Protocol: transport + dest port
	proto := strings.ToUpper(strField(src, "network.transport"))
	destPort := intField(src, "destination.port")
	protocol := proto
	if destPort > 0 && proto != "" {
		protocol = fmt.Sprintf("%s/%d", proto, destPort)
	}

	// Event type dari rule.category
	evType := strField(src, "rule.category")
	if evType == "" {
		evType = "Unknown"
	}

	return model.EventDetail{
		ID:             id,
		Timestamp:      strField(src, "@timestamp"),
		Source:         "Suricata",
		EventType:      evType,
		LogType:        "alert",
		Severity:       sev,
		SeverityLabel:  sevLabel,
		SrcIP:          strField(src, "source.ip"),
		SrcPort:        intField(src, "source.port"),
		DestIP:         strField(src, "destination.ip"),
		DestPort:       destPort,
		Protocol:       protocol,
		AlertSignature: strField(src, "rule.name"),
		AlertAction:    alertActionLabel(strField(src, "event.kind")),
		CommunityID:    strField(src, "network.community_id"),
		SrcCountry:     strField(src, "source.geo.country_name"),
		SrcCountryISO:  strField(src, "source.geo.country_iso_code"),
		TacticName:     strField(src, "threat.tactic.name"),
		TechniqueName:  strField(src, "threat.technique.name"),
	}
}

func parseZeekEvent(id string, src map[string]interface{}) model.EventDetail {
	// Determine log type dari zeek.log_type atau log_type atau event.dataset
	logType := strField(src, "zeek.log_type", "log_type")
	if logType == "" {
		ds := strField(src, "event.dataset")
		if strings.HasPrefix(ds, "zeek.") {
			logType = strings.TrimPrefix(ds, "zeek.")
		}
	}

	// Event type = log type label (DNS, HTTP, SSL, Files, Conn, Notice, etc.)
	evType := strings.ToUpper(logType)
	if evType == "" {
		evType = "CONN"
	}

	// Protocol
	proto := strings.ToUpper(strField(src, "network.transport"))
	destPort := intField(src, "destination.port")
	protocol := proto
	if destPort > 0 && proto != "" {
		protocol = fmt.Sprintf("%s/%d", proto, destPort)
	} else if app := strField(src, "network.protocol"); app != "" {
		protocol = strings.ToUpper(app)
	}

	return model.EventDetail{
		ID:            id,
		Timestamp:     strField(src, "@timestamp"),
		Source:        "Zeek",
		EventType:     evType,
		LogType:       logType,
		Severity:      4, // Zeek = info/low by default
		SeverityLabel: "info",
		SrcIP:         strField(src, "source.ip"),
		SrcPort:       intField(src, "source.port"),
		DestIP:        strField(src, "destination.ip"),
		DestPort:      destPort,
		Protocol:      protocol,
		CommunityID:   strField(src, "network.community_id"),
		ZeekUID:       strField(src, "zeek.uid"),
		SrcCountry:    strField(src, "source.geo.country_name"),
		SrcCountryISO: strField(src, "source.geo.country_iso_code"),
		TacticName:    strField(src, "threat.tactic.name"),
		TechniqueName: strField(src, "threat.technique.name"),
	}
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

func mergeEvents(suricata, zeek []model.EventDetail, maxSize int) []model.EventDetail {
	merged := make([]model.EventDetail, 0, len(suricata)+len(zeek))
	si, zi := 0, 0
	for si < len(suricata) && zi < len(zeek) {
		// Interleave: sort by timestamp desc (both already sorted desc)
		if suricata[si].Timestamp >= zeek[zi].Timestamp {
			merged = append(merged, suricata[si])
			si++
		} else {
			merged = append(merged, zeek[zi])
			zi++
		}
		if len(merged) >= maxSize {
			return merged
		}
	}
	for si < len(suricata) && len(merged) < maxSize {
		merged = append(merged, suricata[si])
		si++
	}
	for zi < len(zeek) && len(merged) < maxSize {
		merged = append(merged, zeek[zi])
		zi++
	}
	return merged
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

// strField — ambil string dari nested map dengan dot notation, coba beberapa key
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

// intField — ambil int dari nested map dengan dot notation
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

func timeRangeGTE(tr string) string {
	switch tr {
	case "7d":
		return "now-7d/d"
	case "30d":
		return "now-30d/d"
	default: // "24h"
		return "now-24h/h"
	}
}

func severityToInt(label string) int {
	switch strings.ToLower(label) {
	case "critical":
		return 1
	case "high":
		return 2
	case "medium":
		return 3
	case "low":
		return 4
	}
	return 0
}

func suricataSeverityLabel(sev int) string {
	switch sev {
	case 1:
		return "critical"
	case 2:
		return "high"
	case 3:
		return "medium"
	case 4:
		return "low"
	}
	return "info"
}

func alertActionLabel(kind string) string {
	switch kind {
	case "alert":
		return "detected"
	case "deny":
		return "blocked"
	case "allowed":
		return "allowed"
	}
	return "detected"
}

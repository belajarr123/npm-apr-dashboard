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

	"backend/internal/critical_incidents_detail/model"
)

// CriticalIncidentsDetailRepository — interface
type CriticalIncidentsDetailRepository interface {
	GetIncidents(ctx context.Context, req model.CriticalIncidentRequest) (*model.CriticalIncidentResponse, error)
}

type criticalIncidentsDetailRepositoryImpl struct {
	client *opensearch.Client
}

func NewCriticalIncidentsDetailRepository(client *opensearch.Client) CriticalIncidentsDetailRepository {
	return &criticalIncidentsDetailRepositoryImpl{client: client}
}

// ─────────────────────────────────────────────────────────────
// GetIncidents — query soc-incidents-* (SOC Incident Management)
// Hanya ambil incident yang aktif (status bukan "closed")
// ─────────────────────────────────────────────────────────────
func (r *criticalIncidentsDetailRepositoryImpl) GetIncidents(
	ctx context.Context,
	req model.CriticalIncidentRequest,
) (*model.CriticalIncidentResponse, error) {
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

	// ── Build filter clauses ─────────────────────────────────
	filter := []map[string]interface{}{
		// Hanya incident (bukan raw alert)
		{"term": map[string]interface{}{"event.kind": "incident"}},
		// Time range berdasarkan event.created
		{"range": map[string]interface{}{
			"event.created": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
	}

	// Filter severity (P1=1, P2=2, P3=3, P4=4)
	if sev := severityToInt(req.Severity); sev > 0 {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"event.severity": sev},
		})
	}

	// Filter status
	if req.Status != "" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"incident.status": strings.ToLower(req.Status)},
		})
	}

	// Filter assigned / unassigned
	switch strings.ToLower(req.Assigned) {
	case "assigned":
		filter = append(filter, map[string]interface{}{
			"exists": map[string]interface{}{"field": "incident.assignee.name"},
		})
	case "unassigned":
		filter = append(filter, map[string]interface{}{
			"bool": map[string]interface{}{
				"must_not": map[string]interface{}{
					"exists": map[string]interface{}{"field": "incident.assignee.name"},
				},
			},
		})
	}

	// ── Build full query ─────────────────────────────────────
	boolQuery := map[string]interface{}{"filter": filter}

	// Free-text search
	if req.Search != "" {
		boolQuery["must"] = []map[string]interface{}{
			{
				"query_string": map[string]interface{}{
					"query": req.Search,
					"fields": []string{
						"incident.id^3",
						"incident.title^2",
						"incident.assignee.name",
						"threat.technique.id",
						"incident.tags",
					},
					"default_operator": "AND",
					"lenient":          true,
				},
			},
		}
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{"bool": boolQuery},
		"from":  from,
		"size":  req.PageSize,
		"sort": []map[string]interface{}{
			// Critical first, kemudian terbaru
			{"event.severity": map[string]interface{}{"order": "asc"}},
			{"event.created": map[string]interface{}{"order": "desc"}},
		},
		"track_total_hits": true,
		"_source": []string{
			"event.created", "event.updated", "event.severity", "event.kind",
			"incident.id", "incident.title", "incident.status",
			"incident.assignee.name", "incident.assignee.id",
			"incident.description", "incident.source", "incident.tags",
			"incident.affected_hosts",
			"threat.technique.id", "threat.technique.name",
			"threat.tactic.id", "threat.tactic.name",
		},
	}

	// ── Execute query ────────────────────────────────────────
	body, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("marshal query: %w", err)
	}

	start := time.Now()
	req2 := opensearchapi.SearchRequest{
		Index:      []string{"soc-incidents-*"},
		Body:       bytes.NewReader(body),
		Preference: "_local",
	}
	res, err := req2.Do(ctx, r.client)
	took := time.Since(start).Milliseconds()
	if err != nil {
		return nil, fmt.Errorf("opensearch connection error: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	// ── Parse hits ───────────────────────────────────────────
	hitsObj, _ := result["hits"].(map[string]interface{})
	total := extractTotalHits(hitsObj)

	var hitArr []interface{}
	if arr, ok := hitsObj["hits"].([]interface{}); ok {
		hitArr = arr
	}

	now := time.Now()
	incidents := make([]model.CriticalIncident, 0, len(hitArr))
	for _, h := range hitArr {
		hit := h.(map[string]interface{})
		src, _ := hit["_source"].(map[string]interface{})
		id, _ := hit["_id"].(string)
		incidents = append(incidents, parseIncident(id, src, now))
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize != 0 {
		totalPages++
	}

	return &model.CriticalIncidentResponse{
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
		TookMs:     took,
		TimeRange:  req.TimeRange,
		Incidents:  incidents,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// parseIncident — map OpenSearch hit → CriticalIncident
// ─────────────────────────────────────────────────────────────
func parseIncident(id string, src map[string]interface{}, now time.Time) model.CriticalIncident {
	sev := intField(src, "event.severity")
	createdAt := strField(src, "event.created")
	incStatus := strings.ToLower(strField(src, "incident.status"))

	assigneeName := strField(src, "incident.assignee.name")
	if assigneeName == "" {
		assigneeName = "— Unassigned —"
	}

	// Hitung open since
	openSince := ""
	if createdAt != "" {
		if t, err := time.Parse(time.RFC3339, createdAt); err == nil {
			openSince = formatDuration(now.Sub(t))
		}
	}

	return model.CriticalIncident{
		ID:                 id,
		IncidentID:         strField(src, "incident.id"),
		Title:              strField(src, "incident.title"),
		CreatedAt:          createdAt,
		UpdatedAt:          strField(src, "event.updated"),
		Severity:           sev,
		SeverityLabel:      severityLabel(sev),
		SeverityTitle:      severityTitle(sev),
		AssigneeName:       assigneeName,
		AssigneeID:         strField(src, "incident.assignee.id"),
		OpenSince:          openSince,
		MitreTechniqueID:   strField(src, "threat.technique.id"),
		MitreTechniqueName: strField(src, "threat.technique.name"),
		MitreTacticID:      strField(src, "threat.tactic.id"),
		MitreTacticName:    strField(src, "threat.tactic.name"),
		Status:             incStatus,
		StatusLabel:        statusLabel(incStatus),
		Description:        strField(src, "incident.description"),
		Source:             strField(src, "incident.source"),
		AffectedIPs:        strField(src, "incident.affected_hosts"),
		Tags:               strField(src, "incident.tags"),
	}
}

// ─────────────────────────────────────────────────────────────
// Mapping helpers
// ─────────────────────────────────────────────────────────────

func severityLabel(sev int) string {
	switch sev {
	case 1:
		return "p1"
	case 2:
		return "p2"
	case 3:
		return "p3"
	case 4:
		return "p4"
	}
	return "p4"
}

func severityTitle(sev int) string {
	switch sev {
	case 1:
		return "P1 Critical"
	case 2:
		return "P2 High"
	case 3:
		return "P3 Medium"
	case 4:
		return "P4 Low"
	}
	return "P4 Low"
}

func severityToInt(label string) int {
	switch strings.ToLower(label) {
	case "p1", "critical":
		return 1
	case "p2", "high":
		return 2
	case "p3", "medium":
		return 3
	case "p4", "low":
		return 4
	}
	return 0
}

func statusLabel(status string) string {
	switch strings.ToLower(status) {
	case "new":
		return "New"
	case "investigating":
		return "Investigating"
	case "contained":
		return "Contained"
	case "mitigated":
		return "Mitigated"
	case "resolved":
		return "Resolved"
	case "closed":
		return "Closed"
	}
	return "New"
}

func formatDuration(d time.Duration) string {
	if d < 0 {
		return "0m"
	}
	h := int(math.Floor(d.Hours()))
	m := int(math.Floor(d.Minutes())) % 60
	if h == 0 {
		return fmt.Sprintf("%dm", m)
	}
	return fmt.Sprintf("%dh %02dm", h, m)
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

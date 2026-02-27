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

	"backend/internal/threats_detail/model"
)

// ThreatsDetailRepository — interface
type ThreatsDetailRepository interface {
	GetThreats(ctx context.Context, req model.ThreatDetailRequest) (*model.ThreatDetailResponse, error)
}

type threatsDetailRepositoryImpl struct {
	client *opensearch.Client
}

func NewThreatsDetailRepository(client *opensearch.Client) ThreatsDetailRepository {
	return &threatsDetailRepositoryImpl{client: client}
}

// ─────────────────────────────────────────────────────────────
// GetThreats — query HANYA ndr-s1-engine2-* (Suricata alerts)
// Threats = event.kind:"alert" dengan filter severity & category
// ─────────────────────────────────────────────────────────────
func (r *threatsDetailRepositoryImpl) GetThreats(
	ctx context.Context,
	req model.ThreatDetailRequest,
) (*model.ThreatDetailResponse, error) {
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
		// Hanya ambil Suricata alerts
		{"term": map[string]interface{}{"event.kind": "alert"}},
		// Time range
		{"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
		// Alert harus punya rule.name (threat signature)
		{"exists": map[string]interface{}{"field": "rule.name"}},
	}

	// Filter severity
	if sev := severityToInt(req.Severity); sev > 0 {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"event.severity": sev},
		})
	}

	// Filter category → map ke rule.category keywords
	if catFilter := categoryToRuleCategories(req.Category); len(catFilter) > 0 {
		if len(catFilter) == 1 {
			filter = append(filter, map[string]interface{}{
				"wildcard": map[string]interface{}{
					"rule.category": map[string]interface{}{
						"value":            catFilter[0],
						"case_insensitive": true,
					},
				},
			})
		} else {
			shouldClauses := make([]map[string]interface{}, 0, len(catFilter))
			for _, kw := range catFilter {
				shouldClauses = append(shouldClauses, map[string]interface{}{
					"wildcard": map[string]interface{}{
						"rule.category": map[string]interface{}{
							"value":            kw,
							"case_insensitive": true,
						},
					},
				})
			}
			filter = append(filter, map[string]interface{}{
				"bool": map[string]interface{}{"should": shouldClauses, "minimum_should_match": 1},
			})
		}
	}

	// Filter action (alert.action / event.action)
	if req.Action != "" {
		actionKeyword := actionToKeyword(req.Action)
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"event.action": actionKeyword},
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
						"rule.name^3",       // boost signature match
						"rule.category^2",
						"source.ip",
						"destination.ip",
						"threat.tactic.name",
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
			{"@timestamp": map[string]interface{}{"order": "desc"}},
			// Secondary sort: critical first jika timestamp sama
			{"event.severity": map[string]interface{}{"order": "asc"}},
		},
		"track_total_hits": true,
		"_source": []string{
			"@timestamp",
			"event.kind", "event.severity", "event.action", "event.duration",
			"rule.id", "rule.name", "rule.category",
			"source.ip", "source.port",
			"source.geo.country_name", "source.geo.country_iso_code",
			"source.as.organization.name",
			"destination.ip", "destination.port",
			"network.transport", "network.community_id",
			"threat.tactic.id", "threat.tactic.name",
			"threat.technique.id", "threat.technique.name",
		},
	}

	// ── Execute query ────────────────────────────────────────
	body, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("marshal query: %w", err)
	}

	start := time.Now()
	req2 := opensearchapi.SearchRequest{
		Index:      []string{"ndr-s1-engine2-*"},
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

	threats := make([]model.ThreatDetail, 0, len(hitArr))
	for _, h := range hitArr {
		hit := h.(map[string]interface{})
		src, _ := hit["_source"].(map[string]interface{})
		id, _ := hit["_id"].(string)
		threats = append(threats, parseThreat(id, src))
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize != 0 {
		totalPages++
	}

	return &model.ThreatDetailResponse{
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
		TookMs:     took,
		TimeRange:  req.TimeRange,
		Threats:    threats,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// parseThreat — map Suricata hit → ThreatDetail
// ─────────────────────────────────────────────────────────────
func parseThreat(id string, src map[string]interface{}) model.ThreatDetail {
	sev := intField(src, "event.severity")
	rawCategory := strField(src, "rule.category")
	ruleName := strField(src, "rule.name")

	proto := strings.ToUpper(strField(src, "network.transport"))
	destPort := intField(src, "destination.port")
	protocol := proto
	if destPort > 0 && proto != "" {
		protocol = fmt.Sprintf("%s/%d", proto, destPort)
	}

	return model.ThreatDetail{
		ID:             id,
		Timestamp:      strField(src, "@timestamp"),
		ThreatType:     categoryToThreatType(rawCategory),
		ThreatCategory: rawCategory,
		Severity:       sev,
		SeverityLabel:  severityLabel(sev),
		SrcIP:          strField(src, "source.ip"),
		SrcPort:        intField(src, "source.port"),
		DestIP:         strField(src, "destination.ip"),
		DestPort:       destPort,
		Protocol:       protocol,
		Action:         actionLabel(strField(src, "event.action")),
		Description:    shortenDescription(ruleName),
		AlertSignature: ruleName,
		CommunityID:    strField(src, "network.community_id"),
		SrcCountry:     strField(src, "source.geo.country_name"),
		SrcCountryISO:  strField(src, "source.geo.country_iso_code"),
		SrcASN:         strField(src, "source.as.organization.name"),
		TacticID:       strField(src, "threat.tactic.id"),
		TacticName:     strField(src, "threat.tactic.name"),
		TechniqueID:    strField(src, "threat.technique.id"),
		TechniqueName:  strField(src, "threat.technique.name"),
	}
}

// ─────────────────────────────────────────────────────────────
// Mapping helpers
// ─────────────────────────────────────────────────────────────

// categoryToThreatType — map rule.category Suricata ke threat type label
// yang sesuai dengan badge di widget mockup
func categoryToThreatType(category string) string {
	cat := strings.ToLower(category)
	switch {
	case strings.Contains(cat, "malware") || strings.Contains(cat, "trojan") ||
		strings.Contains(cat, "virus") || strings.Contains(cat, "botnet") ||
		strings.Contains(cat, "rat") || strings.Contains(cat, "backdoor"):
		return "Malware"
	case strings.Contains(cat, "phishing") || strings.Contains(cat, "social") ||
		strings.Contains(cat, "spear"):
		return "Phishing"
	case strings.Contains(cat, "ransomware") || strings.Contains(cat, "wanna") ||
		strings.Contains(cat, "crypto") || strings.Contains(cat, "lockbit"):
		return "Ransomware"
	case strings.Contains(cat, "apt") || strings.Contains(cat, "advanced") ||
		strings.Contains(cat, "targeted") || strings.Contains(cat, "nation"):
		return "APT"
	case strings.Contains(cat, "dos") || strings.Contains(cat, "ddos") ||
		strings.Contains(cat, "flood") || strings.Contains(cat, "amplif"):
		return "DoS"
	case strings.Contains(cat, "intrusion") || strings.Contains(cat, "exploit") ||
		strings.Contains(cat, "rce") || strings.Contains(cat, "brute"):
		return "Intrusion"
	case strings.Contains(cat, "exfil") || strings.Contains(cat, "data theft") ||
		strings.Contains(cat, "tunnel") || strings.Contains(cat, "dns tunnel"):
		return "Exfiltration"
	case strings.Contains(cat, "recon") || strings.Contains(cat, "scan") ||
		strings.Contains(cat, "probe") || strings.Contains(cat, "sweep"):
		return "Recon"
	default:
		// Fallback: pakai category asli jika tidak dikenal
		if category == "" {
			return "Unknown"
		}
		return category
	}
}

// categoryToRuleCategories — map filter category → wildcard patterns untuk rule.category
func categoryToRuleCategories(category string) []string {
	switch strings.ToLower(category) {
	case "malware":
		return []string{"*malware*", "*trojan*", "*virus*", "*botnet*", "*rat*", "*backdoor*"}
	case "phishing":
		return []string{"*phishing*", "*social*", "*spear*"}
	case "ransomware":
		return []string{"*ransomware*", "*wanna*", "*crypto*", "*lockbit*"}
	case "apt":
		return []string{"*apt*", "*advanced*", "*targeted*"}
	case "dos":
		return []string{"*dos*", "*ddos*", "*flood*", "*amplif*"}
	case "intrusion":
		return []string{"*intrusion*", "*exploit*", "*rce*", "*brute*"}
	case "exfiltration":
		return []string{"*exfil*", "*tunnel*", "*data*theft*"}
	case "recon":
		return []string{"*recon*", "*scan*", "*probe*", "*sweep*"}
	}
	return nil // "" = all categories
}

func actionToKeyword(action string) string {
	switch strings.ToLower(action) {
	case "blocked":
		return "blocked"
	case "quarantined":
		return "quarantined"
	case "monitored":
		return "allowed" // Suricata: "allowed" = monitored/pass
	case "allowed":
		return "allowed"
	}
	return action
}

func actionLabel(eventAction string) string {
	switch strings.ToLower(eventAction) {
	case "blocked", "deny", "drop":
		return "blocked"
	case "quarantined", "quarantine":
		return "quarantined"
	case "allowed", "pass", "accept":
		return "allowed"
	case "alert", "detected":
		return "monitored"
	}
	if eventAction == "" {
		return "monitored"
	}
	return eventAction
}

func shortenDescription(ruleName string) string {
	if len(ruleName) <= 60 {
		return ruleName
	}
	return ruleName[:57] + "…"
}

func severityLabel(sev int) string {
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

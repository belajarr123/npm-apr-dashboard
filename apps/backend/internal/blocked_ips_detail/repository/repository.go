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

	"backend/internal/blocked_ips_detail/model"
)

// BlockedIPsDetailRepository — interface
type BlockedIPsDetailRepository interface {
	GetBlockedIPs(ctx context.Context, req model.BlockedIPRequest) (*model.BlockedIPResponse, error)
}

type blockedIPsDetailRepositoryImpl struct {
	client *opensearch.Client
}

func NewBlockedIPsDetailRepository(client *opensearch.Client) BlockedIPsDetailRepository {
	return &blockedIPsDetailRepositoryImpl{client: client}
}

// ─────────────────────────────────────────────────────────────
// GetBlockedIPs — query dua index:
//   1. ndr-s1-engine2-* (Suricata: event.action = "blocked"/"drop")
//   2. ndr-blocklist-*  (manual analyst + threat feed entries)
//
// Strategi: query ndr-blocklist-* sebagai primary source of truth
// untuk blocked IPs (lebih terstruktur). Suricata events dipakai
// sebagai enrichment: total_attempts, rule info.
// ─────────────────────────────────────────────────────────────
func (r *blockedIPsDetailRepositoryImpl) GetBlockedIPs(
	ctx context.Context,
	req model.BlockedIPRequest,
) (*model.BlockedIPResponse, error) {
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
		// Time range: kapan IP diblok
		{"range": map[string]interface{}{
			"event.created": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
		// Hanya event block
		{"terms": map[string]interface{}{
			"event.action": []string{"blocked", "drop", "deny", "block"},
		}},
	}

	// Filter source
	if req.Source != "" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{
				"observer.type": strings.ToLower(req.Source),
			},
		})
	}

	// Filter expiry status
	now := time.Now().UTC().Format(time.RFC3339)
	switch strings.ToLower(req.Expires) {
	case "permanent":
		filter = append(filter, map[string]interface{}{
			"bool": map[string]interface{}{
				"must_not": map[string]interface{}{
					"exists": map[string]interface{}{"field": "rule.expiry"},
				},
			},
		})
	case "active":
		// temporary && belum expired
		filter = append(filter, map[string]interface{}{
			"exists": map[string]interface{}{"field": "rule.expiry"},
		})
		filter = append(filter, map[string]interface{}{
			"range": map[string]interface{}{
				"rule.expiry": map[string]interface{}{"gt": now},
			},
		})
	case "expired":
		filter = append(filter, map[string]interface{}{
			"range": map[string]interface{}{
				"rule.expiry": map[string]interface{}{"lte": now},
			},
		})
	}

	// Filter threat score minimum
	if req.ScoreMin > 0 {
		filter = append(filter, map[string]interface{}{
			"range": map[string]interface{}{
				"threat.score": map[string]interface{}{"gte": req.ScoreMin},
			},
		})
	}

	// Filter country
	if req.Country != "" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{
				"source.geo.country_iso_code": strings.ToUpper(req.Country),
			},
		})
	}

	// ── Full query ───────────────────────────────────────────
	boolQuery := map[string]interface{}{"filter": filter}

	if req.Search != "" {
		boolQuery["must"] = []map[string]interface{}{
			{
				"query_string": map[string]interface{}{
					"query": req.Search,
					"fields": []string{
						"source.ip^3",
						"rule.name^2",
						"threat.category",
						"source.geo.country_name",
						"source.as.organization.name",
						"observer.name",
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
			// Paling baru dulu, threat score tertinggi
			{"event.created": map[string]interface{}{"order": "desc"}},
			{"threat.score": map[string]interface{}{"order": "desc", "missing": "_last"}},
		},
		"track_total_hits": true,
		"_source": []string{
			"@timestamp", "event.created", "event.action",
			"source.ip", "source.port",
			"source.geo.country_name", "source.geo.country_iso_code",
			"source.as.number", "source.as.organization.name",
			"rule.id", "rule.name", "rule.category", "rule.expiry",
			"threat.score", "threat.category", "threat.technique.id",
			"observer.type", "observer.name",
			"network.transport", "destination.port",
			"event.reason", "labels.analyst_note",
			"event.end", // last_attempt
		},
		"aggs": map[string]interface{}{
			// Count permanent vs temporary
			"permanent_count": map[string]interface{}{
				"missing": map[string]interface{}{"field": "rule.expiry"},
			},
			"expired_count": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"rule.expiry": map[string]interface{}{"lte": now},
					},
				},
			},
			// Added today
			"added_today": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"event.created": map[string]interface{}{"gte": "now/d"},
					},
				},
			},
		},
	}

	// ── Execute ──────────────────────────────────────────────
	body, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("marshal query: %w", err)
	}

	start := time.Now()
	// Query kedua index sekaligus
	req2 := opensearchapi.SearchRequest{
		Index:      []string{"ndr-s1-engine2-*", "ndr-blocklist-*"},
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

	nowTime := time.Now()
	blockedIPs := make([]model.BlockedIP, 0, len(hitArr))
	for _, h := range hitArr {
		hit := h.(map[string]interface{})
		src, _ := hit["_source"].(map[string]interface{})
		id, _ := hit["_id"].(string)
		blockedIPs = append(blockedIPs, parseBlockedIP(id, src, nowTime))
	}

	// ── Parse aggregations ──────────────────────────────────
	aggs, _ := result["aggregations"].(map[string]interface{})
	totalPermanent := aggDocCount(aggs, "permanent_count")
	totalExpired   := aggFilterDocCount(aggs, "expired_count")
	totalTemporary := total - totalPermanent
	addedToday     := aggFilterDocCount(aggs, "added_today")

	totalPages := int(math.Ceil(float64(total) / float64(req.PageSize)))
	if totalPages < 1 {
		totalPages = 1
	}

	return &model.BlockedIPResponse{
		Total:          total,
		Page:           req.Page,
		PageSize:       req.PageSize,
		TotalPages:     totalPages,
		TookMs:         took,
		TimeRange:      req.TimeRange,
		TotalPermanent: totalPermanent,
		TotalTemporary: totalTemporary,
		TotalExpired:   totalExpired,
		AddedToday:     addedToday,
		BlockedIPs:     blockedIPs,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// parseBlockedIP — map OpenSearch hit → BlockedIP
// ─────────────────────────────────────────────────────────────
func parseBlockedIP(id string, src map[string]interface{}, now time.Time) model.BlockedIP {
	ip := strField(src, "source.ip")

	// Geo
	country    := strField(src, "source.geo.country_name")
	countryISO := strField(src, "source.geo.country_iso_code")
	flag := countryFlag(countryISO)

	// ASN
	asnNum := intField(src, "source.as.number")
	asn := ""
	if asnNum > 0 {
		asn = fmt.Sprintf("AS%d", asnNum)
	}
	org := strField(src, "source.as.organization.name")
	asnOrg := asn
	if org != "" {
		if asn != "" {
			asnOrg = asn + " " + org
		} else {
			asnOrg = org
		}
	}

	// Timestamps
	blockedAtFull := strField(src, "event.created")
	if blockedAtFull == "" {
		blockedAtFull = strField(src, "@timestamp")
	}
	blockedAtShort := formatTsShort(blockedAtFull)

	// Expiry
	expiresAt    := strField(src, "rule.expiry")
	isPermanent  := expiresAt == ""
	isExpired    := false
	expiresLabel := "Permanent"

	if !isPermanent {
		expiresLabel = formatExpiry(expiresAt, blockedAtFull, now, &isExpired)
	}

	// Reason & source
	reason := strField(src, "event.reason")
	if reason == "" {
		reason = strField(src, "rule.name")
	}
	if reason == "" {
		reason = strField(src, "rule.category")
	}

	observerType := strField(src, "observer.type")
	sourceLabel  := resolveSourceLabel(observerType, strField(src, "observer.name"))

	// Threat score
	score := intField(src, "threat.score")
	if score == 0 {
		score = defaultThreatScore(reason, observerType)
	}
	scoreLabel := fmt.Sprintf("%d/100", score)
	scoreLevel := scoreLevelLabel(score)

	// Protocol / port
	transport := strings.ToUpper(strField(src, "network.transport"))
	destPort  := intField(src, "destination.port")
	proto := transport
	if destPort > 0 && transport != "" {
		proto = fmt.Sprintf("%s/%d", transport, destPort)
	}

	return model.BlockedIP{
		ID:               id,
		IPAddress:        ip,
		Country:          country,
		CountryISO:       countryISO,
		CountryFlag:      flag,
		ASN:              asn,
		OrgName:          org,
		ASNOrg:           asnOrg,
		Reason:           reason,
		Source:           observerType,
		SourceLabel:      sourceLabel,
		BlockedAt:        blockedAtShort,
		BlockedAtFull:    blockedAtFull,
		ExpiresAt:        expiresAt,
		ExpiresLabel:     expiresLabel,
		IsExpired:        isExpired,
		IsPermanent:      isPermanent,
		ThreatScore:      score,
		ThreatScoreLabel: scoreLabel,
		ThreatScoreLevel: scoreLevel,
		RuleID:           strField(src, "rule.id"),
		RuleName:         strField(src, "rule.name"),
		ThreatCategory:   strField(src, "threat.category"),
		MitreTechnique:   strField(src, "threat.technique.id"),
		LastAttempt:      strField(src, "event.end"),
		BlockedPort:      destPort,
		Protocol:         proto,
		AnalystNote:      strField(src, "labels.analyst_note"),
	}
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

func resolveSourceLabel(observerType, observerName string) string {
	lower := strings.ToLower(observerType + " " + observerName)
	switch {
	case strings.Contains(lower, "suricata") || strings.Contains(lower, "ips"):
		return "Suricata IPS"
	case strings.Contains(lower, "analyst") || strings.Contains(lower, "manual"):
		return "Analyst"
	case strings.Contains(lower, "feed") || strings.Contains(lower, "threat") || strings.Contains(lower, "intel"):
		return "Threat Feed"
	case strings.Contains(lower, "firewall") || strings.Contains(lower, "fw"):
		return "Firewall"
	}
	if observerType != "" {
		return observerType
	}
	return "Suricata IPS"
}

// formatExpiry — hitung label sisa waktu blokir
func formatExpiry(expiresAt, blockedAt string, now time.Time, isExpired *bool) string {
	expTime, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return expiresAt
	}

	if now.After(expTime) {
		*isExpired = true
		return "Expired"
	}

	// Coba hitung durasi dari blocked_at → expiry
	if blockedAt != "" {
		blockedTime, err2 := time.Parse(time.RFC3339, blockedAt)
		if err2 == nil {
			dur := expTime.Sub(blockedTime)
			h := int(math.Round(dur.Hours()))
			switch {
			case h <= 1:
				return "1h"
			case h <= 6:
				return fmt.Sprintf("%dh", h)
			case h <= 24:
				return "24h"
			case h <= 48:
				return "48h"
			case h <= 72:
				return "72h"
			case h <= 168:
				return fmt.Sprintf("%dd", h/24)
			default:
				return fmt.Sprintf("%dd", h/24)
			}
		}
	}

	// Fallback: sisa dari sekarang
	remaining := expTime.Sub(now)
	h := int(math.Round(remaining.Hours()))
	if h < 1 {
		return "< 1h"
	}
	if h < 24 {
		return fmt.Sprintf("%dh remaining", h)
	}
	return fmt.Sprintf("%dd remaining", h/24)
}

func defaultThreatScore(reason, source string) int {
	// Heuristic jika field threat.score tidak ada
	lowerReason := strings.ToLower(reason)
	switch {
	case strings.Contains(lowerReason, "c2") || strings.Contains(lowerReason, "trojan") ||
		strings.Contains(lowerReason, "ransomware") || strings.Contains(lowerReason, "apt"):
		return 95
	case strings.Contains(lowerReason, "brute") || strings.Contains(lowerReason, "exploit") ||
		strings.Contains(lowerReason, "log4j") || strings.Contains(lowerReason, "rce"):
		return 90
	case strings.Contains(lowerReason, "ddos") || strings.Contains(lowerReason, "sql") ||
		strings.Contains(lowerReason, "injection") || strings.Contains(lowerReason, "malware"):
		return 85
	case strings.Contains(lowerReason, "scan") || strings.Contains(lowerReason, "recon") ||
		strings.Contains(lowerReason, "probe"):
		return 70
	case strings.Contains(lowerReason, "tor"):
		return 75
	}
	if strings.ToLower(source) == "analyst" {
		return 65
	}
	return 80
}

func scoreLevelLabel(score int) string {
	switch {
	case score >= 90:
		return "critical"
	case score >= 70:
		return "high"
	case score >= 50:
		return "medium"
	}
	return "low"
}

func countryFlag(iso string) string {
	if len(iso) != 2 {
		return "🌐"
	}
	r1 := rune(iso[0]-'A') + 0x1F1E6
	r2 := rune(iso[1]-'A') + 0x1F1E6
	return string([]rune{r1, r2})
}

func formatTsShort(ts string) string {
	if ts == "" {
		return "—"
	}
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		t, err = time.Parse(time.RFC3339, ts)
		if err != nil {
			return ts
		}
	}
	return fmt.Sprintf("%02d:%02d:%02d", t.Hour(), t.Minute(), t.Second())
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

func aggDocCount(aggs map[string]interface{}, key string) int64 {
	if aggs == nil {
		return 0
	}
	if obj, ok := aggs[key].(map[string]interface{}); ok {
		if v, ok := obj["doc_count"].(float64); ok {
			return int64(v)
		}
	}
	return 0
}

func aggFilterDocCount(aggs map[string]interface{}, key string) int64 {
	return aggDocCount(aggs, key)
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

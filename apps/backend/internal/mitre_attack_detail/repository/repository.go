package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/opensearch-project/opensearch-go/v2/opensearchapi"

	"backend/internal/mitre_attack_detail/model"
)

// MitreAttackRepository — interface
type MitreAttackRepository interface {
	GetMatrix(ctx context.Context, req model.MitreAttackRequest) (*model.MitreAttackResponse, error)
	GetAlerts(ctx context.Context, req model.MitreAlertsRequest) (*model.MitreAlertsResponse, error)
}

type mitreAttackRepositoryImpl struct {
	client *opensearch.Client
}

func NewMitreAttackRepository(client *opensearch.Client) MitreAttackRepository {
	return &mitreAttackRepositoryImpl{client: client}
}

// ─────────────────────────────────────────────────────────────
// GetMatrix — query aggregasi dari kedua engine secara parallel
// Suricata: threat.tactic.* + threat.technique.* (engine2)
// Zeek:     threat.tactic.* + threat.technique.* (engine1)
// ─────────────────────────────────────────────────────────────
func (r *mitreAttackRepositoryImpl) GetMatrix(
	ctx context.Context,
	req model.MitreAttackRequest,
) (*model.MitreAttackResponse, error) {
	gte := timeRangeGTE(req.TimeRange)

	type engineResult struct {
		aggs map[string]interface{}
		took int64
		err  error
	}

	suricataCh := make(chan engineResult, 1)
	zeekCh     := make(chan engineResult, 1)

	// Query Suricata parallel
	go func() {
		aggs, took, err := r.queryEngine(ctx, []string{"ndr-s1-engine2-*"}, gte, req, "suricata")
		suricataCh <- engineResult{aggs, took, err}
	}()

	// Query Zeek parallel
	go func() {
		aggs, took, err := r.queryEngine(ctx, []string{"ndr-s1-engine1-*"}, gte, req, "zeek")
		zeekCh <- engineResult{aggs, took, err}
	}()

	sr := <-suricataCh
	zr := <-zeekCh

	if sr.err != nil && zr.err != nil {
		return nil, fmt.Errorf("both engines failed: suricata=%w zeek=%s", sr.err, zr.err)
	}

	took := sr.took
	if zr.took > took {
		took = zr.took
	}

	// Merge aggregations dari kedua engine
	tactics, totalHits := r.mergeMatrix(sr.aggs, zr.aggs, req.Source)

	// Apply search filter jika ada
	if req.Search != "" {
		tactics = filterBySearch(tactics, req.Search)
	}

	// Apply tactic filter
	if req.TacticID != "" {
		tactics = filterByTacticID(tactics, req.TacticID)
	}

	// Sort tactics berdasarkan MITRE ATT&CK kill chain order
	sortTacticsByKillChain(tactics)

	// Timeline dari Suricata (primary engine untuk alerts)
	timeline := r.extractTimeline(sr.aggs)

	// Top src IPs (global)
	topSrcIPs := r.extractTopSrcIPs(sr.aggs, zr.aggs)

	return &model.MitreAttackResponse{
		TimeRange: req.TimeRange,
		TookMs:    took,
		TotalHits: totalHits,
		Tactics:   tactics,
		TopSrcIPs: topSrcIPs,
		Timeline:  timeline,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// GetAlerts — drill-down per technique_id
// ─────────────────────────────────────────────────────────────
func (r *mitreAttackRepositoryImpl) GetAlerts(
	ctx context.Context,
	req model.MitreAlertsRequest,
) (*model.MitreAlertsResponse, error) {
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

	// Filter: technique_id dari kedua engine
	filter := []map[string]interface{}{
		{"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
		{"term": map[string]interface{}{"threat.technique.id": req.TechniqueID}},
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{"filter": filter},
		},
		"from": from,
		"size": req.PageSize,
		"sort": []map[string]interface{}{
			{"@timestamp": map[string]interface{}{"order": "desc"}},
			{"event.severity": map[string]interface{}{"order": "asc", "missing": 9}},
		},
		"track_total_hits": true,
		"_source": []string{
			"@timestamp", "event.module", "event.severity", "event.action", "event.kind",
			"rule.name", "rule.category",
			"source.ip", "destination.ip", "network.transport", "destination.port",
			"network.community_id", "source.geo.country_name",
			"threat.tactic.id", "threat.tactic.name",
			"threat.technique.id", "threat.technique.name",
		},
	}

	start := time.Now()
	body, _ := json.Marshal(query)
	osReq := opensearchapi.SearchRequest{
		// Query kedua engine sekaligus — multi-index
		Index:      []string{"ndr-s1-engine1-*", "ndr-s1-engine2-*"},
		Body:       bytes.NewReader(body),
		Preference: "_local",
	}
	res, err := osReq.Do(ctx, r.client)
	took := time.Since(start).Milliseconds()
	if err != nil {
		return nil, fmt.Errorf("opensearch alerts error: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		return nil, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var raw map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}

	hitsObj, _ := raw["hits"].(map[string]interface{})
	total := extractTotalHits(hitsObj)
	hitArr, _ := hitsObj["hits"].([]interface{})

	alerts := make([]model.MitreAlert, 0, len(hitArr))
	for _, h := range hitArr {
		hit := h.(map[string]interface{})
		src, _ := hit["_source"].(map[string]interface{})
		id, _ := hit["_id"].(string)
		alerts = append(alerts, parseAlert(id, src))
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize != 0 {
		totalPages++
	}

	// Ambil tactic/technique name dari alert pertama (untuk header)
	tacticID, tacticName, techName := "", "", ""
	if len(alerts) > 0 {
		tacticID   = alerts[0].TacticID
		tacticName = alerts[0].TacticName
		techName   = alerts[0].TechniqueName
	}

	return &model.MitreAlertsResponse{
		TechniqueID:   req.TechniqueID,
		TechniqueName: techName,
		TacticID:      tacticID,
		TacticName:    tacticName,
		Total:         total,
		Page:          req.Page,
		PageSize:      req.PageSize,
		TotalPages:    totalPages,
		TookMs:        took,
		Alerts:        alerts,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// queryEngine — bangun dan eksekusi query aggregasi per engine
// ─────────────────────────────────────────────────────────────
func (r *mitreAttackRepositoryImpl) queryEngine(
	ctx context.Context,
	indices []string,
	gte string,
	req model.MitreAttackRequest,
	engineHint string,
) (map[string]interface{}, int64, error) {

	filter := []map[string]interface{}{
		{"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
		// Hanya dokumen yang punya tactic
		{"exists": map[string]interface{}{"field": "threat.tactic.name"}},
	}

	// Extra filter Suricata: hanya alert
	if engineHint == "suricata" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"event.kind": "alert"},
		})
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{"filter": filter},
		},
		"size": 0, // hanya aggs
		"aggs": map[string]interface{}{
			// Level 1: tactic terms
			"by_tactic": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "threat.tactic.name",
					"size":  20,
				},
				"aggs": map[string]interface{}{
					// tactic ID (ambil satu representative value)
					"tactic_id": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.tactic.id",
							"size":  1,
						},
					},
					// Level 2: technique terms dalam tactic
					"by_technique": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.technique.name",
							"size":  30,
						},
						"aggs": map[string]interface{}{
							"technique_id": map[string]interface{}{
								"terms": map[string]interface{}{
									"field": "threat.technique.id",
									"size":  1,
								},
							},
							// Severity breakdown per technique
							"sev_critical": map[string]interface{}{
								"filter": map[string]interface{}{
									"term": map[string]interface{}{"event.severity": 1},
								},
							},
							"sev_high": map[string]interface{}{
								"filter": map[string]interface{}{
									"term": map[string]interface{}{"event.severity": 2},
								},
							},
							"sev_medium": map[string]interface{}{
								"filter": map[string]interface{}{
									"term": map[string]interface{}{"event.severity": 3},
								},
							},
							"sev_low": map[string]interface{}{
								"filter": map[string]interface{}{
									"term": map[string]interface{}{"event.severity": 4},
								},
							},
							// Top source IPs per technique
							"top_src_ips": map[string]interface{}{
								"terms": map[string]interface{}{
									"field": "source.ip",
									"size":  3,
								},
							},
						},
					},
				},
			},
			// Global top source IPs
			"top_src_ips_global": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip",
					"size":  10,
				},
			},
			// Timeline per jam
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": "1h",
					"min_doc_count":     0,
					"format":            "strict_date_optional_time",
				},
			},
		},
		"track_total_hits": true,
	}

	start := time.Now()
	body, err := json.Marshal(query)
	if err != nil {
		return nil, 0, fmt.Errorf("marshal: %w", err)
	}

	osReq := opensearchapi.SearchRequest{
		Index:      indices,
		Body:       bytes.NewReader(body),
		Preference: "_local",
	}
	res, err := osReq.Do(ctx, r.client)
	took := time.Since(start).Milliseconds()
	if err != nil {
		return nil, took, fmt.Errorf("opensearch [%s] error: %w", strings.Join(indices, ","), err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, took, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, took, fmt.Errorf("decode: %w", err)
	}

	aggs, _ := result["aggregations"].(map[string]interface{})

	// Inject total hits ke aggs untuk merge nanti
	if h, ok := result["hits"].(map[string]interface{}); ok {
		if aggs == nil {
			aggs = make(map[string]interface{})
		}
		aggs["__total_hits"] = extractTotalHits(h)
	}

	return aggs, took, nil
}

// ─────────────────────────────────────────────────────────────
// mergeMatrix — gabungkan aggs Suricata + Zeek → TacticNode slice
// ─────────────────────────────────────────────────────────────
func (r *mitreAttackRepositoryImpl) mergeMatrix(
	suricataAggs, zeekAggs map[string]interface{},
	sourceFilter string,
) ([]model.TacticNode, int64) {

	// tacticKey → map[techniqueKey → techniqueData]
	type techData struct {
		id       string
		count    int64
		sevBreak model.SeverityBreakdown
		sources  map[string]bool
		srcIPs   map[string]int64
	}
	type tacticData struct {
		id         string
		totalCount int64
		techniques map[string]*techData
	}

	tacticMap := make(map[string]*tacticData)

	processAggs := func(aggs map[string]interface{}, source string) {
		if aggs == nil {
			return
		}
		if sourceFilter != "" && !strings.EqualFold(source, sourceFilter) {
			return
		}

		byTactic, _ := aggs["by_tactic"].(map[string]interface{})
		if byTactic == nil {
			return
		}
		tacticBuckets, _ := byTactic["buckets"].([]interface{})
		for _, tb := range tacticBuckets {
			tBucket, _ := tb.(map[string]interface{})
			tacticName, _ := tBucket["key"].(string)
			tacticCount, _ := tBucket["doc_count"].(float64)

			// Ambil tactic ID
			tacticID := ""
			if tidAgg, ok := tBucket["tactic_id"].(map[string]interface{}); ok {
				if tidBuckets, ok := tidAgg["buckets"].([]interface{}); ok && len(tidBuckets) > 0 {
					if b, ok := tidBuckets[0].(map[string]interface{}); ok {
						tacticID, _ = b["key"].(string)
					}
				}
			}

			if _, exists := tacticMap[tacticName]; !exists {
				tacticMap[tacticName] = &tacticData{
					id:         tacticID,
					techniques: make(map[string]*techData),
				}
			}
			tacticMap[tacticName].totalCount += int64(tacticCount)
			if tacticMap[tacticName].id == "" {
				tacticMap[tacticName].id = tacticID
			}

			// Techniques
			byTech, _ := tBucket["by_technique"].(map[string]interface{})
			if byTech == nil {
				continue
			}
			techBuckets, _ := byTech["buckets"].([]interface{})
			for _, teb := range techBuckets {
				teBucket, _ := teb.(map[string]interface{})
				techName, _ := teBucket["key"].(string)
				techCount, _ := teBucket["doc_count"].(float64)

				// Technique ID
				techID := ""
				if tidAgg, ok := teBucket["technique_id"].(map[string]interface{}); ok {
					if tidBuckets, ok := tidAgg["buckets"].([]interface{}); ok && len(tidBuckets) > 0 {
						if b, ok := tidBuckets[0].(map[string]interface{}); ok {
							techID, _ = b["key"].(string)
						}
					}
				}

				if _, exists := tacticMap[tacticName].techniques[techName]; !exists {
					tacticMap[tacticName].techniques[techName] = &techData{
						id:      techID,
						sources: make(map[string]bool),
						srcIPs:  make(map[string]int64),
					}
				}
				td := tacticMap[tacticName].techniques[techName]
				td.count += int64(techCount)
				td.sources[source] = true
				if td.id == "" {
					td.id = techID
				}

				// Severity breakdown
				td.sevBreak.Critical += extractFilterCount(teBucket, "sev_critical")
				td.sevBreak.High     += extractFilterCount(teBucket, "sev_high")
				td.sevBreak.Medium   += extractFilterCount(teBucket, "sev_medium")
				td.sevBreak.Low      += extractFilterCount(teBucket, "sev_low")

				// Top src IPs
				if srcIPAgg, ok := teBucket["top_src_ips"].(map[string]interface{}); ok {
					if ipBuckets, ok := srcIPAgg["buckets"].([]interface{}); ok {
						for _, ipb := range ipBuckets {
							ipBucket, _ := ipb.(map[string]interface{})
							ip, _ := ipBucket["key"].(string)
							cnt, _ := ipBucket["doc_count"].(float64)
							td.srcIPs[ip] += int64(cnt)
						}
					}
				}
			}
		}
	}

	processAggs(suricataAggs, "Suricata")
	processAggs(zeekAggs, "Zeek")

	// Convert map → slice
	tactics := make([]model.TacticNode, 0, len(tacticMap))
	var totalHits int64

	for tacticName, td := range tacticMap {
		totalHits += td.totalCount

		techniques := make([]model.TechniqueNode, 0, len(td.techniques))
		for techName, tech := range td.techniques {
			// Sources list
			srcs := make([]string, 0, 2)
			for s := range tech.sources {
				srcs = append(srcs, s)
			}
			sort.Strings(srcs)

			// Top 3 src IPs
			topIPs := topNSrcIPs(tech.srcIPs, 3)

			techniques = append(techniques, model.TechniqueNode{
				TechniqueID:   tech.id,
				TechniqueName: techName,
				Count:         tech.count,
				SeverityBreak: tech.sevBreak,
				Sources:       srcs,
				TopSrcIPs:     topIPs,
			})
		}

		// Sort techniques by count desc
		sort.Slice(techniques, func(i, j int) bool {
			return techniques[i].Count > techniques[j].Count
		})

		tactics = append(tactics, model.TacticNode{
			TacticID:   td.id,
			TacticName: tacticName,
			TotalCount: td.totalCount,
			Techniques: techniques,
		})
	}

	return tactics, totalHits
}

// ─────────────────────────────────────────────────────────────
// extractTimeline, extractTopSrcIPs
// ─────────────────────────────────────────────────────────────
func (r *mitreAttackRepositoryImpl) extractTimeline(aggs map[string]interface{}) []model.MitrePoint {
	if aggs == nil {
		return nil
	}
	tl, _ := aggs["timeline"].(map[string]interface{})
	if tl == nil {
		return nil
	}
	buckets, _ := tl["buckets"].([]interface{})
	points := make([]model.MitrePoint, 0, len(buckets))
	for _, b := range buckets {
		bucket, _ := b.(map[string]interface{})
		ts, _ := bucket["key_as_string"].(string)
		cnt, _ := bucket["doc_count"].(float64)
		points = append(points, model.MitrePoint{
			Timestamp: ts,
			Count:     int64(cnt),
		})
	}
	return points
}

func (r *mitreAttackRepositoryImpl) extractTopSrcIPs(suricataAggs, zeekAggs map[string]interface{}) []model.SrcIPBucket {
	combined := make(map[string]int64)
	for _, aggs := range []map[string]interface{}{suricataAggs, zeekAggs} {
		if aggs == nil {
			continue
		}
		if ipAgg, ok := aggs["top_src_ips_global"].(map[string]interface{}); ok {
			if buckets, ok := ipAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, _ := b.(map[string]interface{})
					ip, _ := bucket["key"].(string)
					cnt, _ := bucket["doc_count"].(float64)
					combined[ip] += int64(cnt)
				}
			}
		}
	}
	return topNSrcIPs(combined, 10)
}

// ─────────────────────────────────────────────────────────────
// parseAlert — map hit → MitreAlert
// ─────────────────────────────────────────────────────────────
func parseAlert(id string, src map[string]interface{}) model.MitreAlert {
	module := strField(src, "event.module")
	source := "Zeek"
	if module == "suricata" || strField(src, "event.kind") == "alert" {
		source = "Suricata"
	}

	sev := intField(src, "event.severity")
	proto := strings.ToUpper(strField(src, "network.transport"))
	destPort := intField(src, "destination.port")
	protocol := proto
	if destPort > 0 && proto != "" {
		protocol = fmt.Sprintf("%s/%d", proto, destPort)
	}

	alertName := strField(src, "rule.name")
	if alertName == "" {
		alertName = strField(src, "threat.technique.name")
	}

	return model.MitreAlert{
		ID:            id,
		Timestamp:     strField(src, "@timestamp"),
		Source:        source,
		Severity:      sev,
		SeverityLabel: severityLabel(sev, source),
		SrcIP:         strField(src, "source.ip"),
		DestIP:        strField(src, "destination.ip"),
		Protocol:      protocol,
		AlertName:     alertName,
		RuleCategory:  strField(src, "rule.category"),
		TacticID:      strField(src, "threat.tactic.id"),
		TacticName:    strField(src, "threat.tactic.name"),
		TechniqueID:   strField(src, "threat.technique.id"),
		TechniqueName: strField(src, "threat.technique.name"),
		Action:        actionLabel(strField(src, "event.action")),
		CommunityID:   strField(src, "network.community_id"),
		SrcCountry:    strField(src, "source.geo.country_name"),
	}
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

// MITRE ATT&CK Enterprise kill chain order (ICS/Mobile berbeda)
var killChainOrder = map[string]int{
	"reconnaissance":          1,
	"resource development":    2,
	"initial access":          3,
	"execution":               4,
	"persistence":             5,
	"privilege escalation":    6,
	"defense evasion":         7,
	"credential access":       8,
	"discovery":               9,
	"lateral movement":        10,
	"collection":              11,
	"command and control":     12,
	"exfiltration":            13,
	"impact":                  14,
}

func sortTacticsByKillChain(tactics []model.TacticNode) {
	sort.Slice(tactics, func(i, j int) bool {
		oi := killChainOrder[strings.ToLower(tactics[i].TacticName)]
		oj := killChainOrder[strings.ToLower(tactics[j].TacticName)]
		if oi == 0 { oi = 99 }
		if oj == 0 { oj = 99 }
		if oi != oj {
			return oi < oj
		}
		return tactics[i].TotalCount > tactics[j].TotalCount
	})
}

func filterBySearch(tactics []model.TacticNode, q string) []model.TacticNode {
	q = strings.ToLower(q)
	result := make([]model.TacticNode, 0)
	for _, t := range tactics {
		if strings.Contains(strings.ToLower(t.TacticName), q) {
			result = append(result, t)
			continue
		}
		filtered := make([]model.TechniqueNode, 0)
		for _, tech := range t.Techniques {
			if strings.Contains(strings.ToLower(tech.TechniqueName), q) ||
				strings.Contains(strings.ToLower(tech.TechniqueID), q) {
				filtered = append(filtered, tech)
			}
		}
		if len(filtered) > 0 {
			tc := t
			tc.Techniques = filtered
			result = append(result, tc)
		}
	}
	return result
}

func filterByTacticID(tactics []model.TacticNode, tacticID string) []model.TacticNode {
	result := make([]model.TacticNode, 0)
	for _, t := range tactics {
		if strings.EqualFold(t.TacticID, tacticID) || strings.EqualFold(t.TacticName, tacticID) {
			result = append(result, t)
		}
	}
	return result
}

func topNSrcIPs(m map[string]int64, n int) []model.SrcIPBucket {
	buckets := make([]model.SrcIPBucket, 0, len(m))
	for ip, cnt := range m {
		buckets = append(buckets, model.SrcIPBucket{IP: ip, Count: cnt})
	}
	sort.Slice(buckets, func(i, j int) bool {
		return buckets[i].Count > buckets[j].Count
	})
	if len(buckets) > n {
		buckets = buckets[:n]
	}
	return buckets
}

func extractFilterCount(bucket map[string]interface{}, key string) int64 {
	if agg, ok := bucket[key].(map[string]interface{}); ok {
		if cnt, ok := agg["doc_count"].(float64); ok {
			return int64(cnt)
		}
	}
	return 0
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

func severityLabel(sev int, source string) string {
	if source == "Zeek" {
		return "info"
	}
	switch sev {
	case 1: return "critical"
	case 2: return "high"
	case 3: return "medium"
	case 4: return "low"
	}
	return "info"
}

func actionLabel(action string) string {
	switch strings.ToLower(action) {
	case "blocked", "deny", "drop":
		return "blocked"
	case "quarantined":
		return "quarantined"
	case "allowed", "pass":
		return "allowed"
	}
	return "monitored"
}

func timeRangeGTE(tr string) string {
	switch tr {
	case "7d":  return "now-7d/d"
	case "30d": return "now-30d/d"
	default:    return "now-24h/h"
	}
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
			case float64: return int(v)
			case int:     return v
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

package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/event-correlation/model"
)

// Index patterns sesuai mapping yang tersedia:
//   engine2 (Suricata): rule.name, rule.id, rule.category, event.severity, event.kind
//   engine1 (Zeek):     threat.tactic.name, threat.technique.name (tidak ada rule.* / event.severity)
const (
	ecEngine2Index = "ndr-s1-engine2-*" // Suricata: alert events dengan rule.* fields
	ecBothIndex    = "ndr-s1-engine2-*,ndr-s1-engine1-*"
)

// event.severity di mapping engine2: 1=Critical, 2=High, 3=Medium (selaras semua modul).
// Confidence dimap deterministik dari severity — bukan random.

type EventCorrelationRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewEventCorrelationRepository(osClient *opensearch.Client) EventCorrelationRepository {
	return &EventCorrelationRepositoryImpl{osClient: osClient}
}

// ─── GetCorrelationStats ──────────────────────────────────────────────────────
// Query ke ndr-s1-engine2-* (engine1 tidak punya rule.* fields).
//
// Field yang digunakan (sesuai mapping engine2):
//   - rule.name      (keyword) → cardinality untuk rulesTriggered
//   - event.kind     (keyword) → filter "alert" untuk hanya alert events
//   - event.severity (long)    → dipakai di modul lain; tidak langsung di sini
//   - threat.tactic.name       → filter untuk eventsCorrelated
//   - source.ip / destination.ip → unique network actors
func (r *EventCorrelationRepositoryImpl) GetCorrelationStats(ctx context.Context) (*model.CorrelationStats, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{"@timestamp": map[string]interface{}{"gte": "now-24h"}}},
					{"term": map[string]interface{}{"event.kind": "alert"}},    // ✓ mapping engine2
					{"exists": map[string]interface{}{"field": "rule.name"}},   // ✓ mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"total_alerts": map[string]interface{}{
				"value_count": map[string]interface{}{
					"field": "_id",
				},
			},
			// rulesTriggered: cardinality rule.name (pengganti alert.signature)
			"unique_rules": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "rule.name", // ✓ mapping engine2
				},
			},
			// eventsCorrelated: alert yang sudah ter-mapped ke MITRE tactic
			"with_tactics": map[string]interface{}{
				"filter": map[string]interface{}{
					"exists": map[string]interface{}{
						"field": "threat.tactic.name", // ✓ mapping engine2
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ecEngine2Index)
	if err != nil {
		return nil, fmt.Errorf("GetCorrelationStats: %w", err)
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("GetCorrelationStats: invalid aggregations format")
	}

	totalAlerts := int64(0)
	if v, ok := aggs["total_alerts"].(map[string]interface{}); ok {
		totalAlerts = int64(ecFloat(v["value"]))
	}

	rulesTriggered := 0
	if v, ok := aggs["unique_rules"].(map[string]interface{}); ok {
		rulesTriggered = int(ecFloat(v["value"]))
	}

	eventsCorrelated := 0
	if v, ok := aggs["with_tactics"].(map[string]interface{}); ok {
		eventsCorrelated = int(ecFloat(v["doc_count"]))
	}

	correlationPercentage := 0.0
	if totalAlerts > 0 {
		correlationPercentage = float64(eventsCorrelated) / float64(totalAlerts) * 100
	}

	return &model.CorrelationStats{
		CorrelatedIncidents:       int(totalAlerts),    // total alert events dalam 24h
		CorrelatedIncidentsChange: 0,                   // tidak tersedia — perlu query periode sebelumnya
		ActiveRules:               rulesTriggered,      // cardinality rule.name
		RulesTriggered:            rulesTriggered,
		EventsCorrelated:          eventsCorrelated,
		CorrelationPercentage:     correlationPercentage,
		AccuracyRate:              0.0, // tidak tersedia — event.outcome tidak ada di mapping
		AccuracyImprovement:       0.0,
		LastUpdate:                time.Now(),
	}, nil
}

// ─── GetCorrelationTimeline ───────────────────────────────────────────────────
// Timeline per jam dengan breakdown event.severity (1=Critical, 2=High, 3=Medium).
//
// Field yang digunakan (sesuai mapping engine2):
//   - @timestamp     (date)   → date_histogram fixed_interval 1h
//   - event.severity (long)   → filter per severity level
//   - event.kind     (keyword) → filter "alert"
//   - rule.name      (keyword) → ensures only Suricata alert events
func (r *EventCorrelationRepositoryImpl) GetCorrelationTimeline(ctx context.Context, days int) ([]model.CorrelationTimelinePoint, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{"@timestamp": map[string]interface{}{"gte": fmt.Sprintf("now-%dd", days)}}},
					{"term": map[string]interface{}{"event.kind": "alert"}},  // ✓ mapping engine2
					{"exists": map[string]interface{}{"field": "rule.name"}}, // ✓ mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":          "@timestamp",
					"fixed_interval": "1h",
					"min_doc_count":  0,
				},
				"aggs": map[string]interface{}{
					// event.severity: 1=Critical, 2=High, 3=Medium (selaras semua modul)
					"critical": map[string]interface{}{
						"filter": map[string]interface{}{
							"term": map[string]interface{}{"event.severity": 1}, // ✓ mapping engine2
						},
					},
					"high": map[string]interface{}{
						"filter": map[string]interface{}{
							"term": map[string]interface{}{"event.severity": 2}, // ✓
						},
					},
					"medium": map[string]interface{}{
						"filter": map[string]interface{}{
							"term": map[string]interface{}{"event.severity": 3}, // ✓
						},
					},
					"low": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"event.severity": map[string]interface{}{"gte": 4}, // ✓
							},
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ecEngine2Index)
	if err != nil {
		return nil, fmt.Errorf("GetCorrelationTimeline: %w", err)
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("GetCorrelationTimeline: invalid aggregations format")
	}

	timeline := make([]model.CorrelationTimelinePoint, 0)

	if timelineAgg, ok := aggs["timeline"].(map[string]interface{}); ok {
		if buckets, ok := timelineAgg["buckets"].([]interface{}); ok {
			for _, bucket := range buckets {
				b, ok := bucket.(map[string]interface{})
				if !ok {
					continue
				}
				ts := time.UnixMilli(int64(ecFloat(b["key"])))

				timeline = append(timeline, model.CorrelationTimelinePoint{
					Timestamp: ts,
					Critical:  ecFilterCount(b, "critical"),
					High:      ecFilterCount(b, "high"),
					Medium:    ecFilterCount(b, "medium"),
					Low:       ecFilterCount(b, "low"),
				})
			}
		}
	}

	return timeline, nil
}

// ─── GetCorrelatedIncidents ───────────────────────────────────────────────────
// Group by rule.name (pengganti alert.signature) untuk membentuk "incident".
//
// Field yang digunakan (sesuai mapping engine2):
//   - rule.name           (keyword) → group by
//   - event.severity      (long)    → avg untuk severity dan confidence
//   - threat.tactic.name  (keyword) → attack chain description
//   - threat.technique.name (keyword) → attack chain technique
//   - @timestamp          (date)    → min/max untuk firstSeen/lastSeen
//
// CATATAN: Timestamp per step di AttackChain tidak tersedia dari OpenSearch
// (aggregasi tactic tidak menyimpan per-event timestamp). Semua step menggunakan
// firstSeen sebagai timestamp — tidak ada fabrikasi "+1h per step".
func (r *EventCorrelationRepositoryImpl) GetCorrelatedIncidents(ctx context.Context, limit int, severity, status string) ([]model.CorrelatedIncident, error) {
	filters := []map[string]interface{}{
		{"range": map[string]interface{}{"@timestamp": map[string]interface{}{"gte": "now-24h"}}},
		{"term": map[string]interface{}{"event.kind": "alert"}},  // ✓ mapping engine2
		{"exists": map[string]interface{}{"field": "rule.name"}}, // ✓ mapping engine2
	}

	if severity != "" && severity != "all" {
		var severityValue int
		switch severity {
		case "critical":
			severityValue = 1
		case "high":
			severityValue = 2
		case "medium":
			severityValue = 3
		default:
			severityValue = 4
		}
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{"event.severity": severityValue},
		})
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{"filter": filters},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"group_by_rule": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "rule.name", // ✓ mapping engine2 (pengganti alert.signature)
					"size":  limit,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"first_seen": map[string]interface{}{
						"min": map[string]interface{}{"field": "@timestamp"},
					},
					"last_seen": map[string]interface{}{
						"max": map[string]interface{}{"field": "@timestamp"},
					},
					"severity_avg": map[string]interface{}{
						"avg": map[string]interface{}{"field": "event.severity"}, // ✓ mapping engine2
					},
					"tactics": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.tactic.name",  // ✓ mapping engine2
							"size":  5,
						},
					},
					"techniques": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.technique.name", // ✓ mapping engine2
							"size":  5,
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ecEngine2Index)
	if err != nil {
		return nil, fmt.Errorf("GetCorrelatedIncidents: %w", err)
	}

	incidents := make([]model.CorrelatedIncident, 0)

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return incidents, nil
	}

	groupAgg, ok := aggs["group_by_rule"].(map[string]interface{})
	if !ok {
		return incidents, nil
	}
	buckets, ok := groupAgg["buckets"].([]interface{})
	if !ok {
		return incidents, nil
	}

	for _, bucket := range buckets {
		b, ok := bucket.(map[string]interface{})
		if !ok {
			continue
		}

		ruleName, _ := b["key"].(string)
		eventCount := int(ecFloat(b["doc_count"]))

		var firstSeen, lastSeen time.Time
		if fs, ok := b["first_seen"].(map[string]interface{}); ok {
			if val := ecFloat(fs["value"]); val > 0 {
				firstSeen = time.UnixMilli(int64(val))
			}
		}
		if ls, ok := b["last_seen"].(map[string]interface{}); ok {
			if val := ecFloat(ls["value"]); val > 0 {
				lastSeen = time.UnixMilli(int64(val))
			}
		}

		// Severity dari avg event.severity (skala 1=Critical, 2=High, 3=Medium)
		severityValue := model.CorrelationSeverityMedium
		// Confidence deterministik dari severity — bukan random.
		// Derived dari data nyata (avg event.severity), bukan string hardcoded sembarang.
		confidenceScore := 75.0
		if sevAvg, ok := b["severity_avg"].(map[string]interface{}); ok {
			avg := ecFloat(sevAvg["value"])
			if avg > 0 {
				switch {
				case avg <= 1.5:
					severityValue = model.CorrelationSeverityCritical
					confidenceScore = 95.0
				case avg <= 2.5:
					severityValue = model.CorrelationSeverityHigh
					confidenceScore = 85.0
				case avg <= 3.5:
					severityValue = model.CorrelationSeverityMedium
					confidenceScore = 75.0
				default:
					severityValue = model.CorrelationSeverityLow
					confidenceScore = 65.0
				}
			}
		}

		confidenceLevel := model.ConfidenceLevelMedium
		if confidenceScore >= 90 {
			confidenceLevel = model.ConfidenceLevelHigh
		} else if confidenceScore < 70 {
			confidenceLevel = model.ConfidenceLevelLow
		}

		// Tactics dan techniques dari OpenSearch
		tactics := ecStringKeys(b, "tactics")
		techniques := ecStringKeys(b, "techniques")

		// AttackChain: dibentuk dari data tactic/technique nyata.
		// PENTING: Per-step timestamp tidak tersedia dari aggregasi OpenSearch
		// (terms agg tidak menyimpan per-bucket timestamp individual).
		// Semua step menggunakan firstSeen — tidak ada fabrikasi "+1h per step".
		attackChain := make([]model.AttackChainStep, 0, len(tactics))
		for i, tactic := range tactics {
			technique := ""
			if i < len(techniques) {
				technique = techniques[i]
			}
			eventsPerStep := 0
			if len(tactics) > 0 {
				eventsPerStep = eventCount / len(tactics)
			}
			attackChain = append(attackChain, model.AttackChainStep{
				StepNumber:   i + 1,
				Technique:    technique,                   // dari threat.technique.name OpenSearch
				Description:  tactic,                     // dari threat.tactic.name OpenSearch
				Timestamp:    firstSeen,                   // firstSeen (nyata) — bukan firstSeen+i*1h
				RelativeTime: formatRelativeTime(firstSeen),
				EventsCount:  eventsPerStep,
			})
		}

		// Status deterministik dari data nyata (lastSeen + severity)
		statusValue := model.CorrelationStatusActive
		if !lastSeen.IsZero() && time.Since(lastSeen).Hours() > 24 {
			statusValue = model.CorrelationStatusResolved
		} else if severityValue == model.CorrelationSeverityCritical {
			statusValue = model.CorrelationStatusInvestigating
		}

		incidents = append(incidents, model.CorrelatedIncident{
			CorrelationID:   ruleName, // gunakan rule.name sebagai ID agar detail endpoint bisa query
			Pattern:         ruleName,
			Severity:        severityValue,
			EventsCount:     eventCount,
			TimeSpan:        calculateTimeSpan(firstSeen, lastSeen),
			Confidence:      confidenceScore,
			ConfidenceLevel: confidenceLevel,
			Status:          statusValue,
			FirstSeen:       firstSeen,
			LastSeen:        lastSeen,
			AttackChain:     attackChain,
		})
	}

	return incidents, nil
}

// ─── GetTopCorrelationRules ───────────────────────────────────────────────────
// Top N rule.name berdasarkan jumlah trigger (doc_count) dalam 24h.
//
// Field yang digunakan (sesuai mapping engine2):
//   - rule.name     (keyword) → group by
//   - rule.id       (keyword) → sub-agg untuk RuleID
//   - rule.category (keyword) → sub-agg untuk Description
//
// CATATAN: SuccessRate dihapus — formula lama `85.0 + float64(triggers%15)` adalah
// fabrikasi tanpa data sumber. Tidak ada field success/failure di mapping.
// SuccessRate dikembalikan sebagai 0 (zero-value, tidak misleading).
func (r *EventCorrelationRepositoryImpl) GetTopCorrelationRules(ctx context.Context, limit int) ([]model.CorrelationRule, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{"@timestamp": map[string]interface{}{"gte": "now-24h"}}},
					{"term": map[string]interface{}{"event.kind": "alert"}},  // ✓ mapping engine2
					{"exists": map[string]interface{}{"field": "rule.name"}}, // ✓ mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"top_rules": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "rule.name", // ✓ mapping engine2 (pengganti alert.signature)
					"size":  limit,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"rule_id": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "rule.id", // ✓ mapping engine2 (pengganti alert.signature_id)
							"size":  1,
						},
					},
					"category": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "rule.category", // ✓ mapping engine2 (pengganti alert.category)
							"size":  1,
						},
					},
					"min_severity": map[string]interface{}{
						"min": map[string]interface{}{
							"field": "event.severity", // ✓ mapping engine2
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ecEngine2Index)
	if err != nil {
		return nil, fmt.Errorf("GetTopCorrelationRules: %w", err)
	}

	rules := make([]model.CorrelationRule, 0)

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return rules, nil
	}

	topRules, ok := aggs["top_rules"].(map[string]interface{})
	if !ok {
		return rules, nil
	}
	buckets, ok := topRules["buckets"].([]interface{})
	if !ok {
		return rules, nil
	}

	for _, bucket := range buckets {
		b, ok := bucket.(map[string]interface{})
		if !ok {
			continue
		}

		ruleName, _ := b["key"].(string)
		triggers := int(ecFloat(b["doc_count"]))

		// RuleID dari rule.id (keyword) — bisa string atau numeric
		ruleID := ""
		if v, ok := b["rule_id"].(map[string]interface{}); ok {
			if bkts, ok := v["buckets"].([]interface{}); ok && len(bkts) > 0 {
				if first, ok := bkts[0].(map[string]interface{}); ok {
					// rule.id adalah keyword, bisa "string" atau "12345"
					switch k := first["key"].(type) {
					case string:
						ruleID = k
					case float64:
						ruleID = fmt.Sprintf("%d", int(k))
					}
				}
			}
		}

		// Description dari rule.category (pengganti alert.category)
		description := ""
		if v, ok := b["category"].(map[string]interface{}); ok {
			if bkts, ok := v["buckets"].([]interface{}); ok && len(bkts) > 0 {
				if first, ok := bkts[0].(map[string]interface{}); ok {
					description, _ = first["key"].(string)
				}
			}
		}

		// Status dari jumlah trigger — deterministik dari data nyata
		status := model.RuleStatusActive
		if triggers < 5 {
			status = model.RuleStatusTesting
		}

		rules = append(rules, model.CorrelationRule{
			RuleName:    ruleName,
			Triggers24h: triggers,
			SuccessRate: 0, // tidak tersedia — tidak ada field success/failure di mapping
			Status:      status,
			RuleID:      ruleID,
			Description: description,
		})
	}

	return rules, nil
}

// ─── GetAttackPatterns ────────────────────────────────────────────────────────
// Distribusi attack pattern berdasarkan threat.tactic.name (tersedia di kedua index).
// Severity dari avg event.severity (hanya tersedia di engine2 — engine1 docs akan null/skip).
//
// Field yang digunakan:
//   - threat.tactic.name (keyword) → group by — ✓ mapping engine1 & engine2
//   - event.severity     (long)    → avg — ✓ mapping engine2 (null untuk engine1 docs, di-skip avg)
func (r *EventCorrelationRepositoryImpl) GetAttackPatterns(ctx context.Context, limit int) ([]model.AttackPattern, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{"@timestamp": map[string]interface{}{"gte": "now-7d"}}},
					{"exists": map[string]interface{}{"field": "threat.tactic.name"}}, // ✓ engine1 & engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"total_with_tactics": map[string]interface{}{
				"value_count": map[string]interface{}{
					"field": "threat.tactic.name",
				},
			},
			"attack_patterns": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "threat.tactic.name", // ✓ mapping engine1 & engine2
					"size":  limit,
				},
				"aggs": map[string]interface{}{
					// event.severity hanya tersedia di engine2.
					// Untuk engine1 docs, avg aggregasi akan skip (null docs).
					"severity_avg": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.severity", // ✓ engine2; null-skip untuk engine1
						},
					},
				},
			},
		},
	}

	// Query keduanya: threat.tactic.name ada di engine1 & engine2
	result, err := r.executeQuery(ctx, query, ecBothIndex)
	if err != nil {
		return nil, fmt.Errorf("GetAttackPatterns: %w", err)
	}

	patterns := make([]model.AttackPattern, 0)

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return patterns, nil
	}

	totalCount := 0
	if v, ok := aggs["total_with_tactics"].(map[string]interface{}); ok {
		totalCount = int(ecFloat(v["value"]))
	}

	apAgg, ok := aggs["attack_patterns"].(map[string]interface{})
	if !ok {
		return patterns, nil
	}
	buckets, ok := apAgg["buckets"].([]interface{})
	if !ok {
		return patterns, nil
	}

	for _, bucket := range buckets {
		b, ok := bucket.(map[string]interface{})
		if !ok {
			continue
		}

		pattern, _ := b["key"].(string)
		count := int(ecFloat(b["doc_count"]))

		percentage := 0.0
		if totalCount > 0 {
			percentage = float64(count) / float64(totalCount) * 100
		}

		// Severity dari avg event.severity (skala 1=Critical,2=High,3=Medium — selaras semua modul)
		severity := model.CorrelationSeverityMedium
		if sevAvg, ok := b["severity_avg"].(map[string]interface{}); ok {
			if avg := ecFloat(sevAvg["value"]); avg > 0 {
				switch {
				case avg <= 1.5:
					severity = model.CorrelationSeverityCritical
				case avg <= 2.5:
					severity = model.CorrelationSeverityHigh
				case avg <= 3.5:
					severity = model.CorrelationSeverityMedium
				default:
					severity = model.CorrelationSeverityLow
				}
			}
		}

		patterns = append(patterns, model.AttackPattern{
			Pattern:    pattern,
			Count:      count,
			Percentage: percentage,
			Severity:   severity,
		})
	}

	return patterns, nil
}

// ─── GetSeverityBreakdown ─────────────────────────────────────────────────────
// Distribusi event.severity dari ndr-s1-engine2-*.
// Skala selaras semua modul: 1=Critical, 2=High, 3=Medium, ≥4=Low.
func (r *EventCorrelationRepositoryImpl) GetSeverityBreakdown(ctx context.Context) ([]model.SeverityBreakdown, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{"@timestamp": map[string]interface{}{"gte": "now-24h"}}},
					{"term": map[string]interface{}{"event.kind": "alert"}},      // ✓ mapping engine2
					{"exists": map[string]interface{}{"field": "event.severity"}}, // ✓ mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"severity_breakdown": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "event.severity", // ✓ mapping engine2 (pengganti alert.severity)
					"size":  10,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ecEngine2Index)
	if err != nil {
		return nil, fmt.Errorf("GetSeverityBreakdown: %w", err)
	}

	breakdown := make([]model.SeverityBreakdown, 0)

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return breakdown, nil
	}

	totalCount := 0
	severityCounts := make(map[int]int)

	if sevBreakdown, ok := aggs["severity_breakdown"].(map[string]interface{}); ok {
		if buckets, ok := sevBreakdown["buckets"].([]interface{}); ok {
			for _, bucket := range buckets {
				if b, ok := bucket.(map[string]interface{}); ok {
					sev := int(ecFloat(b["key"]))
					cnt := int(ecFloat(b["doc_count"]))
					severityCounts[sev] = cnt
					totalCount += cnt
				}
			}
		}
	}

	severityMap := map[int]model.CorrelationSeverity{
		1: model.CorrelationSeverityCritical,
		2: model.CorrelationSeverityHigh,
		3: model.CorrelationSeverityMedium,
	}

	for sev := 1; sev <= 3; sev++ {
		count := severityCounts[sev]
		percentage := 0.0
		if totalCount > 0 {
			percentage = float64(count) / float64(totalCount) * 100
		}
		breakdown = append(breakdown, model.SeverityBreakdown{
			Severity:   severityMap[sev],
			Count:      count,
			Percentage: percentage,
		})
	}

	// Low = semua event.severity ≥ 4
	lowCount := 0
	for sev, count := range severityCounts {
		if sev >= 4 {
			lowCount += count
		}
	}
	lowPercentage := 0.0
	if totalCount > 0 {
		lowPercentage = float64(lowCount) / float64(totalCount) * 100
	}
	breakdown = append(breakdown, model.SeverityBreakdown{
		Severity:   model.CorrelationSeverityLow,
		Count:      lowCount,
		Percentage: lowPercentage,
	})

	return breakdown, nil
}

// ─── GetConfidenceDistribution ────────────────────────────────────────────────
// Confidence dimap deterministik dari event.severity (proxy karena tidak ada
// dedicated confidence field di mapping):
//   sev=1 (Critical) → "90-100%"
//   sev=2 (High)     → "80-89%"
//   sev=3 (Medium)   → "70-79%"
//   sev≥4 (Low)      → "60-69%"
func (r *EventCorrelationRepositoryImpl) GetConfidenceDistribution(ctx context.Context) ([]model.ConfidenceDistribution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{"@timestamp": map[string]interface{}{"gte": "now-24h"}}},
					{"term": map[string]interface{}{"event.kind": "alert"}},      // ✓ mapping engine2
					{"exists": map[string]interface{}{"field": "event.severity"}}, // ✓ mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"severity_dist": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "event.severity", // ✓ mapping engine2 (pengganti alert.severity)
					"size":  10,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ecEngine2Index)
	if err != nil {
		return nil, fmt.Errorf("GetConfidenceDistribution: %w", err)
	}

	distribution := make([]model.ConfidenceDistribution, 0)

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return distribution, nil
	}

	totalCount := 0
	severityCounts := make(map[int]int)

	if sevDist, ok := aggs["severity_dist"].(map[string]interface{}); ok {
		if buckets, ok := sevDist["buckets"].([]interface{}); ok {
			for _, bucket := range buckets {
				if b, ok := bucket.(map[string]interface{}); ok {
					sev := int(ecFloat(b["key"]))
					cnt := int(ecFloat(b["doc_count"]))
					severityCounts[sev] = cnt
					totalCount += cnt
				}
			}
		}
	}

	// Confidence proxy dari event.severity — deterministik, tidak random
	lowCount := 0
	for sev, cnt := range severityCounts {
		if sev >= 4 {
			lowCount += cnt
		}
	}

	confidenceMap := map[string]int{
		"90-100%": severityCounts[1],
		"80-89%":  severityCounts[2],
		"70-79%":  severityCounts[3],
		"60-69%":  lowCount,
	}

	ranges := []string{"90-100%", "80-89%", "70-79%", "60-69%"}
	for _, cr := range ranges {
		count := confidenceMap[cr]
		percentage := 0.0
		if totalCount > 0 {
			percentage = float64(count) / float64(totalCount) * 100
		}
		distribution = append(distribution, model.ConfidenceDistribution{
			Range:      cr,
			Count:      count,
			Percentage: percentage,
		})
	}

	return distribution, nil
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

// ecFloat safely converts interface{} to float64.
func ecFloat(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case json.Number:
		f, _ := n.Float64()
		return f
	}
	return 0
}

// ecFilterCount mengambil doc_count dari filter sub-aggregation.
func ecFilterCount(bucket map[string]interface{}, name string) int {
	agg, ok := bucket[name].(map[string]interface{})
	if !ok {
		return 0
	}
	return int(ecFloat(agg["doc_count"]))
}

// ecStringKeys mengambil semua string key dari terms sub-aggregation.
func ecStringKeys(bucket map[string]interface{}, aggName string) []string {
	agg, ok := bucket[aggName].(map[string]interface{})
	if !ok {
		return []string{}
	}
	buckets, ok := agg["buckets"].([]interface{})
	if !ok {
		return []string{}
	}
	keys := make([]string, 0, len(buckets))
	for _, b := range buckets {
		if m, ok := b.(map[string]interface{}); ok {
			if k, ok := m["key"].(string); ok && k != "" {
				keys = append(keys, k)
			}
		}
	}
	return keys
}

func (r *EventCorrelationRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("error encoding query: %w", err)
	}
	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex(index),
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

// calculateTimeSpan menghitung durasi antara dua timestamp.
func calculateTimeSpan(start, end time.Time) string {
	if start.IsZero() || end.IsZero() {
		return ""
	}
	duration := end.Sub(start)
	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// formatRelativeTime mengkonversi timestamp ke format "Xh ago" / "Xm ago" / "Just now".
func formatRelativeTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	duration := time.Since(t)
	hours := int(duration.Hours())
	minutes := int(duration.Minutes())
	if hours > 0 {
		return fmt.Sprintf("%dh ago", hours)
	} else if minutes > 0 {
		return fmt.Sprintf("%dm ago", minutes)
	}
	return "Just now"
}
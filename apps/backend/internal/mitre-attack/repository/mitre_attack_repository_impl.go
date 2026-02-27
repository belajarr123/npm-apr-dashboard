package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/mitre-attack/model"
)

// ndrIndex menggabungkan engine1 (Zeek) dan engine2 (Suricata).
// Kedua index memiliki field threat.tactic.* dan threat.technique.* sesuai mapping.
const ndrIndex = "ndr-s1-engine1-*,ndr-s1-engine2-*"

// event.severity di kedua mapping bertipe long, skala: 1=Critical, 2=High, 3=Medium.
// Selaras dengan modul overview, active-threats, threat-timeline, threat-intelligence.

type MitreAttackRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewMitreAttackRepository(osClient *opensearch.Client) MitreAttackRepository {
	return &MitreAttackRepositoryImpl{osClient: osClient}
}

// trToGte mengkonversi TimeRange menjadi nilai gte untuk range query.
func trToGte(tr model.TimeRange) string {
	switch tr {
	case model.TimeRange1H:
		return "now-1h"
	case model.TimeRange6H:
		return "now-6h"
	case model.TimeRange24H:
		return "now-24h"
	case model.TimeRange7D:
		return "now-7d"
	case model.TimeRange30D:
		return "now-30d"
	default:
		return "now-7d"
	}
}

// mitreDateInterval menyimpan key dan value interval yang benar untuk date_histogram.
// OpenSearch rules:
//   - calendar_interval hanya untuk unit kalender eksak: 1m, 1h, 1d, 1w, 1M
//   - fixed_interval untuk durasi arbitrer: 5m, 30m, 12h, dll.
//
// "5m", "30m", "12h" WAJIB fixed_interval — calendar_interval akan error 400.
type mitreDateInterval struct {
	key   string
	value string
}

func intervalSpec(tr model.TimeRange) mitreDateInterval {
	switch tr {
	case model.TimeRange1H:
		return mitreDateInterval{"fixed_interval", "5m"}
	case model.TimeRange6H:
		return mitreDateInterval{"fixed_interval", "30m"}
	case model.TimeRange24H:
		return mitreDateInterval{"calendar_interval", "1h"}
	case model.TimeRange7D:
		return mitreDateInterval{"fixed_interval", "12h"}
	case model.TimeRange30D:
		return mitreDateInterval{"calendar_interval", "1d"}
	default:
		return mitreDateInterval{"fixed_interval", "12h"}
	}
}

// mitreFilter mengembalikan query filter untuk dokumen yang memiliki data MITRE ATT&CK.
// Menggunakan bool.filter (tidak scoring) untuk performa lebih baik.
func mitreFilter(gte string) map[string]interface{} {
	return map[string]interface{}{
		"bool": map[string]interface{}{
			"filter": []map[string]interface{}{
				{
					"range": map[string]interface{}{
						"@timestamp": map[string]interface{}{
							"gte": gte,
							"lte": "now",
						},
					},
				},
				{
					"exists": map[string]interface{}{
						"field": "threat.tactic.name", // ✓ mapping engine1 & engine2
					},
				},
				{
					"exists": map[string]interface{}{
						"field": "threat.technique.id", // ✓ mapping engine1 & engine2
					},
				},
			},
		},
	}
}

// severityFromAvg mengkonversi rata-rata event.severity ke label string.
// Selaras semua modul: event.severity 1=Critical, 2=High, 3=Medium.
// Avg bucket bisa desimal, threshold: ≤1.5=Critical, ≤2.5=High, ≤3.5=Medium, else=Low.
func severityFromAvg(avg float64) string {
	if avg <= 0 {
		return "Low"
	}
	switch {
	case avg <= 1.5:
		return "Critical"
	case avg <= 2.5:
		return "High"
	case avg <= 3.5:
		return "Medium"
	default:
		return "Low"
	}
}

// severityToHeat mengkonversi label severity ke heatLevel untuk UI heatmap.
func severityToHeat(severity string) string {
	switch severity {
	case "Critical":
		return "critical"
	case "High":
		return "high"
	case "Medium":
		return "med"
	default:
		return "low"
	}
}

// safeFloat64 mengambil nilai float64 dari map secara aman.
func safeFloat64(m map[string]interface{}, key string) float64 {
	switch v := m[key].(type) {
	case float64:
		return v
	case json.Number:
		f, _ := v.Float64()
		return f
	}
	return 0
}

// safeBuckets mengambil slice bucket dari aggs result secara aman.
func safeBuckets(aggs map[string]interface{}, aggName string) []interface{} {
	agg, ok := aggs[aggName].(map[string]interface{})
	if !ok {
		return nil
	}
	buckets, ok := agg["buckets"].([]interface{})
	if !ok {
		return nil
	}
	return buckets
}

// formatTimeAgo mengkonversi waktu menjadi format "X minutes/hours/days ago".
func formatTimeAgo(t time.Time) string {
	duration := time.Since(t)
	switch {
	case duration.Hours() < 1:
		return fmt.Sprintf("%d minutes ago", int(duration.Minutes()))
	case duration.Hours() < 24:
		return fmt.Sprintf("%d hours ago", int(duration.Hours()))
	default:
		return fmt.Sprintf("%d days ago", int(duration.Hours()/24))
	}
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// executeQuery menjalankan query ke OpenSearch dan mengembalikan hasil sebagai map.
func (r *MitreAttackRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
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

// =============================================================================
// GetStats
// Menjalankan 3 query ke ndr-s1-engine1-* dan ndr-s1-engine2-*:
//  1. Current period → detectedTechniques, activeTactics, mappedAlerts, mitigationsApplied
//  2. Current 7d     → cardinality teknik minggu ini
//  3. Previous 7d    → cardinality teknik minggu lalu (untuk delta newThisWeek)
//
// Field yang digunakan (sesuai mapping):
//   - threat.technique.id (keyword) → cardinality untuk detectedTechniques
//   - threat.tactic.id   (keyword)  → cardinality untuk activeTactics
//   - @timestamp          (date)    → value_count untuk mappedAlerts
//   - event.severity      (long)    → term=1 (Critical) untuk mitigationsApplied
// =============================================================================
func (r *MitreAttackRepositoryImpl) GetStats(ctx context.Context, tr model.TimeRange) (*model.MitreStats, error) {
	gte := trToGte(tr)

	query := map[string]interface{}{
		"query": mitreFilter(gte),
		"size":  0,
		"aggs": map[string]interface{}{
			"detected_techniques": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "threat.technique.id", // ✓ mapping engine1 & engine2
				},
			},
			"active_tactics": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "threat.tactic.id", // ✓ mapping engine1 & engine2
				},
			},
			"total_alerts": map[string]interface{}{
				"value_count": map[string]interface{}{
					"field": "@timestamp",
				},
			},
			// mitigationsApplied: event.severity=1 (Critical) — selaras semua modul.
			// Sebelumnya salah pakai event.severity > 50 (skala 1-100 yang tidak valid di mapping ini).
			"mitigations_applied": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{
						"event.severity": 1, // ✓ 1=Critical, selaras modul lain
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ndrIndex)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("aggregations not found in response")
	}

	detectedTechniques := int(safeFloat64(aggs["detected_techniques"].(map[string]interface{}), "value"))
	activeTactics := int(safeFloat64(aggs["active_tactics"].(map[string]interface{}), "value"))
	mappedAlerts := int64(safeFloat64(aggs["total_alerts"].(map[string]interface{}), "value"))
	mitigationsApplied := int(safeFloat64(aggs["mitigations_applied"].(map[string]interface{}), "doc_count"))

	// CoveragePercent: porsi Critical alerts dari total MITRE-mapped alerts.
	coveragePercent := 0.0
	if mappedAlerts > 0 && mitigationsApplied > 0 {
		coveragePercent = minFloat(100.0, float64(mitigationsApplied)/float64(mappedAlerts)*100)
	}

	// EffectivenessPercent: tidak dapat dihitung — event.outcome tidak ada di mapping.

	// newThisWeek: delta = cardinality teknik minggu ini - minggu lalu (min 0).
	weekQuery := map[string]interface{}{
		"query": mitreFilter("now-7d"),
		"size":  0,
		"aggs": map[string]interface{}{
			"curr_techniques": map[string]interface{}{
				"cardinality": map[string]interface{}{"field": "threat.technique.id"},
			},
		},
	}
	prevWeekQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"range": map[string]interface{}{"@timestamp": map[string]interface{}{"gte": "now-14d", "lte": "now-7d"}}},
					{"exists": map[string]interface{}{"field": "threat.tactic.name"}},
					{"exists": map[string]interface{}{"field": "threat.technique.id"}},
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"prev_techniques": map[string]interface{}{
				"cardinality": map[string]interface{}{"field": "threat.technique.id"},
			},
		},
	}

	weekResult, err := r.executeQuery(ctx, weekQuery, ndrIndex)
	if err != nil {
		return nil, err
	}
	prevWeekResult, err := r.executeQuery(ctx, prevWeekQuery, ndrIndex)
	if err != nil {
		return nil, err
	}

	currWeek := 0
	if wAggs, ok := weekResult["aggregations"].(map[string]interface{}); ok {
		if ct, ok := wAggs["curr_techniques"].(map[string]interface{}); ok {
			currWeek = int(safeFloat64(ct, "value"))
		}
	}
	prevWeek := 0
	if pAggs, ok := prevWeekResult["aggregations"].(map[string]interface{}); ok {
		if pt, ok := pAggs["prev_techniques"].(map[string]interface{}); ok {
			prevWeek = int(safeFloat64(pt, "value"))
		}
	}

	newThisWeek := currWeek - prevWeek
	if newThisWeek < 0 {
		newThisWeek = 0
	}

	return &model.MitreStats{
		DetectedTechniques:   detectedTechniques,
		ActiveTactics:        activeTactics,
		MappedAlerts:         mappedAlerts,
		MitigationsApplied:   mitigationsApplied,
		CoveragePercent:      coveragePercent,
		EffectivenessPercent: 0, // tidak tersedia — event.outcome tidak ada di mapping
		NewThisWeek:          newThisWeek,
	}, nil
}

// =============================================================================
// GetTacticsMatrix
// Mengambil heatmap taktik dan teknik MITRE ATT&CK.
//
// Field yang digunakan (sesuai mapping):
//   - threat.tactic.id      (keyword) → group by taktik
//   - threat.tactic.name    (keyword) → nama taktik
//   - threat.technique.id   (keyword) → group by teknik
//   - threat.technique.name (keyword) → nama teknik
//   - event.severity        (long)    → avg severity (skala 1=Critical,2=High,3=Medium)
// =============================================================================
func (r *MitreAttackRepositoryImpl) GetTacticsMatrix(ctx context.Context, tr model.TimeRange) ([]model.TacticColumn, error) {
	gte := trToGte(tr)

	query := map[string]interface{}{
		"query": mitreFilter(gte),
		"size":  0,
		"aggs": map[string]interface{}{
			"by_tactic_id": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "threat.tactic.id", // ✓ mapping engine1 & engine2
					"size":  14,
				},
				"aggs": map[string]interface{}{
					"tactic_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.tactic.name", // ✓ mapping engine1 & engine2
							"size":  1,
						},
					},
					"by_technique_id": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.technique.id", // ✓ mapping engine1 & engine2
							"size":  15,
							"order": map[string]interface{}{"_count": "desc"},
						},
						"aggs": map[string]interface{}{
							"technique_name": map[string]interface{}{
								"terms": map[string]interface{}{
									"field": "threat.technique.name", // ✓ mapping engine1 & engine2
									"size":  1,
								},
							},
							"avg_severity": map[string]interface{}{
								"avg": map[string]interface{}{
									"field": "event.severity", // ✓ mapping engine1 & engine2
								},
							},
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ndrIndex)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("aggregations not found in response")
	}

	tacticBuckets := safeBuckets(aggs, "by_tactic_id")
	tactics := make([]model.TacticColumn, 0, len(tacticBuckets))

	for _, tb := range tacticBuckets {
		tacticBucket, ok := tb.(map[string]interface{})
		if !ok {
			continue
		}

		tacticID, _ := tacticBucket["key"].(string)
		tacticName := tacticID
		tacticNameBuckets := safeBuckets(tacticBucket, "tactic_name")
		if len(tacticNameBuckets) > 0 {
			if name, ok := tacticNameBuckets[0].(map[string]interface{})["key"].(string); ok {
				tacticName = name
			}
		}

		techniqueBuckets := safeBuckets(tacticBucket, "by_technique_id")
		techniques := make([]model.Technique, 0, len(techniqueBuckets))

		for _, techB := range techniqueBuckets {
			techBucket, ok := techB.(map[string]interface{})
			if !ok {
				continue
			}

			techniqueID, _ := techBucket["key"].(string)
			count := int64(safeFloat64(techBucket, "doc_count"))

			techniqueName := techniqueID
			techNameBuckets := safeBuckets(techBucket, "technique_name")
			if len(techNameBuckets) > 0 {
				if name, ok := techNameBuckets[0].(map[string]interface{})["key"].(string); ok {
					techniqueName = name
				}
			}

			severity := "Low"
			heatLevel := "low"
			if avgMap, ok := techBucket["avg_severity"].(map[string]interface{}); ok {
				avg := safeFloat64(avgMap, "value")
				if avg > 0 {
					severity = severityFromAvg(avg)
					heatLevel = severityToHeat(severity)
				}
			}

			techniques = append(techniques, model.Technique{
				TechniqueID:    techniqueID,
				TechniqueName:  techniqueName,
				DetectionCount: count,
				Severity:       severity,
				HeatLevel:      heatLevel,
			})
		}

		tactics = append(tactics, model.TacticColumn{
			TacticID:   tacticID,
			TacticName: tacticName,
			Techniques: techniques,
		})
	}

	return tactics, nil
}

// =============================================================================
// GetTopTechniques
// Mengambil 10 teknik terdeteksi terbanyak.
//
// Field: threat.technique.id, threat.technique.name, event.severity
// =============================================================================
func (r *MitreAttackRepositoryImpl) GetTopTechniques(ctx context.Context, tr model.TimeRange) ([]model.Technique, error) {
	gte := trToGte(tr)

	query := map[string]interface{}{
		"query": mitreFilter(gte),
		"size":  0,
		"aggs": map[string]interface{}{
			"top_techniques": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "threat.technique.id", // ✓ mapping engine1 & engine2
					"size":  10,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"technique_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.technique.name", // ✓ mapping engine1 & engine2
							"size":  1,
						},
					},
					"avg_severity": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.severity", // ✓ mapping engine1 & engine2
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ndrIndex)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("aggregations not found in response")
	}

	buckets := safeBuckets(aggs, "top_techniques")
	techniques := make([]model.Technique, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}

		techniqueID, _ := bucket["key"].(string)
		count := int64(safeFloat64(bucket, "doc_count"))

		techniqueName := techniqueID
		nameBuckets := safeBuckets(bucket, "technique_name")
		if len(nameBuckets) > 0 {
			if name, ok := nameBuckets[0].(map[string]interface{})["key"].(string); ok {
				techniqueName = name
			}
		}

		severity := "Low"
		heatLevel := "low"
		if avgMap, ok := bucket["avg_severity"].(map[string]interface{}); ok {
			avg := safeFloat64(avgMap, "value")
			if avg > 0 {
				severity = severityFromAvg(avg)
				heatLevel = severityToHeat(severity)
			}
		}

		techniques = append(techniques, model.Technique{
			TechniqueID:    techniqueID,
			TechniqueName:  techniqueName,
			DetectionCount: count,
			Severity:       severity,
			HeatLevel:      heatLevel,
		})
	}

	return techniques, nil
}

// =============================================================================
// GetTechniqueTrends
// Mengambil tren deteksi top-5 teknik over time menggunakan SINGLE QUERY
// dengan sub-aggregation date_histogram — tidak ada N+1 query.
//
// Field: threat.technique.id, threat.technique.name, @timestamp
// =============================================================================
func (r *MitreAttackRepositoryImpl) GetTechniqueTrends(ctx context.Context, tr model.TimeRange) ([]model.TechniqueTrend, error) {
	gte := trToGte(tr)
	ispec := intervalSpec(tr) // fixed_interval atau calendar_interval yang benar

	dh := map[string]interface{}{
		"field":         "@timestamp",
		"min_doc_count": 0,
	}
	dh[ispec.key] = ispec.value

	query := map[string]interface{}{
		"query": mitreFilter(gte),
		"size":  0,
		"aggs": map[string]interface{}{
			"top_techniques": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "threat.technique.id", // ✓ mapping engine1 & engine2
					"size":  5,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"technique_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.technique.name", // ✓ mapping engine1 & engine2
							"size":  1,
						},
					},
					"over_time": map[string]interface{}{
						"date_histogram": dh,
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ndrIndex)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("aggregations not found in response")
	}

	techBuckets := safeBuckets(aggs, "top_techniques")
	trends := make([]model.TechniqueTrend, 0, len(techBuckets))

	for _, tb := range techBuckets {
		techBucket, ok := tb.(map[string]interface{})
		if !ok {
			continue
		}

		techniqueID, _ := techBucket["key"].(string)
		techniqueName := techniqueID
		nameBuckets := safeBuckets(techBucket, "technique_name")
		if len(nameBuckets) > 0 {
			if name, ok := nameBuckets[0].(map[string]interface{})["key"].(string); ok {
				techniqueName = name
			}
		}

		overTime, ok := techBucket["over_time"].(map[string]interface{})
		if !ok {
			continue
		}
		timeBuckets, ok := overTime["buckets"].([]interface{})
		if !ok {
			continue
		}

		points := make([]model.TrendPoint, 0, len(timeBuckets))
		for _, pb := range timeBuckets {
			pointBucket, ok := pb.(map[string]interface{})
			if !ok {
				continue
			}
			tsMs := int64(safeFloat64(pointBucket, "key"))
			count := int64(safeFloat64(pointBucket, "doc_count"))
			points = append(points, model.TrendPoint{
				Timestamp: time.UnixMilli(tsMs),
				Count:     count,
			})
		}

		trends = append(trends, model.TechniqueTrend{
			TechniqueID:   techniqueID,
			TechniqueName: techniqueName,
			Points:        points,
		})
	}

	return trends, nil
}

// =============================================================================
// GetTechniqueDetails
// Mengambil detail per-teknik: taktik, deteksi, severity, last seen.
//
// Field: threat.technique.id, threat.technique.name, threat.tactic.name,
//        event.severity, @timestamp.
//
// CATATAN: event.outcome tidak ada di mapping engine1 & engine2 (dynamic:false).
// MitigationStatus dibiarkan kosong — tidak ada data sumber yang valid.
// =============================================================================
func (r *MitreAttackRepositoryImpl) GetTechniqueDetails(ctx context.Context, tr model.TimeRange) ([]model.TechniqueDetail, error) {
	gte := trToGte(tr)

	query := map[string]interface{}{
		"query": mitreFilter(gte),
		"size":  0,
		"aggs": map[string]interface{}{
			"techniques": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "threat.technique.id", // ✓ mapping engine1 & engine2
					"size":  20,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"technique_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.technique.name", // ✓ mapping engine1 & engine2
							"size":  1,
						},
					},
					"tactic_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.tactic.name", // ✓ mapping engine1 & engine2
							"size":  1,
						},
					},
					"avg_severity": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.severity", // ✓ mapping engine1 & engine2, skala 1=Critical
						},
					},
					"last_seen": map[string]interface{}{
						"max": map[string]interface{}{
							"field": "@timestamp",
						},
					},
					// event.outcome dihapus — tidak ada di mapping engine1 & engine2
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ndrIndex)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("aggregations not found in response")
	}

	buckets := safeBuckets(aggs, "techniques")
	details := make([]model.TechniqueDetail, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}

		techniqueID, _ := bucket["key"].(string)
		count := int64(safeFloat64(bucket, "doc_count"))

		techniqueName := techniqueID
		techNameBuckets := safeBuckets(bucket, "technique_name")
		if len(techNameBuckets) > 0 {
			if name, ok := techNameBuckets[0].(map[string]interface{})["key"].(string); ok {
				techniqueName = name
			}
		}

		// Tactic dari OpenSearch — kosong jika tidak ada data (bukan "Unknown")
		tactic := ""
		tacticNameBuckets := safeBuckets(bucket, "tactic_name")
		if len(tacticNameBuckets) > 0 {
			if name, ok := tacticNameBuckets[0].(map[string]interface{})["key"].(string); ok {
				tactic = name
			}
		}

		severity := "Low"
		if avgMap, ok := bucket["avg_severity"].(map[string]interface{}); ok {
			avg := safeFloat64(avgMap, "value")
			if avg > 0 {
				severity = severityFromAvg(avg)
			}
		}

		// Last seen dari max @timestamp — kosong jika tidak ada data (bukan "Unknown")
		lastSeen := ""
		if lsMap, ok := bucket["last_seen"].(map[string]interface{}); ok {
			tsMs := int64(safeFloat64(lsMap, "value"))
			if tsMs > 0 {
				lastSeen = formatTimeAgo(time.UnixMilli(tsMs))
			}
		}

		details = append(details, model.TechniqueDetail{
			TechniqueID:      techniqueID,
			TechniqueName:    techniqueName,
			Tactic:           tactic,
			Detections:       count,
			Severity:         severity,
			MitigationStatus: "", // tidak tersedia — event.outcome tidak ada di mapping
			LastSeen:         lastSeen,
		})
	}

	return details, nil
}

// =============================================================================
// GetMitigations
// Mengambil daftar taktik terdeteksi beserta coverage dan teknik yang terlibat.
// Menggantikan implementasi lama yang menggunakan event.outcome (tidak ada di mapping).
//
// Field: threat.tactic.name, threat.technique.id, event.severity, @timestamp
// =============================================================================
func (r *MitreAttackRepositoryImpl) GetMitigations(ctx context.Context, tr model.TimeRange) ([]model.Mitigation, error) {
	gte := trToGte(tr)

	query := map[string]interface{}{
		"query": mitreFilter(gte),
		"size":  0,
		"aggs": map[string]interface{}{
			// Group by threat.tactic.name — setiap taktik = satu unit monitoring
			"by_tactic": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "threat.tactic.name", // ✓ mapping engine1 & engine2
					"size":  14,
				},
				"aggs": map[string]interface{}{
					"covered_techniques": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "threat.technique.id", // ✓ mapping engine1 & engine2
							"size":  5,
						},
					},
					"avg_severity": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.severity", // ✓ mapping engine1 & engine2
						},
					},
				},
			},
			"total_events": map[string]interface{}{
				"value_count": map[string]interface{}{
					"field": "@timestamp",
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, ndrIndex)
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("aggregations not found in response")
	}

	totalEvents := int(safeFloat64(aggs["total_events"].(map[string]interface{}), "value"))
	tacticBuckets := safeBuckets(aggs, "by_tactic")
	mitigations := make([]model.Mitigation, 0, len(tacticBuckets))

	for _, b := range tacticBuckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}

		tacticName, _ := bucket["key"].(string)
		if tacticName == "" {
			continue
		}
		count := int(safeFloat64(bucket, "doc_count"))

		coverage := 0.0
		if totalEvents > 0 {
			coverage = minFloat(100.0, float64(count)*100.0/float64(totalEvents))
		}

		// Status deterministik dari avg event.severity — tidak ada string hardcoded sembarang
		status := "Monitoring"
		if avgMap, ok := bucket["avg_severity"].(map[string]interface{}); ok {
			avg := safeFloat64(avgMap, "value")
			if avg > 0 && avg <= 1.5 {
				status = "Active Monitoring" // taktik didominasi Critical events (sev=1)
			}
		}

		techBuckets := safeBuckets(bucket, "covered_techniques")
		techniques := make([]string, 0, len(techBuckets))
		for _, tb := range techBuckets {
			techBucket, ok := tb.(map[string]interface{})
			if !ok {
				continue
			}
			if techID, ok := techBucket["key"].(string); ok && techID != "" {
				techniques = append(techniques, techID)
			}
		}

		mitigations = append(mitigations, model.Mitigation{
			Name:        tacticName,
			Description: fmt.Sprintf("%d events detected under %s tactic", count, tacticName),
			Status:      status,
			Coverage:    coverage,
			Techniques:  techniques,
			Icon:        "",
		})
	}

	return mitigations, nil
}
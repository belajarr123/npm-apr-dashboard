package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/threat-timeline/model"
)

type ThreatTimelineRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewThreatTimelineRepository(osClient *opensearch.Client) ThreatTimelineRepository {
	return &ThreatTimelineRepositoryImpl{osClient: osClient}
}

// timeRangeToES converts a TimeRange to OpenSearch "now-Xh/d" string.
func timeRangeToES(tr model.TimeRange) string {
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

// intervalSpec holds the correct OpenSearch date_histogram interval key and value.
//
// OpenSearch rules:
//   calendar_interval → only exact calendar units: minute/1m, hour/1h, day/1d, week/1w, month/1M
//   fixed_interval    → arbitrary durations: 5m, 30m, 12h, 2h, etc.
//
// "5m", "30m", "12h" MUST use fixed_interval — using calendar_interval causes 400 Bad Request.
type intervalSpec struct {
	key   string // "calendar_interval" or "fixed_interval"
	value string // e.g. "5m", "1h", "12h", "1d"
}

// histogramInterval returns the correct intervalSpec for a given TimeRange.
func histogramInterval(tr model.TimeRange) intervalSpec {
	switch tr {
	case model.TimeRange1H:
		return intervalSpec{"fixed_interval", "5m"}   // 12 punti per jam
	case model.TimeRange6H:
		return intervalSpec{"fixed_interval", "30m"}  // 12 punti per 6 jam
	case model.TimeRange24H:
		return intervalSpec{"calendar_interval", "1h"} // 24 punti
	case model.TimeRange7D:
		return intervalSpec{"fixed_interval", "12h"}  // 14 punti (7d × 2)
	case model.TimeRange30D:
		return intervalSpec{"calendar_interval", "1d"} // 30 punti
	default:
		return intervalSpec{"fixed_interval", "12h"}
	}
}

// applyInterval injects the interval into a date_histogram map.
func applyInterval(dhMap map[string]interface{}, spec intervalSpec) {
	dhMap[spec.key] = spec.value
}

// ─── GetTimelineStats ────────────────────────────────────────────────────────
// Menjalankan 2 query:
//  1. Current period: total + date_histogram (peak & avg dari data yang sama)
//  2. Previous period: total untuk TotalChangePercent & AverageChangePercent
//
// CATATAN: DetectionRate tidak tersedia karena alert.action tidak ada di mapping
// ndr-s1-engine2-*. Field tersebut dibiarkan zero-value.

func (r *ThreatTimelineRepositoryImpl) GetTimelineStats(ctx context.Context, tr model.TimeRange) (*model.TimelineStats, error) {
	gteStr := timeRangeToES(tr)

	// ── Query 1: current period — total + hourly histogram untuk peak & avg ──
	// Gunakan kedua index karena MainTimeline menampilkan total activity
	queryCurrent := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": gteStr,
					"lte": "now",
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			// Histogram per jam untuk menghitung peak dan rata-rata dari data yang sama
			"hourly": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": "1h",
					"time_zone":         "Asia/Jakarta",
					"min_doc_count":     0,
				},
			},
		},
	}

	// ── Query 2: previous period untuk delta ──
	prevGte, prevLte := prevPeriodRange(tr)
	queryPrev := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": prevGte,
					"lte": prevLte,
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"hourly": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": "1h",
					"time_zone":         "Asia/Jakarta",
					"min_doc_count":     0,
				},
			},
		},
	}

	// CATATAN: DetectionRate tidak dihitung karena alert.action tidak ada di
	// mapping ndr-s1-engine2-*. DetectionRate dan DetectionRateChange dibiarkan zero.

	// Jalankan kedua query — gunakan kedua index untuk total activity
	resCurr, err := r.executeQuery(ctx, queryCurrent, "ndr-s1-engine2-*,ndr-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("GetTimelineStats current: %w", err)
	}
	resPrev, err := r.executeQuery(ctx, queryPrev, "ndr-s1-engine2-*,ndr-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("GetTimelineStats prev: %w", err)
	}

	stats := &model.TimelineStats{}

	// ── Total current ──
	currTotal := hitsTotal(resCurr)
	prevTotal := hitsTotal(resPrev)
	stats.TotalThreats = currTotal

	// ── TotalChangePercent ──
	if prevTotal > 0 {
		stats.TotalChangePercent = float64(currTotal-prevTotal) / float64(prevTotal) * 100
	}

	// ── PeakHour & AveragePerHour dari hourly histogram yang SAMA dengan TotalThreats ──
	// Ini memastikan konsistensi: peak tidak bisa melebihi total
	loc, _ := time.LoadLocation("Asia/Jakarta")
	currBuckets := extractHourlyBuckets(resCurr)
	prevBuckets := extractHourlyBuckets(resPrev)

	peakCount := 0
	peakHour := ""
	bucketSum := 0
	nonZeroBuckets := 0

	for _, b := range currBuckets {
		bucketSum += b.count
		if b.count > 0 {
			nonZeroBuckets++
		}
		if b.count > peakCount {
			peakCount = b.count
			t := time.UnixMilli(b.keyMs).In(loc)
			peakHour = t.Format("15:04")
		}
	}
	stats.PeakHour = peakHour
	stats.PeakHourCount = peakCount

	// AveragePerHour: rata-rata dari jam yang benar-benar ada data (non-zero bucket)
	// Jika tidak ada data sama sekali, biarkan zero — tidak pakai divisor hardcoded.
	if nonZeroBuckets > 0 {
		stats.AveragePerHour = currTotal / nonZeroBuckets
	}

	// AverageChangePercent vs previous period
	prevNonZero := 0
	prevBucketSum := 0
	for _, b := range prevBuckets {
		prevBucketSum += b.count
		if b.count > 0 {
			prevNonZero++
		}
	}
	prevAvg := 0
	if prevNonZero > 0 {
		prevAvg = prevBucketSum / prevNonZero
	}
	if prevAvg > 0 {
		stats.AverageChangePercent = float64(stats.AveragePerHour-prevAvg) / float64(prevAvg) * 100
	}

	// ── DetectionRate dari alert.action ──
	// DetectionRate & DetectionRateChange: tidak dapat dihitung karena alert.action
	// tidak ada di mapping ndr-s1-engine2-*. Dibiarkan zero-value (0.0).

	return stats, nil
}

// ─── GetMainTimeline ─────────────────────────────────────────────────────────
// Total activity dari KEDUA index (Zeek + Suricata) digabung per bucket waktu.

func (r *ThreatTimelineRepositoryImpl) GetMainTimeline(ctx context.Context, tr model.TimeRange) ([]model.TimelinePoint, error) {
	gteStr := timeRangeToES(tr)
	ispec := histogramInterval(tr)
	loc, _ := time.LoadLocation("Asia/Jakarta")

	makeQuery := func() map[string]interface{} {
		dh := map[string]interface{}{
			"field":         "@timestamp",
			"time_zone":     "Asia/Jakarta",
			"min_doc_count": 0,
		}
		applyInterval(dh, ispec)
		return map[string]interface{}{
			"query": map[string]interface{}{
				"range": map[string]interface{}{
					"@timestamp": map[string]interface{}{
						"gte": gteStr,
						"lte": "now",
					},
				},
			},
			"size": 0,
			"aggs": map[string]interface{}{
				"timeline": map[string]interface{}{
					"date_histogram": dh,
				},
			},
		}
	}

	resZeek, err := r.executeQuery(ctx, makeQuery(), "ndr-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("GetMainTimeline zeek: %w", err)
	}
	resSuricata, err := r.executeQuery(ctx, makeQuery(), "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetMainTimeline suricata: %w", err)
	}

	// Gabungkan kedua map berdasarkan timestamp bucket
	zeekMap := extractBucketMap(resZeek)
	suricataMap := extractBucketMap(resSuricata)

	allKeys := map[int64]bool{}
	for k := range zeekMap {
		allKeys[k] = true
	}
	for k := range suricataMap {
		allKeys[k] = true
	}

	points := make([]model.TimelinePoint, 0, len(allKeys))
	for k := range allKeys {
		points = append(points, model.TimelinePoint{
			Timestamp: time.UnixMilli(k).In(loc),
			Count:     zeekMap[k] + suricataMap[k],
		})
	}

	sort.Slice(points, func(i, j int) bool {
		return points[i].Timestamp.Before(points[j].Timestamp)
	})
	return points, nil
}

// ─── GetSeverityTimeline ─────────────────────────────────────────────────────
// Hanya dari ndr-s1-engine2-* karena event.severity hanya ada di engine2 (Suricata).
// Severity mapping selaras dengan overview: event.severity 1=Critical, 2=High, 3=Medium.

func (r *ThreatTimelineRepositoryImpl) GetSeverityTimeline(ctx context.Context, tr model.TimeRange, severity string) ([]model.TimelinePoint, error) {
	gteStr := timeRangeToES(tr)
	ispec := histogramInterval(tr)
	loc, _ := time.LoadLocation("Asia/Jakarta")

	// Mapping event.severity selaras dengan overview & active-threats:
	//   event.severity=1 → Critical, =2 → High, =3 → Medium
	sevInt := 1
	switch strings.ToLower(severity) {
	case "critical":
		sevInt = 1
	case "high":
		sevInt = 2
	case "medium":
		sevInt = 3
	}

	dh := map[string]interface{}{
		"field":         "@timestamp",
		"time_zone":     "Asia/Jakarta",
		"min_doc_count": 0,
	}
	applyInterval(dh, ispec)
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": gteStr,
								"lte": "now",
							},
						},
					},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"term": map[string]interface{}{"event.severity": sevInt}}, // ✓ ada di mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"timeline": map[string]interface{}{
				"date_histogram": dh,
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetSeverityTimeline(%s): %w", severity, err)
	}

	buckets := extractAggBuckets(result, "timeline")
	points := make([]model.TimelinePoint, 0, len(buckets))
	for _, b := range buckets {
		points = append(points, model.TimelinePoint{
			Timestamp: time.UnixMilli(b.keyMs).In(loc),
			Count:     b.count,
		})
	}
	return points, nil
}

// ─── GetHeatmap ──────────────────────────────────────────────────────────────
// Fixed 7 hari terakhir, bucket 2-jam (12 kolom: 00,02,04,...22).
// Gunakan kedua index untuk total activity.

func (r *ThreatTimelineRepositoryImpl) GetHeatmap(ctx context.Context) ([]model.HeatmapRow, error) {
	loc, _ := time.LoadLocation("Asia/Jakarta")

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-7d",
					"lte": "now",
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			// Level 1: bucket per hari
			"by_day": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": "1d",
					"time_zone":         "Asia/Jakarta",
					"min_doc_count":     0,
				},
				"aggs": map[string]interface{}{
					// Level 2: bucket per 2 jam dalam sehari
					"by_2h": map[string]interface{}{
						"date_histogram": map[string]interface{}{
							"field":             "@timestamp",
							"fixed_interval":    "2h",
							"time_zone":         "Asia/Jakarta",
							"min_doc_count":     0,
						},
					},
				},
			},
		},
	}

	resZeek, err := r.executeQuery(ctx, query, "ndr-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("GetHeatmap zeek: %w", err)
	}
	resSuricata, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetHeatmap suricata: %w", err)
	}

	// Merge kedua hasil ke dalam struktur heatmap
	type dayKey struct{ year, month, day int }
	type heatEntry struct {
		dayLabel    string
		hourlyMap   map[int]int // hour(0,2,4,...22) → count
	}

	days := map[dayKey]*heatEntry{}

	mergeHeatmap := func(res map[string]interface{}) {
		aggs, ok := res["aggregations"].(map[string]interface{})
		if !ok {
			return
		}
		byDay, ok := aggs["by_day"].(map[string]interface{})
		if !ok {
			return
		}
		dayBuckets, ok := byDay["buckets"].([]interface{})
		if !ok {
			return
		}
		for _, db := range dayBuckets {
			dayBucket, ok := db.(map[string]interface{})
			if !ok {
				continue
			}
			dayMs := int64(toFloat64(dayBucket["key"]))
			dayTime := time.UnixMilli(dayMs).In(loc)
			dk := dayKey{dayTime.Year(), int(dayTime.Month()), dayTime.Day()}

			if _, exists := days[dk]; !exists {
				days[dk] = &heatEntry{
					dayLabel:  dayTime.Format("Mon 2"),
					hourlyMap: make(map[int]int),
				}
			}

			by2h, ok := dayBucket["by_2h"].(map[string]interface{})
			if !ok {
				continue
			}
			hourBuckets, ok := by2h["buckets"].([]interface{})
			if !ok {
				continue
			}
			for _, hb := range hourBuckets {
				hBucket, ok := hb.(map[string]interface{})
				if !ok {
					continue
				}
				hourMs := int64(toFloat64(hBucket["key"]))
				hourTime := time.UnixMilli(hourMs).In(loc)
				hour := hourTime.Hour()
				// Normalisasi ke slot 2-jam: jam 0,2,4,...22
				slot := (hour / 2) * 2
				days[dk].hourlyMap[slot] += int(toFloat64(hBucket["doc_count"]))
			}
		}
	}

	mergeHeatmap(resZeek)
	mergeHeatmap(resSuricata)

	// Sort hari
	sortedKeys := make([]dayKey, 0, len(days))
	for k := range days {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Slice(sortedKeys, func(i, j int) bool {
		a, b := sortedKeys[i], sortedKeys[j]
		if a.year != b.year {
			return a.year < b.year
		}
		if a.month != b.month {
			return a.month < b.month
		}
		return a.day < b.day
	})

	rows := make([]model.HeatmapRow, 0, len(sortedKeys))
	for _, dk := range sortedKeys {
		entry := days[dk]
		hourlyValues := make([]int, 12)
		for i := 0; i < 12; i++ {
			slot := i * 2 // 0,2,4,...22
			hourlyValues[i] = entry.hourlyMap[slot]
		}
		rows = append(rows, model.HeatmapRow{
			DayLabel:     entry.dayLabel,
			HourlyValues: hourlyValues,
		})
	}
	return rows, nil
}

// ─── GetThreatTypeTrends ─────────────────────────────────────────────────────
// Top N threat types berdasarkan rule.category (engine2/Suricata) dan zeek.log_type (engine1/Zeek).
// Setiap type menghasilkan satu series time-series.

func (r *ThreatTimelineRepositoryImpl) GetThreatTypeTrends(ctx context.Context, tr model.TimeRange, topN int) ([]model.ThreatTypeTrend, error) {
	gteStr := timeRangeToES(tr)
	ispec := histogramInterval(tr)
	loc, _ := time.LoadLocation("Asia/Jakarta")

	// ── Step 1: top N rule.category dari engine2 (Suricata) ──
	// rule.category ✓ ada di mapping engine2 (pengganti alert.category)
	dhSuricata := map[string]interface{}{
		"field":         "@timestamp",
		"time_zone":     "Asia/Jakarta",
		"min_doc_count": 0,
	}
	applyInterval(dhSuricata, ispec)
	queryTopSuricata := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": gteStr, "lte": "now",
							},
						},
					},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"exists": map[string]interface{}{"field": "rule.category"}}, // ✓ mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"top_types": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "rule.category", // ✓ ada di mapping engine2
					"size":  topN,
				},
				"aggs": map[string]interface{}{
					"over_time": map[string]interface{}{
						"date_histogram": dhSuricata,
					},
				},
			},
		},
	}

	// ── Step 2: top N zeek.log_type dari engine1 (Zeek) ──
	// zeek.log_type ✓ ada di mapping engine1
	dhZeek := map[string]interface{}{
		"field":         "@timestamp",
		"time_zone":     "Asia/Jakarta",
		"min_doc_count": 0,
	}
	applyInterval(dhZeek, ispec)
	queryTopZeek := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": gteStr, "lte": "now",
							},
						},
					},
					{"exists": map[string]interface{}{"field": "zeek.log_type"}}, // ✓ ada di mapping engine1
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"top_types": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "zeek.log_type",
					"size":  topN,
				},
				"aggs": map[string]interface{}{
					"over_time": map[string]interface{}{
						"date_histogram": dhZeek,
					},
				},
			},
		},
	}

	resSuricata, err := r.executeQuery(ctx, queryTopSuricata, "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetThreatTypeTrends suricata: %w", err)
	}
	resZeek, err := r.executeQuery(ctx, queryTopZeek, "ndr-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("GetThreatTypeTrends zeek: %w", err)
	}

	trends := []model.ThreatTypeTrend{}

	parseTypeTrend := func(res map[string]interface{}) {
		aggs, ok := res["aggregations"].(map[string]interface{})
		if !ok {
			return
		}
		topTypes, ok := aggs["top_types"].(map[string]interface{})
		if !ok {
			return
		}
		buckets, ok := topTypes["buckets"].([]interface{})
		if !ok {
			return
		}
		for _, b := range buckets {
			bucket, ok := b.(map[string]interface{})
			if !ok {
				continue
			}
			label, _ := bucket["key"].(string)
			overTime, ok := bucket["over_time"].(map[string]interface{})
			if !ok {
				continue
			}
			timeBuckets, ok := overTime["buckets"].([]interface{})
			if !ok {
				continue
			}

			points := make([]model.TimelinePoint, 0, len(timeBuckets))
			for _, tb := range timeBuckets {
				tb2, ok := tb.(map[string]interface{})
				if !ok {
					continue
				}
				ms := int64(toFloat64(tb2["key"]))
				points = append(points, model.TimelinePoint{
					Timestamp: time.UnixMilli(ms).In(loc),
					Count:     int(toFloat64(tb2["doc_count"])),
				})
			}
			trends = append(trends, model.ThreatTypeTrend{
				Label:  label,
				Points: points,
			})
		}
	}

	parseTypeTrend(resSuricata)
	parseTypeTrend(resZeek)

	// Sort by total count desc, ambil top N overall
	sort.Slice(trends, func(i, j int) bool {
		sumI, sumJ := 0, 0
		for _, p := range trends[i].Points {
			sumI += p.Count
		}
		for _, p := range trends[j].Points {
			sumJ += p.Count
		}
		return sumI > sumJ
	})
	if len(trends) > topN {
		trends = trends[:topN]
	}

	return trends, nil
}

// ─── GetGeoTrends ────────────────────────────────────────────────────────────
// Top N negara berdasarkan source.geo.country_name.
// Gunakan kedua index untuk mendapat geographic distribution lengkap.

func (r *ThreatTimelineRepositoryImpl) GetGeoTrends(ctx context.Context, tr model.TimeRange, topN int) ([]model.GeoTrend, error) {
	gteStr := timeRangeToES(tr)
	ispec := histogramInterval(tr)
	loc, _ := time.LoadLocation("Asia/Jakarta")

	// Step 1: temukan top N negara dari kedua index
	dhGeo := map[string]interface{}{
		"field":         "@timestamp",
		"time_zone":     "Asia/Jakarta",
		"min_doc_count": 0,
	}
	applyInterval(dhGeo, ispec)
	queryTopCountries := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": gteStr, "lte": "now",
							},
						},
					},
					{"exists": map[string]interface{}{"field": "source.geo.country_name"}},
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"top_countries": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.geo.country_name",
					"size":  topN,
				},
				"aggs": map[string]interface{}{
					"over_time": map[string]interface{}{
						"date_histogram": dhGeo,
					},
				},
			},
		},
	}

	// Query ke kedua index sekaligus — OpenSearch mendukung multi-index
	result, err := r.executeQuery(ctx, queryTopCountries, "ndr-s1-engine2-*,ndr-s1-engine1-*")
	if err != nil {
		return nil, fmt.Errorf("GetGeoTrends: %w", err)
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return []model.GeoTrend{}, nil
	}
	topCountries, ok := aggs["top_countries"].(map[string]interface{})
	if !ok {
		return []model.GeoTrend{}, nil
	}
	buckets, ok := topCountries["buckets"].([]interface{})
	if !ok {
		return []model.GeoTrend{}, nil
	}

	trends := make([]model.GeoTrend, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		country, _ := bucket["key"].(string)
		overTime, ok := bucket["over_time"].(map[string]interface{})
		if !ok {
			continue
		}
		timeBuckets, ok := overTime["buckets"].([]interface{})
		if !ok {
			continue
		}

		points := make([]model.TimelinePoint, 0, len(timeBuckets))
		for _, tb := range timeBuckets {
			tb2, ok := tb.(map[string]interface{})
			if !ok {
				continue
			}
			ms := int64(toFloat64(tb2["key"]))
			points = append(points, model.TimelinePoint{
				Timestamp: time.UnixMilli(ms).In(loc),
				Count:     int(toFloat64(tb2["doc_count"])),
			})
		}
		trends = append(trends, model.GeoTrend{
			Country: country,
			Points:  points,
		})
	}
	return trends, nil
}

// ─── GetKeyEvents ────────────────────────────────────────────────────────────
// Ambil top N events berdasarkan event.severity dari ndr-s1-engine2-*.
// Menggunakan rule.name (pengganti alert.signature) dan rule.category (pengganti alert.category).
// Severity mapping selaras dengan overview: event.severity 1=Critical, 2=High, 3=Medium.

func (r *ThreatTimelineRepositoryImpl) GetKeyEvents(ctx context.Context, tr model.TimeRange) ([]model.KeyEvent, error) {
	gteStr := timeRangeToES(tr)
	loc, _ := time.LoadLocation("Asia/Jakarta")

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": gteStr,
								"lte": "now",
							},
						},
					},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"exists": map[string]interface{}{"field": "event.severity"}}, // ✓ mapping engine2
					{"exists": map[string]interface{}{"field": "rule.name"}},       // ✓ mapping engine2
				},
			},
		},
		// Hanya field yang tersedia di mapping engine2
		"_source": []string{
			"@timestamp",
			"event.severity",  // ✓ ada di mapping engine2 (pengganti alert.severity)
			"rule.name",       // ✓ ada di mapping engine2 (pengganti alert.signature)
			"rule.category",   // ✓ ada di mapping engine2 (pengganti alert.category)
			"source.ip",
			"destination.ip",
		},
		// Sort: event.severity asc (1=Critical = tertinggi) → timestamp desc
		"sort": []interface{}{
			map[string]interface{}{"event.severity": map[string]interface{}{"order": "asc"}},
			map[string]interface{}{"@timestamp": map[string]interface{}{"order": "desc"}},
		},
		"size": 20,
	}

	result, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, fmt.Errorf("GetKeyEvents: %w", err)
	}

	hitsWrapper, ok := result["hits"].(map[string]interface{})
	if !ok {
		return []model.KeyEvent{}, nil
	}
	rawHits, _ := hitsWrapper["hits"].([]interface{})
	events := make([]model.KeyEvent, 0, len(rawHits))

	// Deduplikasi berdasarkan rule.name — hindari deretan event identik
	seenSignatures := map[string]int{} // signature → count

	for _, hit := range rawHits {
		h, ok := hit.(map[string]interface{})
		if !ok {
			continue
		}
		src, ok := h["_source"].(map[string]interface{})
		if !ok {
			continue
		}

		// ── Timestamp dengan timezone yang benar ──
		tsStr := getNestedStrTL(src, "@timestamp")
		ts, _ := time.Parse(time.RFC3339Nano, tsStr)
		if ts.IsZero() {
			ts, _ = time.Parse(time.RFC3339, tsStr)
		}
		ts = ts.In(loc) // konversi UTC → Asia/Jakarta

		// ── Alert fields dari mapping engine2 ──
		signature := getNestedStrTL(src, "rule", "name")        // ✓ rule.name = pengganti alert.signature
		category := getNestedStrTL(src, "rule", "category")     // ✓ rule.category = pengganti alert.category
		sevInt := getIntTL(src, "event", "severity")            // ✓ event.severity = pengganti alert.severity

		// ── Severity mapping selaras dengan overview & active-threats ──
		// event.severity: 1=Critical, 2=High, 3=Medium
		var sev model.KeyEventSeverity
		switch sevInt {
		case 1:
			sev = model.KeyEventCritical
		case 2:
			sev = model.KeyEventHigh
		default:
			sev = model.KeyEventMedium
		}

		// ── Title: rule.name sebagai judul event ──
		title := signature
		if title == "" {
			title = category
		}

		// ── Description: gabungkan category + context source/dest ──
		srcIP := getNestedStrTL(src, "source", "ip")
		dstIP := getNestedStrTL(src, "destination", "ip")
		desc := buildEventDescription(category, srcIP, dstIP)

		// ── Batasi duplikasi: max 3 event per rule.name ──
		seenSignatures[signature]++
		if seenSignatures[signature] > 3 {
			continue
		}

		events = append(events, model.KeyEvent{
			Timestamp:   ts,
			Title:       title,
			Description: desc,
			Severity:    sev,
		})
	}

	return events, nil
}

// buildEventDescription membuat deskripsi dari fields yang tersedia di OpenSearch.
// Tidak menggunakan string hardcoded — jika field kosong, bagian tersebut dihilangkan.
func buildEventDescription(category, srcIP, dstIP string) string {
	switch {
	case category != "" && srcIP != "" && dstIP != "":
		return fmt.Sprintf("%s: %s → %s", category, srcIP, dstIP)
	case category != "" && srcIP != "":
		return fmt.Sprintf("%s from %s", category, srcIP)
	case category != "" && dstIP != "":
		return fmt.Sprintf("%s targeting %s", category, dstIP)
	case category != "":
		return category
	case srcIP != "" && dstIP != "":
		return fmt.Sprintf("%s → %s", srcIP, dstIP)
	case srcIP != "":
		return srcIP
	case dstIP != "":
		return dstIP
	default:
		return ""
	}
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

// prevPeriodRange returns RFC3339 gte/lte for the previous period of same length.
// Contoh: TimeRange7D current = [now-7d, now], previous = [now-14d, now-7d]
func prevPeriodRange(tr model.TimeRange) (gte, lte string) {
	now := time.Now()
	var dur time.Duration
	switch tr {
	case model.TimeRange1H:
		dur = 1 * time.Hour
	case model.TimeRange6H:
		dur = 6 * time.Hour
	case model.TimeRange24H:
		dur = 24 * time.Hour
	case model.TimeRange7D:
		dur = 7 * 24 * time.Hour
	case model.TimeRange30D:
		dur = 30 * 24 * time.Hour
	default:
		dur = 7 * 24 * time.Hour
	}
	lteTime := now.Add(-dur)
	gteTime := lteTime.Add(-dur)
	return gteTime.Format(time.RFC3339), lteTime.Format(time.RFC3339)
}

func (r *ThreatTimelineRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex(index),
		r.osClient.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("opensearch error %s: %s", res.Status(), string(body))
	}
	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return result, nil
}

// hitsTotal mengambil hits.total.value dari response dengan aman.
func hitsTotal(res map[string]interface{}) int {
	if hits, ok := res["hits"].(map[string]interface{}); ok {
		if total, ok := hits["total"].(map[string]interface{}); ok {
			return int(toFloat64(total["value"]))
		}
	}
	return 0
}

type bucketEntry struct {
	keyMs int64
	count int
}

// extractHourlyBuckets mengambil date_histogram "hourly" agg buckets.
func extractHourlyBuckets(res map[string]interface{}) []bucketEntry {
	return extractAggBuckets(res, "hourly")
}

// extractAggBuckets mengambil date_histogram buckets dari aggregation bernama aggName.
func extractAggBuckets(res map[string]interface{}, aggName string) []bucketEntry {
	entries := []bucketEntry{}
	aggs, ok := res["aggregations"].(map[string]interface{})
	if !ok {
		return entries
	}
	agg, ok := aggs[aggName].(map[string]interface{})
	if !ok {
		return entries
	}
	buckets, ok := agg["buckets"].([]interface{})
	if !ok {
		return entries
	}
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		entries = append(entries, bucketEntry{
			keyMs: int64(toFloat64(bucket["key"])),
			count: int(toFloat64(bucket["doc_count"])),
		})
	}
	return entries
}

// extractBucketMap mengubah date_histogram buckets ke map[ms]count.
func extractBucketMap(res map[string]interface{}) map[int64]int {
	m := map[int64]int{}
	for _, b := range extractAggBuckets(res, "timeline") {
		m[b.keyMs] = b.count
	}
	return m
}

// ── Typed helpers untuk threat-timeline package ──
// (Terpisah dari active-threats helpers untuk menghindari konflik package)

func getNestedStrTL(src map[string]interface{}, keys ...string) string {
	current := src
	for i, k := range keys {
		val, exists := current[k]
		if !exists || val == nil {
			return ""
		}
		if i == len(keys)-1 {
			switch v := val.(type) {
			case string:
				return v
			default:
				return fmt.Sprintf("%v", v)
			}
		}
		next, ok := val.(map[string]interface{})
		if !ok {
			return ""
		}
		current = next
	}
	return ""
}

func getIntTL(src map[string]interface{}, keys ...string) int {
	current := src
	for i, k := range keys {
		val, exists := current[k]
		if !exists || val == nil {
			return 0
		}
		if i == len(keys)-1 {
			return int(toFloat64(val))
		}
		next, ok := val.(map[string]interface{})
		if !ok {
			return 0
		}
		current = next
	}
	return 0
}

func toFloat64(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	}
	return 0
}
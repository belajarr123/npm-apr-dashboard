package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/active-threats/model"
)

type ActiveThreatsRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewActiveThreatsRepository(osClient *opensearch.Client) ActiveThreatsRepository {
	return &ActiveThreatsRepositoryImpl{osClient: osClient}
}

// ─── GetThreatStats ──────────────────────────────────────────────────────────
// Menjalankan 3 query ke ndr-s1-engine2-* untuk mengisi stat card:
//  1. Last 24h  → distribusi event.severity (Critical/High)
//  2. Last 1h   → count event.severity=1 (Critical) untuk CriticalLastHour
//  3. Prev 1h   → count event.severity=1 window sebelumnya untuk HighLastHourDelta

func (r *ActiveThreatsRepositoryImpl) GetThreatStats(ctx context.Context) (*model.ThreatStats, error) {
	now := time.Now()
	oneHourAgo := now.Add(-1 * time.Hour)
	twoHoursAgo := now.Add(-2 * time.Hour)

	// ── Query 1: 24h — severity distribution ──
	// Menggunakan event.severity (✓ ada di mapping engine2) sebagai pengganti alert.severity.
	// Mapping severity selaras dengan overview:
	//   event.severity=1 → Critical, =2 → High, =3 → Medium
	// Filter event.kind=alert agar hanya alert yang dihitung, bukan flow biasa.
	query24h := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": now.Add(-24 * time.Hour).Format(time.RFC3339),
								"lte": now.Format(time.RFC3339),
							},
						},
					},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"exists": map[string]interface{}{"field": "event.severity"}},
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_severity": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "event.severity", // ✓ ada di mapping engine2
					"size":  10,
				},
			},
		},
	}

	// ── Query 2: 1h terakhir — count sev=1 (Critical) ──
	// event.severity=1 selaras dengan critical_incidents di overview
	makeSev1Query := func(gte, lte time.Time) map[string]interface{} {
		return map[string]interface{}{
			"query": map[string]interface{}{
				"bool": map[string]interface{}{
					"filter": []map[string]interface{}{
						{
							"range": map[string]interface{}{
								"@timestamp": map[string]interface{}{
									"gte": gte.Format(time.RFC3339),
									"lte": lte.Format(time.RFC3339),
								},
							},
						},
						{"term": map[string]interface{}{"event.kind": "alert"}},
						// event.severity=1 = Critical (selaras dengan overview critical_incidents)
						{"term": map[string]interface{}{"event.severity": 1}},
					},
				},
			},
			"size": 0,
		}
	}

	res24h, err := r.executeQuery(ctx, query24h, "ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}
	resCurrentHour, err := r.executeQuery(ctx, makeSev1Query(oneHourAgo, now), "ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}
	// Window 1-2 jam lalu untuk menghitung delta trend yang akurat
	resPrevHour, err := r.executeQuery(ctx, makeSev1Query(twoHoursAgo, oneHourAgo), "ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}

	stats := &model.ThreatStats{}
	totalAll := 0

	if aggs, ok := res24h["aggregations"].(map[string]interface{}); ok {
		// ── Severity buckets dari event.severity ──
		// event.severity: 1=Critical, 2=High, 3=Medium (selaras overview)
		if sevAgg, ok := aggs["by_severity"].(map[string]interface{}); ok {
			if buckets, ok := sevAgg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket, ok := b.(map[string]interface{})
					if !ok {
						continue
					}
					count := int(toFloat64(bucket["doc_count"]))
					totalAll += count
					switch int(toFloat64(bucket["key"])) {
					case 1:
						stats.CriticalCount = count
					case 2:
						stats.HighCount = count
					}
				}
			}
		}
	}

	// ── CriticalLastHour dari query window 1h terakhir ──
	currentHourCount := 0
	if hits, ok := resCurrentHour["hits"].(map[string]interface{}); ok {
		if total, ok := hits["total"].(map[string]interface{}); ok {
			currentHourCount = int(toFloat64(total["value"]))
		}
	}
	stats.CriticalLastHour = currentHourCount

	// ── HighLastHourDelta: perbandingan real 1h sekarang vs 1h sebelumnya ──
	prevHourCount := 0
	if hits, ok := resPrevHour["hits"].(map[string]interface{}); ok {
		if total, ok := hits["total"].(map[string]interface{}); ok {
			prevHourCount = int(toFloat64(total["value"]))
		}
	}
	if prevHourCount > 0 {
		stats.HighLastHourDelta = ((currentHourCount - prevHourCount) * 100) / prevHourCount
	}
	// Jika prevHourCount=0 → delta tidak bisa dihitung, biarkan 0 (bukan hardcode 100)

	// ── Derived totals dari data nyata OpenSearch ──
	stats.ActiveThreats = totalAll
	stats.CriticalThreats = stats.CriticalCount

	// Field-field berikut TIDAK diisi karena tidak ada data sumber yang valid di mapping:
	//   UnderInvestigation → tidak ada field status/disposition di mapping engine2
	//   InvestigationNew   → tidak ada field yang merepresentasikan ini secara akurat
	//   MitigatedToday     → alert.action tidak ada di mapping engine2
	//   MitigationRate     → bergantung pada MitigatedToday yang tidak tersedia
	// Semua default ke zero-value (int=0, float64=0) dari struct initialization.

	return stats, nil
}

// ─── GetThreatFeed ───────────────────────────────────────────────────────────

func (r *ActiveThreatsRepositoryImpl) GetThreatFeed(ctx context.Context, filters model.ThreatFilters, limit int) ([]model.ThreatFeedEntry, error) {
	mustClauses := []interface{}{
		map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-24h",
					"lte": "now",
				},
			},
		},
		// Filter hanya alert (event.kind=alert), bukan flow biasa — selaras dengan overview
		map[string]interface{}{
			"term": map[string]interface{}{"event.kind": "alert"},
		},
		map[string]interface{}{
			"exists": map[string]interface{}{"field": "event.severity"}, // ✓ ada di mapping engine2
		},
		// Hanya tampilkan baris yang ada source.ip — hindari baris kosong di UI
		map[string]interface{}{
			"exists": map[string]interface{}{"field": "source.ip"},
		},
	}

	// Mapping severity selaras dengan overview:
	//   event.severity=1 → Critical, =2 → High, =3 → Medium
	if filters.Severity != "" && filters.Severity != "all" {
		severityMap := map[string][]int{
			"critical": {1},
			"high":     {2},
			"medium":   {3},
			"low":      {3, 4},
		}
		if sevInts, ok := severityMap[filters.Severity]; ok {
			if len(sevInts) == 1 {
				mustClauses = append(mustClauses, map[string]interface{}{
					"term": map[string]interface{}{"event.severity": sevInts[0]},
				})
			} else {
				mustClauses = append(mustClauses, map[string]interface{}{
					"terms": map[string]interface{}{"event.severity": sevInts},
				})
			}
		}
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": mustClauses,
			},
		},
		// Minta hanya field yang tersedia di mapping engine2
		"_source": []string{
			"@timestamp",
			"event.severity",     // ✓ ada di mapping engine2 (pengganti alert.severity)
			"event.kind",
			"rule.category",      // ✓ ada di mapping engine2 (pengganti alert.category)
			"rule.name",          // ✓ ada di mapping engine2 (pengganti alert.signature)
			"source.ip",
			"source.port",
			"destination.ip",
			"destination.port",
			"network.protocol",
		},
		"size": limit,
		"sort": []interface{}{
			map[string]interface{}{
				"@timestamp": map[string]interface{}{"order": "desc"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}

	hitsWrapper, ok := result["hits"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response: missing hits wrapper")
	}
	rawHits, _ := hitsWrapper["hits"].([]interface{})
	entries := make([]model.ThreatFeedEntry, 0, len(rawHits))

	for _, hit := range rawHits {
		h, ok := hit.(map[string]interface{})
		if !ok {
			continue
		}
		src, ok := h["_source"].(map[string]interface{})
		if !ok {
			continue
		}

		ts, _ := time.Parse(time.RFC3339, getStr(src, "@timestamp"))

		// ── Severity mapping selaras dengan overview ──
		// event.severity: 1=Critical, 2=High, 3=Medium, else=Low
		severity := model.ThreatSeverityLow
		switch getInt(src, "event", "severity") {
		case 1:
			severity = model.ThreatSeverityCritical // selaras overview critical_incidents (sev=1)
		case 2:
			severity = model.ThreatSeverityHigh     // selaras overview high_incidents (sev=2)
		case 3:
			severity = model.ThreatSeverityMedium   // selaras overview medium_incidents (sev=3)
		}

		// ── Source IP — getNestedStr untuk traverse map bertingkat ──
		sourceIP := getNestedStr(src, "source", "ip")

		// ── Target: destination.ip, fallback ke destination.port jika kosong ──
		targetIP := getNestedStr(src, "destination", "ip")
		if targetIP == "" {
			dstPort := getInt(src, "destination", "port")
			proto := getNestedStr(src, "network", "protocol")
			if dstPort > 0 {
				if proto != "" {
					targetIP = fmt.Sprintf("%s/%d", proto, dstPort)
				} else {
					targetIP = fmt.Sprintf("port:%d", dstPort)
				}
			}
		}

		// ── Status: alert.action tidak ada di mapping engine2 ──
		// Default active; status lain (blocked, investigating) di-set dari layer lain
		// atau oleh proses SOC, bukan dari data raw Suricata engine2.
		status := model.ThreatStatusActive

		docID, _ := h["_id"].(string)
		entry := model.ThreatFeedEntry{
			ID:          docID,
			Timestamp:   ts,
			ThreatType:  firstNonEmpty(getNestedStr(src, "rule", "category"), getNestedStr(src, "event", "category")),
			Description: getNestedStr(src, "rule", "name"), // ✓ rule.name ada di mapping engine2
			Severity:    severity,
			SourceIP:    sourceIP,
			Target:      targetIP,
			Status:      status,
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

// ─── GetTopThreatActors ──────────────────────────────────────────────────────

func (r *ActiveThreatsRepositoryImpl) GetTopThreatActors(ctx context.Context, limit int) ([]model.ThreatActor, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-24h",
								"lte": "now",
							},
						},
					},
					{"term": map[string]interface{}{"event.kind": "alert"}},  // hanya alert
					{"exists": map[string]interface{}{"field": "event.severity"}}, // ✓ ada di mapping engine2
					{"exists": map[string]interface{}{"field": "source.ip"}},
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"top_sources": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip",
					"size":  limit,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"country": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_name",
							"size":  1,
						},
					},
					"country_code": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_iso_code",
							"size":  1,
						},
					},
					// Ambil severity numerik terendah = severity tertinggi secara risiko
					// event.severity: 1=Critical (terendah numerik = risiko tertinggi)
					"min_severity": map[string]interface{}{
						"min": map[string]interface{}{
							"field": "event.severity", // ✓ ada di mapping engine2
						},
					},
					"total_attacks": map[string]interface{}{
						"value_count": map[string]interface{}{
							"field": "event.severity", // ✓ ada di mapping engine2
						},
					},
				},
			},
			"max_count": map[string]interface{}{
				"max_bucket": map[string]interface{}{
					"buckets_path": "top_sources._count",
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return []model.ThreatActor{}, nil
	}
	topSources, ok := aggs["top_sources"].(map[string]interface{})
	if !ok {
		return []model.ThreatActor{}, nil
	}
	buckets, ok := topSources["buckets"].([]interface{})
	if !ok {
		return []model.ThreatActor{}, nil
	}

	// Ambil max attacks untuk normalisasi score (0-100) yang proporsional
	maxAttacks := 1
	if maxBucket, ok := aggs["max_count"].(map[string]interface{}); ok {
		if v := int(toFloat64(maxBucket["value"])); v > 0 {
			maxAttacks = v
		}
	}

	actors := make([]model.ThreatActor, 0, len(buckets))
	for i, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}

		attacks := int(toFloat64(bucket["doc_count"]))
		ip, _ := bucket["key"].(string)
		country := extractFirstBucketKey(bucket, "country")
		countryCode := extractFirstBucketKey(bucket, "country_code")

		// min_severity = severity numerik terendah = severity tertinggi secara risiko
		minSev := 4 // default informational
		if ms, ok := bucket["min_severity"].(map[string]interface{}); ok {
			if v := int(toFloat64(ms["value"])); v > 0 {
				minSev = v
			}
		}

		// ── Threat Score: normalisasi proporsional 0-100 ──
		// Base score dari volume attacks relatif terhadap IP paling aktif (0-70 poin)
		// Severity bonus selaras dengan overview: sev-1=Critical=+30, sev-2=High=+15, sev-3=+5
		baseScore := (attacks * 70) / maxAttacks
		sevBonus := map[int]int{1: 30, 2: 15, 3: 5}[minSev] // event.severity: 1=Critical, 2=High, 3=Medium
		score := baseScore + sevBonus
		if score > 100 {
			score = 100
		}

		// Status: tidak ada field status/disposition di mapping engine2.
		// Tidak diisi (zero-value = "") daripada heuristik berdasarkan threshold sembarang.

		actors = append(actors, model.ThreatActor{
			Rank:        i + 1,
			IPAddress:   ip,
			Country:     country,
			CountryCode: countryCode,
			Attacks:     attacks,
			ThreatScore: score,
			Status:      "", // tidak ada data sumber yang valid di mapping
		})
	}

	return actors, nil
}

// ─── GetAttackVectors ────────────────────────────────────────────────────────

func (r *ActiveThreatsRepositoryImpl) GetAttackVectors(ctx context.Context) ([]model.AttackVector, error) {
	now := time.Now()

	makeQuery := func(gte, lte time.Time) map[string]interface{} {
		return map[string]interface{}{
			"query": map[string]interface{}{
				"bool": map[string]interface{}{
					"filter": []map[string]interface{}{
						{
							"range": map[string]interface{}{
								"@timestamp": map[string]interface{}{
									"gte": gte.Format(time.RFC3339),
									"lte": lte.Format(time.RFC3339),
								},
							},
						},
						{"term": map[string]interface{}{"event.kind": "alert"}},
						{"exists": map[string]interface{}{"field": "rule.category"}}, // ✓ ada di mapping engine2
					},
				},
			},
			"size": 0,
			"aggs": map[string]interface{}{
				"attack_types": map[string]interface{}{
					"terms": map[string]interface{}{
						"field": "rule.category", // ✓ ada di mapping engine2 (pengganti alert.category)
						"size":  10,
					},
				},
			},
		}
	}

	resCurrent, err := r.executeQuery(ctx, makeQuery(now.Add(-24*time.Hour), now), "ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}
	resPrevious, err := r.executeQuery(ctx, makeQuery(now.Add(-48*time.Hour), now.Add(-24*time.Hour)), "ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}

	prevMap := map[string]int{}
	if aggs, ok := resPrevious["aggregations"].(map[string]interface{}); ok {
		if at, ok := aggs["attack_types"].(map[string]interface{}); ok {
			if buckets, ok := at["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					if bucket, ok := b.(map[string]interface{}); ok {
						if key, ok := bucket["key"].(string); ok {
							prevMap[key] = int(toFloat64(bucket["doc_count"]))
						}
					}
				}
			}
		}
	}

	aggs, ok := resCurrent["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no aggregations in GetAttackVectors response")
	}
	at, ok := aggs["attack_types"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no attack_types agg in GetAttackVectors response")
	}
	curBuckets, ok := at["buckets"].([]interface{})
	if !ok {
		return []model.AttackVector{}, nil
	}

	// ── Persentase: gunakan sum(bucket counts) bukan hits.total ──
	// Alasan: hits.total = total dokumen yang match query (bisa lebih besar dari
	// sum(buckets) jika ada "sum_other_doc_count"). Menggunakan sum(buckets) membuat
	// persentase menjadi "dari kategori yang ditampilkan" = lebih akurat untuk UI.
	bucketTotal := 0
	for _, b := range curBuckets {
		if bucket, ok := b.(map[string]interface{}); ok {
			bucketTotal += int(toFloat64(bucket["doc_count"]))
		}
	}

	vectors := make([]model.AttackVector, 0, len(curBuckets))
	for _, b := range curBuckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		count := int(toFloat64(bucket["doc_count"]))
		key, _ := bucket["key"].(string)

		// ── TrendDelta: % perubahan vs window 24-48h ──
		prevCount := prevMap[key]
		trendDelta := 0
		if prevCount > 0 {
			trendDelta = ((count - prevCount) * 100) / prevCount
		} else if count > 0 {
			trendDelta = 100 // attack type baru, naik 100%
		}

		pct := 0.0
		if bucketTotal > 0 {
			pct = float64(count) / float64(bucketTotal) * 100
		}

		vectors = append(vectors, model.AttackVector{
			AttackType: key,
			Count:      count,
			Percentage: pct,
			TrendDelta: trendDelta,
		})
	}

	sort.Slice(vectors, func(i, j int) bool {
		return vectors[i].Count > vectors[j].Count
	})

	return vectors, nil
}

// ─── GetThreatTypeDistribution ───────────────────────────────────────────────

func (r *ActiveThreatsRepositoryImpl) GetThreatTypeDistribution(ctx context.Context) ([]model.ThreatTypeDistribution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-24h",
								"lte": "now",
							},
						},
					},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"exists": map[string]interface{}{"field": "rule.category"}}, // ✓ ada di mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"threat_types": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "rule.category", // ✓ ada di mapping engine2 (pengganti alert.category)
					"size":  8,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no aggregations in GetThreatTypeDistribution response")
	}
	tt, ok := aggs["threat_types"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no threat_types agg in GetThreatTypeDistribution response")
	}
	buckets, ok := tt["buckets"].([]interface{})
	if !ok {
		return []model.ThreatTypeDistribution{}, nil
	}

	dist := make([]model.ThreatTypeDistribution, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := bucket["key"].(string)
		dist = append(dist, model.ThreatTypeDistribution{
			Label: key,
			Value: int(toFloat64(bucket["doc_count"])),
		})
	}
	return dist, nil
}

// ─── GetSourceTimeline ───────────────────────────────────────────────────────
// FIX: event.module tidak ada di mapping (dynamic:false).
// Query langsung ke index masing-masing — pemisahan sudah dilakukan oleh index pattern.

func (r *ActiveThreatsRepositoryImpl) GetSourceTimeline(ctx context.Context, hours int) ([]model.SourceTimelinePoint, error) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.UTC
	}

	makeQuery := func() map[string]interface{} {
		return map[string]interface{}{
			"query": map[string]interface{}{
				"range": map[string]interface{}{
					"@timestamp": map[string]interface{}{
						"gte": fmt.Sprintf("now-%dh", hours),
						"lte": "now",
					},
				},
			},
			"size": 0,
			"aggs": map[string]interface{}{
				"timeline": map[string]interface{}{
					"date_histogram": map[string]interface{}{
						"field":             "@timestamp",
						"calendar_interval": "1h", // ganti dari "interval" yang deprecated
						"time_zone":         "Asia/Jakarta",
						"min_doc_count":     0, // tampilkan juga bucket kosong untuk grafik rata
					},
				},
			},
		}
	}

	resZeek, err := r.executeQuery(ctx, makeQuery(), "ndr-s1-engine1-*")
	if err != nil {
		return nil, err
	}
	resSuricata, err := r.executeQuery(ctx, makeQuery(), "ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}

	zeekMap := extractTimelineBuckets(resZeek)
	suricataMap := extractTimelineBuckets(resSuricata)

	allKeys := map[int64]bool{}
	for k := range zeekMap {
		allKeys[k] = true
	}
	for k := range suricataMap {
		allKeys[k] = true
	}

	timeline := make([]model.SourceTimelinePoint, 0, len(allKeys))
	for k := range allKeys {
		timeline = append(timeline, model.SourceTimelinePoint{
			Timestamp: time.UnixMilli(k).In(loc),
			Zeek:      zeekMap[k],
			Suricata:  suricataMap[k],
		})
	}

	sort.Slice(timeline, func(i, j int) bool {
		return timeline[i].Timestamp.Before(timeline[j].Timestamp)
	})

	return timeline, nil
}

// ─── GetSeverityDistribution ─────────────────────────────────────────────────

func (r *ActiveThreatsRepositoryImpl) GetSeverityDistribution(ctx context.Context) ([]model.SeverityDistribution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-24h",
								"lte": "now",
							},
						},
					},
					{"term": map[string]interface{}{"event.kind": "alert"}},
					{"exists": map[string]interface{}{"field": "event.severity"}}, // ✓ ada di mapping engine2
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"severities": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "event.severity", // ✓ ada di mapping engine2
					"size":  10,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no aggregations in GetSeverityDistribution response")
	}
	sev, ok := aggs["severities"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no severities agg in GetSeverityDistribution response")
	}
	buckets, ok := sev["buckets"].([]interface{})
	if !ok {
		return []model.SeverityDistribution{}, nil
	}

	// Mapping severity selaras dengan overview:
	//   event.severity=1 → Critical (overview: critical_incidents)
	//   event.severity=2 → High     (overview: high_incidents)
	//   event.severity=3 → Medium   (overview: medium_incidents)
	//   event.severity≥4 → Low
	countMap := map[model.ThreatSeverity]int{}
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		count := int(toFloat64(bucket["doc_count"]))
		var label model.ThreatSeverity
		switch int(toFloat64(bucket["key"])) {
		case 1:
			label = model.ThreatSeverityCritical // selaras overview critical_incidents
		case 2:
			label = model.ThreatSeverityHigh     // selaras overview high_incidents
		case 3:
			label = model.ThreatSeverityMedium   // selaras overview medium_incidents
		default:
			label = model.ThreatSeverityLow
		}
		countMap[label] += count
	}

	// Kembalikan dalam urutan Critical → High → Medium → Low untuk konsistensi UI
	order := []model.ThreatSeverity{
		model.ThreatSeverityCritical,
		model.ThreatSeverityHigh,
		model.ThreatSeverityMedium,
		model.ThreatSeverityLow,
	}
	dist := make([]model.SeverityDistribution, 0, 3)
	for _, sev := range order {
		if count, ok := countMap[sev]; ok && count > 0 {
			dist = append(dist, model.SeverityDistribution{
				Severity: sev,
				Count:    count,
			})
		}
	}
	return dist, nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func (r *ActiveThreatsRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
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

// getNestedStr melakukan traversal nested map menggunakan key terpisah (bukan dot-notation).
// OpenSearch decode _source sebagai {"source": {"ip": "x.x.x.x"}} — bukan flat map.
// Contoh: getNestedStr(src, "source", "ip") → src["source"]["ip"]
func getNestedStr(src map[string]interface{}, keys ...string) string {
	current := src
	for i, k := range keys {
		val, exists := current[k]
		if !exists {
			return ""
		}
		if i == len(keys)-1 {
			switch v := val.(type) {
			case string:
				return v
			case fmt.Stringer:
				return v.String()
			default:
				if val == nil {
					return ""
				}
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

// getStr mengambil nilai string dari field flat (tidak nested) di src.
func getStr(src map[string]interface{}, field string) string {
	val, exists := src[field]
	if !exists || val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}

// getInt mengambil integer dari nested path di src.
// Contoh: getInt(src, "alert", "severity")
func getInt(src map[string]interface{}, keys ...string) int {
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

// toFloat64 mengkonversi tipe numerik umum ke float64 dengan aman.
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

// firstNonEmpty mengembalikan string pertama yang tidak kosong dari argumen.
func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// extractFirstBucketKey mengambil string key pertama dari sub-aggregation terms.
func extractFirstBucketKey(bucket map[string]interface{}, aggName string) string {
	agg, ok := bucket[aggName].(map[string]interface{})
	if !ok {
		return ""
	}
	buckets, ok := agg["buckets"].([]interface{})
	if !ok || len(buckets) == 0 {
		return ""
	}
	first, ok := buckets[0].(map[string]interface{})
	if !ok {
		return ""
	}
	s, _ := first["key"].(string)
	return s
}

// extractFirstBucketInt mengambil integer key pertama dari sub-aggregation terms.
func extractFirstBucketInt(bucket map[string]interface{}, aggName string) int {
	agg, ok := bucket[aggName].(map[string]interface{})
	if !ok {
		return 0
	}
	buckets, ok := agg["buckets"].([]interface{})
	if !ok || len(buckets) == 0 {
		return 0
	}
	first, ok := buckets[0].(map[string]interface{})
	if !ok {
		return 0
	}
	return int(toFloat64(first["key"]))
}

// extractTimelineBuckets mengkonversi date_histogram buckets ke map[ms_epoch]count.
func extractTimelineBuckets(result map[string]interface{}) map[int64]int {
	m := map[int64]int{}
	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return m
	}
	tl, ok := aggs["timeline"].(map[string]interface{})
	if !ok {
		return m
	}
	buckets, ok := tl["buckets"].([]interface{})
	if !ok {
		return m
	}
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		key := int64(toFloat64(bucket["key"]))
		m[key] = int(toFloat64(bucket["doc_count"]))
	}
	return m
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
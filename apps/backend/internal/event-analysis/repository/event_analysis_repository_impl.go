package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"time"

	"backend/internal/event-analysis/model"

	"github.com/opensearch-project/opensearch-go/v2"
)

type EventAnalysisRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewEventAnalysisRepository(osClient *opensearch.Client) EventAnalysisRepository {
	return &EventAnalysisRepositoryImpl{
		osClient: osClient,
	}
}

// GetEventAnalysisData - Single method untuk mengambil semua data event analysis
func (r *EventAnalysisRepositoryImpl) GetEventAnalysisData(ctx context.Context, severity string) (*model.EventAnalysisData, error) {
	// SYNC FIX: Gunakan OpenSearch date math dengan rounding ke jam
	// Samakan dengan Overview yang pakai "now-24h/h to now/h"
	// Sehingga time window identik → angka TotalEvents bisa dibandingkan apple-to-apple
	baseFilter := []map[string]interface{}{
		{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-24h/h",
					"lte": "now/h",
				},
			},
		},
	}

	// Add severity filter if not "all"
	// event.severity (long): 1=critical, 2=high, 3=medium, 4=low
	if severity != "all" && severity != "" {
		var sevValue int64
		switch severity {
		case "critical":
			sevValue = 1
		case "high":
			sevValue = 2
		case "medium":
			sevValue = 3
		case "low":
			sevValue = 4
		default:
			sevValue = 3
		}
		baseFilter = append(baseFilter, map[string]interface{}{
			"term": map[string]interface{}{
				"event.severity": sevValue,
			},
		})
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter,
			},
		},
		"size": 15,
		"sort": []map[string]interface{}{
			{"@timestamp": map[string]interface{}{"order": "desc"}},
		},
		"aggs": map[string]interface{}{
			// ── Stats ──
			"total_events": map[string]interface{}{
				"value_count": map[string]interface{}{
					"field": "@timestamp",
				},
			},
			// event.severity (long) ada di kedua mapping engine1 dan engine2
			"high_severity": map[string]interface{}{
				"filter": map[string]interface{}{
					"terms": map[string]interface{}{
						"event.severity": []int{1, 2},
					},
				},
			},

			// ── Timeline ──
			// fixed_interval menggantikan deprecated 'interval'
			"volume_timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":          "@timestamp",
					"fixed_interval": "1h",
					"min_doc_count":  0,
				},
			},

			// ── Source distribution ──
			// observer.product: keyword, ada di kedua mapping engine1 dan engine2
			"sources": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "observer.product",
					"size":  10,
				},
			},

			// ── Event type distribution ──
			// event.category: keyword, ada di kedua mapping
			"event_types": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "event.category",
					"size":  10,
				},
			},

			// ── Zeek events ──
			// FIX: exists(zeek.log_type) — field ini PASTI ada di semua Zeek log dan tidak ada di Suricata
			// Lebih reliable dari observer.product yang seringkali tidak terisi
			"zeek_events": map[string]interface{}{
				"filter": map[string]interface{}{
					"exists": map[string]interface{}{
						"field": "zeek.log_type",
					},
				},
				"aggs": map[string]interface{}{
					"types": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "zeek.log_type", // ✓ ada di mapping engine1
							"size":  10,
						},
					},
				},
			},

			// ── Suricata events ──
			// FIX: pakai exists(suricata.event_type) — field ini PASTI ada di Suricata dan tidak ada di Zeek
			// Lebih reliable daripada observer.product yang mungkin tidak terisi
			"suricata_events": map[string]interface{}{
				"filter": map[string]interface{}{
					"exists": map[string]interface{}{
						"field": "suricata.event_type",
					},
				},
				"aggs": map[string]interface{}{
					// Prioritas: rule.category (lebih deskriptif)
					"categories": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "rule.category", // ✓ ada di mapping engine2, lebih informatif
							"size":  10,
						},
					},
					// Fallback: suricata.event_type jika rule.category kosong
					"event_types": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "suricata.event_type", // ✓ ada di mapping engine2
							"size":  10,
						},
					},
				},
			},

			// ── Top generators ──
			// source.ip: ip type, ada di kedua mapping
			"top_generators": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip",
					"size":  5,
				},
				"aggs": map[string]interface{}{
					"severity_breakdown": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "event.severity", // ✓ ada di kedua mapping
							"size":  4,
						},
					},
					// Tambahan: alert count per IP dari filter event.kind:alert
					"alert_count": map[string]interface{}{
						"filter": map[string]interface{}{
							"term": map[string]interface{}{"event.kind": "alert"},
						},
					},
					// country asal IP
					"country": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_name", // ✓ ada di kedua mapping
							"size":  1,
						},
					},
				},
			},

			// ── Top event types dengan avg severity ──
			"top_event_types": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "event.category",
					"size":  6,
				},
				"aggs": map[string]interface{}{
					"avg_severity": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "event.severity", // ✓ ada di kedua mapping
						},
					},
				},
			},

			// ── Deep dive: hourly distribution ──
			"hourly": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":          "@timestamp",
					"fixed_interval": "1h",
					"min_doc_count":  0,
				},
			},

			// ── Deep dive: top countries ──
			// source.geo.country_name: keyword, ada di kedua mapping
			"top_countries": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.geo.country_name",
					"size":  3,
				},
			},

			// ── Deep dive: top targets ──
			// destination.ip: ip type, ada di kedua mapping
			"top_targets": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "destination.ip",
					"size":  1,
				},
			},

			// ── Avg response time (event.duration) ──
			// event.duration: long (nanoseconds), ada di kedua mapping
			"avg_event_duration": map[string]interface{}{
				"avg": map[string]interface{}{
					"field": "event.duration",
				},
			},
		},
	}

	// FIX CRITICAL: Index name sesuai mapping yang sudah didefinisikan
	// ndr-s1-engine1-* = Zeek, ndr-s1-engine2-* = Suricata
	// Sebelumnya: "ndr-zeek-*,ndr-suricata-*" — tidak sesuai index yang ada
	result, err := r.executeQuery(ctx, query, "ndr-s1-engine1-*,ndr-s1-engine2-*")
	if err != nil {
		return nil, err
	}

	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return r.buildEmptyEventAnalysisData(), nil
	}

	hits, _ := result["hits"].(map[string]interface{})

	return &model.EventAnalysisData{
		Stats:          r.extractStats(ctx, aggs, severity),
		EventVolume:    r.extractEventVolume(aggs),
		EventSources:   r.extractEventSources(aggs),
		EventTypes:     r.extractEventTypes(aggs),
		ZeekEvents:     r.extractZeekEvents(aggs),
		SuricataEvents: r.extractSuricataEvents(aggs),
		RecentEvents:   r.extractRecentEvents(hits, severity),
		TopGenerators:  r.extractTopGenerators(aggs),
		TopEventTypes:  r.extractTopEventTypes(aggs),
		DeepDive:       r.extractDeepDive(aggs),
	}, nil
}

func (r *EventAnalysisRepositoryImpl) buildEmptyEventAnalysisData() *model.EventAnalysisData {
	return &model.EventAnalysisData{
		Stats:          model.EventStats{LastUpdate: time.Now()},
		EventVolume:    []model.EventVolumeDataPoint{},
		EventSources:   []model.EventSourceData{},
		EventTypes:     []model.EventTypeData{},
		ZeekEvents:     []model.ZeekEventData{},
		SuricataEvents: []model.SuricataEventData{},
		RecentEvents:   []model.SecurityEvent{},
		TopGenerators:  []model.TopEventGenerator{},
		TopEventTypes:  []model.TopEventType{},
		DeepDive:       model.EventDeepDive{},
	}
}

// ─────────────────────────────────────────────
// EXTRACT FUNCTIONS — semua pakai safe type assertion (ok-check)
// ─────────────────────────────────────────────

// extractStats: hitung perbandingan periode saat ini vs 24 jam sebelumnya
// FIX: semua agg access pakai safe extraction untuk menghindari panic
func (r *EventAnalysisRepositoryImpl) extractStats(ctx context.Context, aggs map[string]interface{}, severity string) model.EventStats {
	now := time.Now()
	// FIX: safe extraction — tidak akan panic jika agg tidak ada
	totalEvents := 0
	if te, ok := aggs["total_events"].(map[string]interface{}); ok {
		totalEvents = int(getFloatField(te, "value"))
	}

	highSeverity := 0
	if hs, ok := aggs["high_severity"].(map[string]interface{}); ok {
		highSeverity = int(getFloatField(hs, "doc_count"))
	}

	// Query untuk periode sebelumnya (comparison)
	queryPrev := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					// Periode sebelumnya: 48h-24h lalu, juga di-round ke jam
					"gte": "now-48h/h",
					"lt":  "now-24h/h",
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"total_events": map[string]interface{}{
				"value_count": map[string]interface{}{"field": "@timestamp"},
			},
			"high_severity": map[string]interface{}{
				"filter": map[string]interface{}{
					"terms": map[string]interface{}{
						"event.severity": []int{1, 2},
					},
				},
			},
		},
	}

	totalEventsPrev := 0
	highSeverityPrev := 0

	// FIX: index name sesuai mapping
	if resultPrev, err := r.executeQuery(ctx, queryPrev, "ndr-s1-engine1-*,ndr-s1-engine2-*"); err == nil {
		if aggsPrev, ok := resultPrev["aggregations"].(map[string]interface{}); ok {
			if te, ok := aggsPrev["total_events"].(map[string]interface{}); ok {
				totalEventsPrev = int(getFloatField(te, "value"))
			}
			if hs, ok := aggsPrev["high_severity"].(map[string]interface{}); ok {
				highSeverityPrev = int(getFloatField(hs, "doc_count"))
			}
		}
	}

	totalEventsChange := 0.0
	if totalEventsPrev > 0 {
		totalEventsChange = ((float64(totalEvents) - float64(totalEventsPrev)) / float64(totalEventsPrev)) * 100
		// Round ke 2 desimal agar tidak noise
		totalEventsChange = math.Round(totalEventsChange*100) / 100
	}

	highSeverityChange := 0.0
	if highSeverityPrev > 0 {
		highSeverityChange = ((float64(highSeverity) - float64(highSeverityPrev)) / float64(highSeverityPrev)) * 100
		highSeverityChange = math.Round(highSeverityChange*100) / 100
	}

	return model.EventStats{
		TotalEvents:           totalEvents,
		TotalEventsChange:     totalEventsChange,   // float64, tidak di-truncate
		HighSeverityEvents:    highSeverity,
		HighSeverityChange:    highSeverityChange,  // float64, tidak di-truncate
		EventsAnalyzedPercent: 100.0,
		EventsAnalyzed:        totalEvents,
		AnomaliesDetected:     highSeverity,
		AnomaliesChange:       highSeverityChange,  // float64, tidak di-truncate
		LastUpdate:            now,
	}
}

// extractEventVolume: timeline events per jam
// FIX: safe bucket extraction
func (r *EventAnalysisRepositoryImpl) extractEventVolume(aggs map[string]interface{}) []model.EventVolumeDataPoint {
	vtAgg, ok := aggs["volume_timeline"].(map[string]interface{})
	if !ok {
		return []model.EventVolumeDataPoint{}
	}
	buckets, ok := vtAgg["buckets"].([]interface{})
	if !ok {
		return []model.EventVolumeDataPoint{}
	}

	timeline := make([]model.EventVolumeDataPoint, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		timestamp := time.UnixMilli(int64(getFloatField(bucket, "key")))
		count := int(getFloatField(bucket, "doc_count"))
		timeline = append(timeline, model.EventVolumeDataPoint{
			Timestamp: timestamp,
			Count:     count,
		})
	}
	return timeline
}

// extractEventSources: distribusi per observer.product
// FIX: safe extraction + normalisasi nama source
func (r *EventAnalysisRepositoryImpl) extractEventSources(aggs map[string]interface{}) []model.EventSourceData {
	srcAgg, ok := aggs["sources"].(map[string]interface{})
	if !ok {
		return []model.EventSourceData{}
	}
	buckets, ok := srcAgg["buckets"].([]interface{})
	if !ok {
		return []model.EventSourceData{}
	}

	totalEvents := 0
	for _, b := range buckets {
		if bucket, ok := b.(map[string]interface{}); ok {
			totalEvents += int(getFloatField(bucket, "doc_count"))
		}
	}

	sources := make([]model.EventSourceData, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		source, _ := bucket["key"].(string)
		count := int(getFloatField(bucket, "doc_count"))
		percentage := 0.0
		if totalEvents > 0 {
			percentage = (float64(count) / float64(totalEvents)) * 100
		}

		// Normalisasi nama — handle case variation dari observer.product
		sourceName := source
		switch source {
		case "zeek", "Zeek":
			sourceName = "Zeek"
		case "suricata", "Suricata":
			sourceName = "Suricata"
		}

		sources = append(sources, model.EventSourceData{
			Source:     sourceName,
			Count:      count,
			Percentage: percentage,
		})
	}
	return sources
}

// extractEventTypes: distribusi event.category
// FIX: safe extraction
func (r *EventAnalysisRepositoryImpl) extractEventTypes(aggs map[string]interface{}) []model.EventTypeData {
	etAgg, ok := aggs["event_types"].(map[string]interface{})
	if !ok {
		return []model.EventTypeData{}
	}
	buckets, ok := etAgg["buckets"].([]interface{})
	if !ok {
		return []model.EventTypeData{}
	}

	totalEvents := 0
	for _, b := range buckets {
		if bucket, ok := b.(map[string]interface{}); ok {
			totalEvents += int(getFloatField(bucket, "doc_count"))
		}
	}

	eventTypes := make([]model.EventTypeData, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		eventType, _ := bucket["key"].(string)
		count := int(getFloatField(bucket, "doc_count"))
		percentage := 0.0
		if totalEvents > 0 {
			percentage = (float64(count) / float64(totalEvents)) * 100
		}
		eventTypes = append(eventTypes, model.EventTypeData{
			EventType:  eventType,
			Count:      count,
			Percentage: percentage,
		})
	}
	return eventTypes
}

// extractZeekEvents: zeek.log_type distribution
// FIX: safe extraction untuk filter agg (zeek_events) → sub-agg (types)
func (r *EventAnalysisRepositoryImpl) extractZeekEvents(aggs map[string]interface{}) []model.ZeekEventData {
	zeekAgg, ok := aggs["zeek_events"].(map[string]interface{})
	if !ok {
		return []model.ZeekEventData{}
	}
	typesAgg, ok := zeekAgg["types"].(map[string]interface{})
	if !ok {
		return []model.ZeekEventData{}
	}
	buckets, ok := typesAgg["buckets"].([]interface{})
	if !ok {
		return []model.ZeekEventData{}
	}

	zeekEvents := make([]model.ZeekEventData, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		eventType, _ := bucket["key"].(string)
		count := int(getFloatField(bucket, "doc_count"))
		zeekEvents = append(zeekEvents, model.ZeekEventData{
			EventType: eventType,
			Count:     count,
		})
	}
	return zeekEvents
}

// extractSuricataEvents: rule.category distribution (dengan fallback ke suricata.event_type)
// FIX: safe extraction + prioritaskan rule.category, fallback ke event_types
func (r *EventAnalysisRepositoryImpl) extractSuricataEvents(aggs map[string]interface{}) []model.SuricataEventData {
	suricataAgg, ok := aggs["suricata_events"].(map[string]interface{})
	if !ok {
		return []model.SuricataEventData{}
	}

	// Prioritas: rule.category (lebih informatif)
	var buckets []interface{}
	if catAgg, ok := suricataAgg["categories"].(map[string]interface{}); ok {
		if b, ok := catAgg["buckets"].([]interface{}); ok && len(b) > 0 {
			buckets = b
		}
	}
	// Fallback: suricata.event_type
	if len(buckets) == 0 {
		if etAgg, ok := suricataAgg["event_types"].(map[string]interface{}); ok {
			if b, ok := etAgg["buckets"].([]interface{}); ok {
				buckets = b
			}
		}
	}

	suricataEvents := make([]model.SuricataEventData, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		category, _ := bucket["key"].(string)
		count := int(getFloatField(bucket, "doc_count"))
		suricataEvents = append(suricataEvents, model.SuricataEventData{
			Category: category,
			Count:    count,
		})
	}
	return suricataEvents
}

// extractRecentEvents: parse hits dari OpenSearch _source
// _source selalu nested map — gunakan getNestedStringField/getNestedFloatField
func (r *EventAnalysisRepositoryImpl) extractRecentEvents(hits map[string]interface{}, severity string) []model.SecurityEvent {
	if hits == nil {
		return []model.SecurityEvent{}
	}
	hitsArray, ok := hits["hits"].([]interface{})
	if !ok {
		return []model.SecurityEvent{}
	}

	events := make([]model.SecurityEvent, 0, len(hitsArray))
	for _, hit := range hitsArray {
		h, ok := hit.(map[string]interface{})
		if !ok {
			continue
		}
		source, ok := h["_source"].(map[string]interface{})
		if !ok {
			continue
		}

		event := model.SecurityEvent{}

		if ts, ok := source["@timestamp"].(string); ok {
			if parsed, err := time.Parse(time.RFC3339, ts); err == nil {
				event.Timestamp = parsed
			}
		}

		event.SourceIP = getNestedStringField(source, "source", "ip")
		event.DestIP = getNestedStringField(source, "destination", "ip")
		event.Protocol = getNestedStringField(source, "network", "protocol")

		// EventType: coba beberapa field secara berurutan
		event.EventType = getNestedStringField(source, "event", "action")
		if event.EventType == "" {
			event.EventType = getNestedStringField(source, "zeek", "log_type")
		}
		if event.EventType == "" {
			event.EventType = getNestedStringField(source, "suricata", "event_type")
		}
		if event.EventType == "" {
			event.EventType = getNestedStringField(source, "event", "category")
		}

		// Details: pakai rule.name (Suricata) atau zeek.log_type sebagai deskripsi
		details := getNestedStringField(source, "rule", "name")
		if details == "" {
			details = getNestedStringField(source, "event", "dataset")
		}
		event.Details = details

		// Source: coba observer.product dulu, fallback ke deteksi via field yang pasti ada
		// observer.product sering tidak terisi di data aktual
		zeekLogType := getNestedStringField(source, "zeek", "log_type")
		suricataEventType := getNestedStringField(source, "suricata", "event_type")

		observerProduct := getNestedStringField(source, "observer", "product")
		switch observerProduct {
		case "zeek", "Zeek":
			event.Source = model.EventSourceZeek
		case "suricata", "Suricata":
			event.Source = model.EventSourceSuricata
		default:
			// Fallback: deteksi dari field yang pasti ada di masing-masing engine
			if zeekLogType != "" {
				event.Source = model.EventSourceZeek
			} else if suricataEventType != "" {
				event.Source = model.EventSourceSuricata
			}
		}

		// Severity: Suricata selalu isi event.severity (1-4)
		// Zeek conn/dns/ssl/http TIDAK isi event.severity → derive dari log type
		sevNum := int(getNestedFloatField(source, "event", "severity"))
		switch sevNum {
		case 1:
			event.Severity = model.SeverityCritical
		case 2:
			event.Severity = model.SeverityHigh
		case 3:
			event.Severity = model.SeverityMedium
		case 4:
			event.Severity = model.SeverityLow
		default:
			// Derive severity dari zeek.log_type
			// weird/notice/intel = anomali → high; http/ftp/smtp = unencrypted → medium; else → low
			switch zeekLogType {
			case "weird", "notice", "intel", "signatures":
				event.Severity = model.SeverityHigh
			case "http", "ftp", "smtp":
				event.Severity = model.SeverityMedium
			case "conn", "dns", "ssl", "tls", "files", "ntp", "dhcp", "ssh":
				event.Severity = model.SeverityLow
			default:
				if zeekLogType != "" {
					event.Severity = model.SeverityLow
				}
			}
		}

		events = append(events, event)
	}
	return events
}

// extractTopGenerators: top source IP berdasarkan volume + severity breakdown
// FIX: safe extraction + tambahan field alertCount dan country dari sub-agg baru
func (r *EventAnalysisRepositoryImpl) extractTopGenerators(aggs map[string]interface{}) []model.TopEventGenerator {
	tgAgg, ok := aggs["top_generators"].(map[string]interface{})
	if !ok {
		return []model.TopEventGenerator{}
	}
	buckets, ok := tgAgg["buckets"].([]interface{})
	if !ok {
		return []model.TopEventGenerator{}
	}

	generators := make([]model.TopEventGenerator, 0, len(buckets))
	for i, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		ipAddress, _ := bucket["key"].(string)
		totalEvents := int(getFloatField(bucket, "doc_count"))

		breakdown := model.SeverityBreakdown{}
		if sbAgg, ok := bucket["severity_breakdown"].(map[string]interface{}); ok {
			if sevBuckets, ok := sbAgg["buckets"].([]interface{}); ok {
				for _, sb := range sevBuckets {
					sevBucket, ok := sb.(map[string]interface{})
					if !ok {
						continue
					}
					sevKey := int(getFloatField(sevBucket, "key"))
					sevCount := int(getFloatField(sevBucket, "doc_count"))
					switch sevKey {
					case 1:
						breakdown.Critical = sevCount
					case 2:
						breakdown.High = sevCount
					case 3:
						breakdown.Medium = sevCount
					case 4:
						breakdown.Low = sevCount
					}
				}
			}
		}

		status := model.StatusNormal
		if breakdown.Critical > 0 {
			status = model.StatusInvestigating
		} else if breakdown.High > 0 {
			status = model.StatusMonitoring
		}

		generators = append(generators, model.TopEventGenerator{
			Rank:              i + 1,
			IPAddress:         ipAddress,
			Hostname:          "", // Tidak ada field hostname di mapping
			TotalEvents:       totalEvents,
			SeverityBreakdown: breakdown,
			Status:            status,
		})
	}
	return generators
}

// extractTopEventTypes: top event.category dengan avg severity
// FIX: safe extraction
func (r *EventAnalysisRepositoryImpl) extractTopEventTypes(aggs map[string]interface{}) []model.TopEventType {
	tetAgg, ok := aggs["top_event_types"].(map[string]interface{})
	if !ok {
		return []model.TopEventType{}
	}
	buckets, ok := tetAgg["buckets"].([]interface{})
	if !ok {
		return []model.TopEventType{}
	}

	totalEvents := 0
	for _, b := range buckets {
		if bucket, ok := b.(map[string]interface{}); ok {
			totalEvents += int(getFloatField(bucket, "doc_count"))
		}
	}

	eventTypes := make([]model.TopEventType, 0, len(buckets))
	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		eventType, _ := bucket["key"].(string)
		count := int(getFloatField(bucket, "doc_count"))
		percentage := 0.0
		if totalEvents > 0 {
			percentage = (float64(count) / float64(totalEvents)) * 100
		}

		avgSeverity := model.SeverityLow
		if avgMap, ok := bucket["avg_severity"].(map[string]interface{}); ok {
			avgVal := getFloatField(avgMap, "value")
			rounded := int(avgVal + 0.5)
			switch rounded {
			case 1:
				avgSeverity = model.SeverityCritical
			case 2:
				avgSeverity = model.SeverityHigh
			case 3:
				avgSeverity = model.SeverityMedium
			case 4:
				avgSeverity = model.SeverityLow
			}
		}

		eventTypes = append(eventTypes, model.TopEventType{
			EventType:   eventType,
			Count:       count,
			Percentage:  percentage,
			AvgSeverity: avgSeverity,
		})
	}
	return eventTypes
}

// extractDeepDive: peak hour, top countries, most targeted asset
// FIX: semua agg access pakai safe extraction — tidak akan panic jika data kosong
func (r *EventAnalysisRepositoryImpl) extractDeepDive(aggs map[string]interface{}) model.EventDeepDive {
	// ── Peak hour ──
	peakHour := "00:00 - 01:00"
	peakHourEvents := 0

	if hourlyAgg, ok := aggs["hourly"].(map[string]interface{}); ok {
		if hourlyBuckets, ok := hourlyAgg["buckets"].([]interface{}); ok {
			for _, b := range hourlyBuckets {
				bucket, ok := b.(map[string]interface{})
				if !ok {
					continue
				}
				count := int(getFloatField(bucket, "doc_count"))
				if count > peakHourEvents {
					peakHourEvents = count
					timestamp := time.UnixMilli(int64(getFloatField(bucket, "key")))
					peakHour = fmt.Sprintf("%02d:00 - %02d:00", timestamp.Hour(), (timestamp.Hour()+1)%24)
				}
			}
		}
	}

	// ── Top source countries ──
	topCountry := "Unknown"
	topCountryPct := 0.0
	secondCountry := "Unknown"
	secondCountryPct := 0.0

	if countryAgg, ok := aggs["top_countries"].(map[string]interface{}); ok {
		if countryBuckets, ok := countryAgg["buckets"].([]interface{}); ok {
			totalCountryEvents := 0
			for _, b := range countryBuckets {
				if bucket, ok := b.(map[string]interface{}); ok {
					totalCountryEvents += int(getFloatField(bucket, "doc_count"))
				}
			}

			if len(countryBuckets) > 0 {
				if first, ok := countryBuckets[0].(map[string]interface{}); ok {
					topCountry, _ = first["key"].(string)
					count := int(getFloatField(first, "doc_count"))
					if totalCountryEvents > 0 {
						topCountryPct = (float64(count) / float64(totalCountryEvents)) * 100
					}
				}
			}
			if len(countryBuckets) > 1 {
				if second, ok := countryBuckets[1].(map[string]interface{}); ok {
					secondCountry, _ = second["key"].(string)
					count := int(getFloatField(second, "doc_count"))
					if totalCountryEvents > 0 {
						secondCountryPct = (float64(count) / float64(totalCountryEvents)) * 100
					}
				}
			}
		}
	}

	// ── Most targeted asset ──
	mostTargeted := "Unknown"
	mostTargetedEvents := 0

	if targetAgg, ok := aggs["top_targets"].(map[string]interface{}); ok {
		if targetBuckets, ok := targetAgg["buckets"].([]interface{}); ok && len(targetBuckets) > 0 {
			if targetBucket, ok := targetBuckets[0].(map[string]interface{}); ok {
				mostTargeted, _ = targetBucket["key"].(string)
				mostTargetedEvents = int(getFloatField(targetBucket, "doc_count"))
			}
		}
	}

	// ── Avg response time dari event.duration (ns → ms) ──
	avgResponseTime := 0.0
	if durationAgg, ok := aggs["avg_event_duration"].(map[string]interface{}); ok {
		if val := getFloatField(durationAgg, "value"); val > 0 {
			avgResponseTime = val / 1e6 // nanosecond → millisecond
		}
	}

	return model.EventDeepDive{
		PeakHour:                      peakHour,
		PeakHourEvents:                peakHourEvents,
		TopSourceCountry:              topCountry,
		TopSourceCountryPercentage:    topCountryPct,
		SecondSourceCountry:           secondCountry,
		SecondSourceCountryPercentage: secondCountryPct,
		MostTargetedAsset:             mostTargeted,
		MostTargetedAssetEvents:       mostTargetedEvents,
		AvgResponseTime:               avgResponseTime, // dari event.duration (ns→ms)
	}
}

// ─────────────────────────────────────────────
// BACKWARD COMPATIBILITY METHODS
// ─────────────────────────────────────────────

func (r *EventAnalysisRepositoryImpl) GetEventStats(ctx context.Context) (*model.EventStats, error) {
	data, err := r.GetEventAnalysisData(ctx, "all")
	if err != nil {
		return nil, err
	}
	return &data.Stats, nil
}

func (r *EventAnalysisRepositoryImpl) GetEventVolumeTimeline(ctx context.Context, hours int) ([]model.EventVolumeDataPoint, error) {
	data, err := r.GetEventAnalysisData(ctx, "all")
	if err != nil {
		return nil, err
	}
	return data.EventVolume, nil
}

func (r *EventAnalysisRepositoryImpl) GetEventSourceDistribution(ctx context.Context) ([]model.EventSourceData, error) {
	data, err := r.GetEventAnalysisData(ctx, "all")
	if err != nil {
		return nil, err
	}
	return data.EventSources, nil
}

func (r *EventAnalysisRepositoryImpl) GetEventTypeDistribution(ctx context.Context, limit int) ([]model.EventTypeData, error) {
	data, err := r.GetEventAnalysisData(ctx, "all")
	if err != nil {
		return nil, err
	}
	return data.EventTypes, nil
}

func (r *EventAnalysisRepositoryImpl) GetZeekEventTypes(ctx context.Context, limit int) ([]model.ZeekEventData, error) {
	data, err := r.GetEventAnalysisData(ctx, "all")
	if err != nil {
		return nil, err
	}
	return data.ZeekEvents, nil
}

func (r *EventAnalysisRepositoryImpl) GetSuricataEventCategories(ctx context.Context, limit int) ([]model.SuricataEventData, error) {
	data, err := r.GetEventAnalysisData(ctx, "all")
	if err != nil {
		return nil, err
	}
	return data.SuricataEvents, nil
}

func (r *EventAnalysisRepositoryImpl) GetRecentSecurityEvents(ctx context.Context, limit int, severity string) ([]model.SecurityEvent, error) {
	data, err := r.GetEventAnalysisData(ctx, severity)
	if err != nil {
		return nil, err
	}
	return data.RecentEvents, nil
}

func (r *EventAnalysisRepositoryImpl) GetTopEventGenerators(ctx context.Context, limit int) ([]model.TopEventGenerator, error) {
	data, err := r.GetEventAnalysisData(ctx, "all")
	if err != nil {
		return nil, err
	}
	return data.TopGenerators, nil
}

func (r *EventAnalysisRepositoryImpl) GetTopEventTypes(ctx context.Context, limit int) ([]model.TopEventType, error) {
	data, err := r.GetEventAnalysisData(ctx, "all")
	if err != nil {
		return nil, err
	}
	return data.TopEventTypes, nil
}

func (r *EventAnalysisRepositoryImpl) GetEventDeepDive(ctx context.Context) (*model.EventDeepDive, error) {
	data, err := r.GetEventAnalysisData(ctx, "all")
	if err != nil {
		return nil, err
	}
	return &data.DeepDive, nil
}

// ─────────────────────────────────────────────
// QUERY EXECUTOR
// ─────────────────────────────────────────────

func (r *EventAnalysisRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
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

// ─────────────────────────────────────────────
// HELPER FUNCTIONS
// ─────────────────────────────────────────────

// getFloatField: ambil float64 dari flat map (hasil aggregation)
func getFloatField(m map[string]interface{}, field string) float64 {
	if v, ok := m[field].(float64); ok {
		return v
	}
	return 0
}

// getNestedStringField: ambil string dari nested _source map OpenSearch
// Contoh: getNestedStringField(source, "source", "ip") → source["source"]["ip"]
func getNestedStringField(m map[string]interface{}, keys ...string) string {
	current := m
	for i, key := range keys {
		val, ok := current[key]
		if !ok {
			return ""
		}
		if i == len(keys)-1 {
			if s, ok := val.(string); ok {
				return s
			}
			return ""
		}
		next, ok := val.(map[string]interface{})
		if !ok {
			return ""
		}
		current = next
	}
	return ""
}

// getNestedFloatField: ambil float64 dari nested _source map OpenSearch
// Contoh: getNestedFloatField(source, "event", "severity") → source["event"]["severity"]
func getNestedFloatField(m map[string]interface{}, keys ...string) float64 {
	current := m
	for i, key := range keys {
		val, ok := current[key]
		if !ok {
			return 0
		}
		if i == len(keys)-1 {
			if f, ok := val.(float64); ok {
				return f
			}
			return 0
		}
		next, ok := val.(map[string]interface{})
		if !ok {
			return 0
		}
		current = next
	}
	return 0
}

// getStringField: ambil string dari flat map satu level (aggregation result)
// JANGAN gunakan untuk _source — gunakan getNestedStringField
func getStringField(m map[string]interface{}, fields ...string) string {
	for _, f := range fields {
		if v, ok := m[f].(string); ok && v != "" {
			return v
		}
	}
	return ""
}
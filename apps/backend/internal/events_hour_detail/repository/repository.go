package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/opensearch-project/opensearch-go/v2/opensearchapi"

	"backend/internal/events_hour_detail/model"
)

// EventsHourDetailRepository — interface
type EventsHourDetailRepository interface {
	GetEventsPerHour(ctx context.Context, req model.EventsHourRequest) (*model.EventsHourResponse, error)
}

type eventsHourDetailRepositoryImpl struct {
	client *opensearch.Client
}

func NewEventsHourDetailRepository(client *opensearch.Client) EventsHourDetailRepository {
	return &eventsHourDetailRepositoryImpl{client: client}
}

// ─────────────────────────────────────────────────────────────
// Pipeline → index mapping
// ─────────────────────────────────────────────────────────────
var pipelineIndexMap = map[string][]string{
	"zeek-conn":    {"ndr-s1-engine1-*"},
	"zeek-dns":     {"ndr-s1-engine1-*"},
	"zeek-http":    {"ndr-s1-engine1-*"},
	"zeek-ssl":     {"ndr-s1-engine1-*"},
	"zeek-files":   {"ndr-s1-engine1-*"},
	"zeek-smtp":    {"ndr-s1-engine1-*"},
	"suricata-eve": {"ndr-s1-engine2-*"},
}

var pipelineLabels = map[string]string{
	"zeek-conn":    "Zeek Conn",
	"zeek-dns":     "Zeek DNS",
	"zeek-http":    "Zeek HTTP",
	"zeek-ssl":     "Zeek SSL",
	"zeek-files":   "Zeek Files",
	"zeek-smtp":    "Zeek SMTP",
	"suricata-eve": "Suricata EVE",
}

// pipelineFilter — field yang membedakan pipeline dalam Zeek index
var pipelineDatasetMap = map[string]string{
	"zeek-conn":  "zeek.conn",
	"zeek-dns":   "zeek.dns",
	"zeek-http":  "zeek.http",
	"zeek-ssl":   "zeek.ssl",
	"zeek-files": "zeek.files",
	"zeek-smtp":  "zeek.smtp",
}

// ─────────────────────────────────────────────────────────────
// GetEventsPerHour — query multi-index dengan date_histogram agg
// ─────────────────────────────────────────────────────────────
func (r *eventsHourDetailRepositoryImpl) GetEventsPerHour(
	ctx context.Context,
	req model.EventsHourRequest,
) (*model.EventsHourResponse, error) {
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
	gte := timeRangeGTE(req.TimeRange)

	// Tentukan pipeline yang akan di-query
	pipelines := resolvePipelines(req.Pipeline, req.Search)

	start := time.Now()

	// Query setiap pipeline secara paralel (menggunakan _msearch)
	allRecords, err := r.fetchAllPipelines(ctx, pipelines, gte, req.HourSlot)
	if err != nil {
		return nil, err
	}
	took := time.Since(start).Milliseconds()

	// Filter post-query
	filtered := filterRecords(allRecords, req)

	// Sort: jam terbaru + event count terbesar
	sortRecords(filtered)

	// Summary
	var totalEventsThisHour, totalHighSev, totalDropped int64
	var peakRate float64
	// "this hour" = slot jam terkini dalam results
	currentHour := currentHourSlot()
	for _, r := range filtered {
		if r.HourSlot == currentHour {
			totalEventsThisHour += r.EventCount
			totalHighSev += r.HighSevCount
			totalDropped += r.DroppedCount
		}
		if r.RatePerSec > peakRate {
			peakRate = r.RatePerSec
		}
	}

	// Paginate
	total := int64(len(filtered))
	from := (req.Page - 1) * req.PageSize
	to := from + req.PageSize
	if from > len(filtered) {
		from = len(filtered)
	}
	if to > len(filtered) {
		to = len(filtered)
	}
	page := filtered[from:to]

	totalPages := int(math.Ceil(float64(total) / float64(req.PageSize)))
	if totalPages < 1 {
		totalPages = 1
	}

	return &model.EventsHourResponse{
		Total:               total,
		Page:                req.Page,
		PageSize:            req.PageSize,
		TotalPages:          totalPages,
		TookMs:              took,
		TimeRange:           req.TimeRange,
		TotalEventsThisHour: totalEventsThisHour,
		TotalHighSev:        totalHighSev,
		TotalDropped:        totalDropped,
		PeakRatePerSec:      math.Round(peakRate*10) / 10,
		Records:             page,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// fetchAllPipelines — _msearch: satu query per pipeline
// ─────────────────────────────────────────────────────────────
func (r *eventsHourDetailRepositoryImpl) fetchAllPipelines(
	ctx context.Context,
	pipelines []string,
	gte, hourSlot string,
) ([]model.EventsHourRecord, error) {
	var msearchBody strings.Builder
	pipelineOrder := make([]string, 0, len(pipelines))

	for _, pipeline := range pipelines {
		indices := pipelineIndexMap[pipeline]
		if len(indices) == 0 {
			continue
		}

		// _msearch header
		headerObj := map[string]interface{}{
			"index": indices,
		}
		headerBytes, _ := json.Marshal(headerObj)
		msearchBody.Write(headerBytes)
		msearchBody.WriteString("\n")

		// Query body
		queryBody := buildPipelineAggQuery(pipeline, gte, hourSlot)
		bodyBytes, _ := json.Marshal(queryBody)
		msearchBody.Write(bodyBytes)
		msearchBody.WriteString("\n")

		pipelineOrder = append(pipelineOrder, pipeline)
	}

	if len(pipelineOrder) == 0 {
		return nil, nil
	}

	req := opensearchapi.MsearchRequest{
		Body: strings.NewReader(msearchBody.String()),
	}
	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("msearch error: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("msearch error [%s]", res.Status())
	}

	var msResult map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&msResult); err != nil {
		return nil, fmt.Errorf("decode msearch: %w", err)
	}

	responses, _ := msResult["responses"].([]interface{})
	var allRecords []model.EventsHourRecord

	for i, respRaw := range responses {
		if i >= len(pipelineOrder) {
			break
		}
		pipeline := pipelineOrder[i]
		resp, _ := respRaw.(map[string]interface{})
		if resp == nil {
			continue
		}
		records := parsePipelineAggResponse(pipeline, resp)
		allRecords = append(allRecords, records...)
	}

	return allRecords, nil
}

// ─────────────────────────────────────────────────────────────
// buildPipelineAggQuery — date_histogram per hour untuk 1 pipeline
// ─────────────────────────────────────────────────────────────
func buildPipelineAggQuery(pipeline, gte, hourSlot string) map[string]interface{} {
	filter := []map[string]interface{}{
		{"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
	}

	// Tambahkan filter event.dataset untuk Zeek pipeline
	if dataset, ok := pipelineDatasetMap[pipeline]; ok {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"event.dataset": dataset},
		})
	} else if pipeline == "suricata-eve" {
		// Suricata: semua event di engine2 kecuali stats
		filter = append(filter, map[string]interface{}{
			"bool": map[string]interface{}{
				"must_not": map[string]interface{}{
					"term": map[string]interface{}{"event.dataset": "suricata.stats"},
				},
			},
		})
	}

	// Filter jam tertentu jika ada
	if hourSlot != "" {
		slotStart, slotEnd := parseHourSlot(hourSlot)
		if slotStart != "" {
			filter = append(filter, map[string]interface{}{
				"range": map[string]interface{}{
					"@timestamp": map[string]interface{}{
						"gte": slotStart,
						"lt":  slotEnd,
					},
				},
			})
		}
	}

	return map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{"filter": filter},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"events_per_hour": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": "hour",
					"min_doc_count":     1,
					"order":             map[string]interface{}{"_key": "desc"},
				},
				"aggs": map[string]interface{}{
					// High severity count
					"high_sev": map[string]interface{}{
						"filter": map[string]interface{}{
							"bool": map[string]interface{}{
								"should": []map[string]interface{}{
									// Suricata: severity 1-2
									{"range": map[string]interface{}{
										"event.severity": map[string]interface{}{"lte": 2},
									}},
									// ECS: critical/high
									{"terms": map[string]interface{}{
										"event.severity_label": []string{"critical", "high"},
									}},
									{"terms": map[string]interface{}{
										"rule.severity": []string{"1", "2"},
									}},
								},
								"minimum_should_match": 1,
							},
						},
					},
					// Medium severity
					"med_sev": map[string]interface{}{
						"filter": map[string]interface{}{
							"bool": map[string]interface{}{
								"should": []map[string]interface{}{
									{"term": map[string]interface{}{"event.severity": 3}},
									{"term": map[string]interface{}{"event.severity_label": "medium"}},
								},
								"minimum_should_match": 1,
							},
						},
					},
					// Dropped events
					"dropped": map[string]interface{}{
						"filter": map[string]interface{}{
							"bool": map[string]interface{}{
								"should": []map[string]interface{}{
									{"term": map[string]interface{}{"event.dropped": true}},
									{"term": map[string]interface{}{"event.outcome": "failure"}},
									{"term": map[string]interface{}{"event.action": "drop"}},
								},
								"minimum_should_match": 1,
							},
						},
					},
					// Top alert category (Suricata)
					"top_category": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "rule.category",
							"size":  1,
						},
					},
				},
			},
		},
	}
}

// ─────────────────────────────────────────────────────────────
// parsePipelineAggResponse — parse date_histogram buckets
// ─────────────────────────────────────────────────────────────
func parsePipelineAggResponse(pipeline string, resp map[string]interface{}) []model.EventsHourRecord {
	aggs, _ := resp["aggregations"].(map[string]interface{})
	if aggs == nil {
		return nil
	}
	eventsPerHour, _ := aggs["events_per_hour"].(map[string]interface{})
	if eventsPerHour == nil {
		return nil
	}
	buckets, _ := eventsPerHour["buckets"].([]interface{})

	var records []model.EventsHourRecord
	for _, b := range buckets {
		bucket, _ := b.(map[string]interface{})
		if bucket == nil {
			continue
		}

		count, _ := bucket["doc_count"].(float64)
		keyAsString, _ := bucket["key_as_string"].(string)

		highSev := subAggDocCount(bucket, "high_sev")
		medSev  := subAggDocCount(bucket, "med_sev")
		dropped := subAggDocCount(bucket, "dropped")
		lowSev  := int64(count) - highSev - medSev
		if lowSev < 0 {
			lowSev = 0
		}

		topCategory := topTermKey(bucket, "top_category")

		eventCount := int64(count)
		ratePerSec  := math.Round(float64(eventCount)/3600*10) / 10

		dropRate := float64(0)
		if eventCount > 0 {
			dropRate = math.Round(float64(dropped)/float64(eventCount)*100*100) / 100
		}

		// Hitung status
		status, statusLabel := classifyStatus(pipeline, eventCount, highSev, dropped, ratePerSec)

		// Format hour slot display: "16:00–17:00"
		hourSlot := formatHourSlot(keyAsString)

		id := pipeline + "::" + keyAsString

		records = append(records, model.EventsHourRecord{
			ID:            id,
			HourSlot:      hourSlot,
			HourSlotISO:   keyAsString,
			Pipeline:      pipeline,
			PipelineLabel: pipelineLabels[pipeline],
			EventCount:    eventCount,
			RatePerSec:    ratePerSec,
			HighSevCount:  highSev,
			MedSevCount:   medSev,
			LowSevCount:   lowSev,
			DroppedCount:  dropped,
			DropRate:      dropRate,
			Status:        status,
			StatusLabel:   statusLabel,
			TopCategory:   topCategory,
		})
	}
	return records
}

// ─────────────────────────────────────────────────────────────
// classifyStatus — tentukan status pipeline berdasarkan metrics
// ─────────────────────────────────────────────────────────────
func classifyStatus(pipeline string, count, highSev, dropped int64, ratePerSec float64) (string, string) {
	// Threshold per pipeline — disesuaikan dengan ekspektasi volume
	thresholds := map[string][3]float64{
		// [peak, elevated, slow_drop]
		"zeek-conn":    {8000, 5000, 0},
		"zeek-dns":     {6000, 4000, 0},
		"zeek-http":    {5000, 3000, 0},
		"zeek-ssl":     {3000, 2000, 0},
		"zeek-files":   {1000, 600, 5},    // drop sangat tidak normal
		"zeek-smtp":    {500, 300, 0},
		"suricata-eve": {7000, 4000, 0},
	}

	th := thresholds[pipeline]
	if th[0] == 0 {
		th = [3]float64{5000, 3000, 0}
	}

	// Drop rate > 0 = Slow (degraded)
	if dropped > 0 && th[2] >= 0 {
		return "slow", "Slow"
	}

	// Peak: count tinggi ATAU high sev sangat banyak
	if float64(count) >= th[0] || float64(highSev) >= float64(count)*0.2 {
		return "peak", "Peak"
	}

	// Elevated: high sev significant
	if float64(count) >= th[1] || float64(highSev) >= float64(count)*0.08 {
		return "elevated", "Elevated"
	}

	return "normal", "Normal"
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

func resolvePipelines(pipelineFilter, search string) []string {
	all := []string{"zeek-conn", "zeek-dns", "zeek-http", "zeek-ssl", "zeek-files", "zeek-smtp", "suricata-eve"}

	if pipelineFilter != "" {
		for _, p := range all {
			if p == pipelineFilter {
				return []string{p}
			}
		}
	}

	// Jika search ada, coba filter pipeline berdasarkan nama
	if search != "" {
		lower := strings.ToLower(search)
		for _, p := range all {
			if strings.Contains(p, lower) {
				return []string{p}
			}
		}
	}

	return all
}

func filterRecords(records []model.EventsHourRecord, req model.EventsHourRequest) []model.EventsHourRecord {
	var out []model.EventsHourRecord
	for _, r := range records {
		if req.Status != "" && r.Status != req.Status {
			continue
		}
		if req.Search != "" {
			lower := strings.ToLower(req.Search)
			if !strings.Contains(strings.ToLower(r.Pipeline), lower) &&
				!strings.Contains(strings.ToLower(r.HourSlot), lower) &&
				!strings.Contains(strings.ToLower(r.TopCategory), lower) {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

func sortRecords(records []model.EventsHourRecord) {
	// Sort: jam terbaru dulu, lalu event count desc
	for i := 1; i < len(records); i++ {
		for j := i; j > 0; j-- {
			a, b := records[j-1], records[j]
			if a.HourSlotISO < b.HourSlotISO ||
				(a.HourSlotISO == b.HourSlotISO && a.EventCount < b.EventCount) {
				records[j-1], records[j] = records[j], records[j-1]
			} else {
				break
			}
		}
	}
}

func currentHourSlot() string {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, now.Location())
	end := start.Add(time.Hour)
	return fmt.Sprintf("%02d:%02d–%02d:%02d",
		start.Hour(), start.Minute(),
		end.Hour(), end.Minute(),
	)
}

func formatHourSlot(isoStr string) string {
	if isoStr == "" {
		return "—"
	}
	t, err := time.Parse(time.RFC3339, isoStr)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05.000Z", isoStr)
		if err != nil {
			return isoStr
		}
	}
	end := t.Add(time.Hour)
	return fmt.Sprintf("%02d:%02d–%02d:%02d", t.Hour(), t.Minute(), end.Hour(), end.Minute())
}

func parseHourSlot(slot string) (start, end string) {
	// Format: "16:00-17:00" atau "16:00–17:00"
	slot = strings.ReplaceAll(slot, "–", "-")
	parts := strings.SplitN(slot, "-", 2)
	if len(parts) != 2 {
		return "", ""
	}
	today := time.Now().Format("2006-01-02")
	return today + "T" + parts[0] + ":00Z", today + "T" + parts[1] + ":00Z"
}

func subAggDocCount(bucket map[string]interface{}, key string) int64 {
	sub, _ := bucket[key].(map[string]interface{})
	if sub == nil {
		return 0
	}
	v, _ := sub["doc_count"].(float64)
	return int64(v)
}

func topTermKey(bucket map[string]interface{}, key string) string {
	agg, _ := bucket[key].(map[string]interface{})
	if agg == nil {
		return ""
	}
	buckets, _ := agg["buckets"].([]interface{})
	if len(buckets) == 0 {
		return ""
	}
	first, _ := buckets[0].(map[string]interface{})
	if first == nil {
		return ""
	}
	v, _ := first["key"].(string)
	return v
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

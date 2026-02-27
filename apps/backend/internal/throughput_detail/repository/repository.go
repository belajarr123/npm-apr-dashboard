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

	"backend/internal/throughput_detail/model"
)

// ThroughputDetailRepository — interface
type ThroughputDetailRepository interface {
	GetFlows(ctx context.Context, req model.ThroughputDetailRequest) (*model.ThroughputDetailResponse, error)
}

type throughputDetailRepositoryImpl struct {
	client *opensearch.Client
}

func NewThroughputDetailRepository(client *opensearch.Client) ThroughputDetailRepository {
	return &throughputDetailRepositoryImpl{client: client}
}

// ─────────────────────────────────────────────────────────────
// Threshold untuk traffic level badge
// ─────────────────────────────────────────────────────────────
const (
	thresholdCriticalMbps = 800.0 // merah: ≥ 800 Mbps
	thresholdWarningMbps  = 400.0 // kuning: ≥ 400 Mbps
)

// ─────────────────────────────────────────────────────────────
// GetFlows — query ndr-s1-engine1-* (Zeek conn logs)
// event.kind = event & event.dataset = zeek.conn
// ─────────────────────────────────────────────────────────────
func (r *throughputDetailRepositoryImpl) GetFlows(
	ctx context.Context,
	req model.ThroughputDetailRequest,
) (*model.ThroughputDetailResponse, error) {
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
		// Hanya Zeek conn logs (flow records)
		{"term": map[string]interface{}{"event.dataset": "zeek.conn"}},
		// Time range
		{"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
		// Harus punya source atau destination bytes
		{"bool": map[string]interface{}{
			"should": []map[string]interface{}{
				{"exists": map[string]interface{}{"field": "source.bytes"}},
				{"exists": map[string]interface{}{"field": "destination.bytes"}},
			},
			"minimum_should_match": 1,
		}},
	}

	// Filter interface
	if req.Interface != "" {
		filter = append(filter, map[string]interface{}{
			"wildcard": map[string]interface{}{
				"observer.ingress.interface.name": map[string]interface{}{
					"value":            "*" + req.Interface + "*",
					"case_insensitive": true,
				},
			},
		})
	}

	// Filter protocol/transport
	if req.Protocol != "" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{
				"network.transport": strings.ToLower(req.Protocol),
			},
		})
	}

	// Filter direction (inbound = hanya dest bytes besar, outbound = src bytes besar)
	switch strings.ToLower(req.Direction) {
	case "inbound":
		filter = append(filter, map[string]interface{}{
			"range": map[string]interface{}{
				"destination.bytes": map[string]interface{}{"gt": 0},
			},
		})
	case "outbound":
		filter = append(filter, map[string]interface{}{
			"range": map[string]interface{}{
				"source.bytes": map[string]interface{}{"gt": 0},
			},
		})
	}

	// Filter threshold minimum Mbps
	if req.ThresholdMbps > 0 {
		minBytes := int64(float64(req.ThresholdMbps) * 125000) // Mbps → bytes (approximate per second)
		filter = append(filter, map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []map[string]interface{}{
					{"range": map[string]interface{}{
						"source.bytes": map[string]interface{}{"gte": minBytes},
					}},
					{"range": map[string]interface{}{
						"destination.bytes": map[string]interface{}{"gte": minBytes},
					}},
				},
				"minimum_should_match": 1,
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
						"source.ip^2",
						"destination.ip^2",
						"observer.ingress.interface.name^2",
						"observer.name",
						"network.transport",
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
			// Terbaru dulu, kemudian bytes terbesar
			{"@timestamp": map[string]interface{}{"order": "desc"}},
			{"source.bytes": map[string]interface{}{"order": "desc", "missing": "_last"}},
		},
		"track_total_hits": true,
		"_source": []string{
			"@timestamp",
			"event.dataset", "event.duration",
			"observer.ingress.interface.name", "observer.name",
			"source.ip", "source.port", "source.bytes", "source.packets",
			"source.geo.country_name", "source.geo.country_iso_code",
			"source.as.organization.name",
			"destination.ip", "destination.port", "destination.bytes", "destination.packets",
			"destination.geo.country_name",
			"network.transport", "network.community_id", "network.bytes",
			"zeek.conn.conn_state", "zeek.conn.missed_bytes",
		},
		// Aggregation untuk summary metrics (current throughput & peak)
		"aggs": map[string]interface{}{
			"total_bytes_in": map[string]interface{}{
				"sum": map[string]interface{}{"field": "destination.bytes"},
			},
			"total_bytes_out": map[string]interface{}{
				"sum": map[string]interface{}{"field": "source.bytes"},
			},
			"peak_flow": map[string]interface{}{
				"max": map[string]interface{}{"field": "source.bytes"},
			},
		},
	}

	// ── Execute query ────────────────────────────────────────
	body, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("marshal query: %w", err)
	}

	start := time.Now()
	req2 := opensearchapi.SearchRequest{
		Index:      []string{"ndr-s1-engine1-*"},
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

	flows := make([]model.ThroughputFlow, 0, len(hitArr))
	for _, h := range hitArr {
		hit := h.(map[string]interface{})
		src, _ := hit["_source"].(map[string]interface{})
		id, _ := hit["_id"].(string)
		flows = append(flows, parseFlow(id, src))
	}

	// ── Parse aggregations ──────────────────────────────────
	aggs, _ := result["aggregations"].(map[string]interface{})
	totalBytesIn  := aggValue(aggs, "total_bytes_in")
	totalBytesOut := aggValue(aggs, "total_bytes_out")

	// Estimasi Gbps: total bytes dalam window / window seconds
	windowSecs := float64(windowSeconds(req.TimeRange))
	currentGbps := float64(totalBytesIn+totalBytesOut) * 8 / windowSecs / 1e9
	peakFlowBytes := aggValue(aggs, "peak_flow")
	peakGbps := float64(peakFlowBytes) * 8 / 1e9 // estimasi kasar per flow

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize != 0 {
		totalPages++
	}

	return &model.ThroughputDetailResponse{
		Total:         total,
		Page:          req.Page,
		PageSize:      req.PageSize,
		TotalPages:    totalPages,
		TookMs:        took,
		TimeRange:     req.TimeRange,
		CurrentGbps:   math.Round(currentGbps*100) / 100,
		PeakGbps:      math.Round(peakGbps*100) / 100,
		TotalBytesIn:  totalBytesIn,
		TotalBytesOut: totalBytesOut,
		Flows:         flows,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// parseFlow — map Zeek conn hit → ThroughputFlow
// ─────────────────────────────────────────────────────────────
func parseFlow(id string, src map[string]interface{}) model.ThroughputFlow {
	transport := strings.ToUpper(strField(src, "network.transport"))
	destPort  := intField(src, "destination.port")
	protocol  := transport
	if destPort > 0 && transport != "" {
		protocol = fmt.Sprintf("%s/%d", transport, destPort)
	}

	bytesIn  := int64Field(src, "destination.bytes")
	bytesOut := int64Field(src, "source.bytes")

	// Duration dari event.duration (nanoseconds di ECS)
	durationNs := float64Field(src, "event.duration")
	durationMs := durationNs / 1e6
	if durationMs < 1 {
		durationMs = 1 // minimum 1ms untuk avoid div-by-zero
	}
	durationSec := durationMs / 1000.0

	// Mbps = bytes * 8 / seconds / 1_000_000
	var mbpsIn, mbpsOut float64
	if durationSec > 0 {
		mbpsIn  = math.Round(float64(bytesIn)*8/durationSec/1e6*100) / 100
		mbpsOut = math.Round(float64(bytesOut)*8/durationSec/1e6*100) / 100
	}

	maxMbps := mbpsIn
	if mbpsOut > maxMbps {
		maxMbps = mbpsOut
	}

	trafficLevel := "normal"
	isHighTraffic := false
	if maxMbps >= thresholdCriticalMbps {
		trafficLevel = "critical"
		isHighTraffic = true
	} else if maxMbps >= thresholdWarningMbps {
		trafficLevel = "warning"
		isHighTraffic = true
	}

	// Interface display name: tambahkan label dari nama
	ifaceRaw := strField(src, "observer.ingress.interface.name")
	ifaceDisplay := formatInterface(ifaceRaw)

	return model.ThroughputFlow{
		ID:            id,
		Timestamp:     strField(src, "@timestamp"),
		Interface:     ifaceDisplay,
		InterfaceRaw:  ifaceRaw,
		SensorName:    strField(src, "observer.name"),
		SrcIP:         strField(src, "source.ip"),
		SrcPort:       intField(src, "source.port"),
		DestIP:        strField(src, "destination.ip"),
		DestPort:      destPort,
		Protocol:      protocol,
		Transport:     strings.ToLower(strField(src, "network.transport")),
		BytesIn:       bytesIn,
		BytesOut:      bytesOut,
		MbpsIn:        mbpsIn,
		MbpsOut:       mbpsOut,
		PacketsIn:     int64Field(src, "destination.packets"),
		PacketsOut:    int64Field(src, "source.packets"),
		Duration:      math.Round(durationMs*100) / 100,
		FlowState:     connStateLabel(strField(src, "zeek.conn.conn_state")),
		MissedBytes:   int64Field(src, "zeek.conn.missed_bytes"),
		SrcCountry:    strField(src, "source.geo.country_name"),
		SrcCountryISO: strField(src, "source.geo.country_iso_code"),
		SrcASN:        strField(src, "source.as.organization.name"),
		DestCountry:   strField(src, "destination.geo.country_name"),
		CommunityID:   strField(src, "network.community_id"),
		IsHighTraffic: isHighTraffic,
		TrafficLevel:  trafficLevel,
	}
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

// formatInterface — tambahkan label konteks dari nama interface
func formatInterface(name string) string {
	if name == "" {
		return "—"
	}
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "eth0"):
		return name + " (SPAN-Core)"
	case strings.Contains(lower, "eth1"):
		return name + " (SPAN-DMZ)"
	case strings.Contains(lower, "eth2"):
		return name + " (WAN Uplink)"
	case strings.Contains(lower, "bond"):
		return name + " (LAG)"
	case strings.Contains(lower, "mgmt"):
		return name + " (Mgmt)"
	}
	return name
}

// connStateLabel — map Zeek conn_state ke readable label
func connStateLabel(state string) string {
	switch strings.ToUpper(state) {
	case "S0":
		return "syn-sent"
	case "S1":
		return "established"
	case "SF":
		return "closed"
	case "REJ":
		return "rejected"
	case "S2", "S3":
		return "closing"
	case "RSTO", "RSTR":
		return "reset"
	case "RSTOS0":
		return "reset-early"
	case "OTH":
		return "other"
	}
	if state == "" {
		return "unknown"
	}
	return strings.ToLower(state)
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

func windowSeconds(tr string) int64 {
	switch tr {
	case "7d":
		return 7 * 86400
	case "30d":
		return 30 * 86400
	default:
		return 86400
	}
}

func aggValue(aggs map[string]interface{}, key string) int64 {
	if aggs == nil {
		return 0
	}
	if obj, ok := aggs[key].(map[string]interface{}); ok {
		if v, ok := obj["value"].(float64); ok {
			return int64(v)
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

func int64Field(src map[string]interface{}, keys ...string) int64 {
	for _, k := range keys {
		parts := strings.SplitN(k, ".", 2)
		if len(parts) == 1 {
			switch v := src[k].(type) {
			case float64:
				return int64(v)
			case int64:
				return v
			case int:
				return int64(v)
			}
			continue
		}
		if nested, ok := src[parts[0]].(map[string]interface{}); ok {
			if v := int64Field(nested, parts[1]); v != 0 {
				return v
			}
		}
	}
	return 0
}

func float64Field(src map[string]interface{}, keys ...string) float64 {
	for _, k := range keys {
		parts := strings.SplitN(k, ".", 2)
		if len(parts) == 1 {
			if v, ok := src[k].(float64); ok {
				return v
			}
			continue
		}
		if nested, ok := src[parts[0]].(map[string]interface{}); ok {
			if v := float64Field(nested, parts[1]); v != 0 {
				return v
			}
		}
	}
	return 0
}

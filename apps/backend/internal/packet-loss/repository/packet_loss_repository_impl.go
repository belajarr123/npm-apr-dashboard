package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"backend/internal/packet-loss/model"
)

// ─── Index & filter ───────────────────────────────────────────────────────────
//
// Index  : ndr-suricata-*
// Filter : event.dataset = "suricata.flow"
//
// ─── Packet Loss — Pendekatan yang benar ─────────────────────────────────────
//
// MASALAH LAMA (menyebabkan >100%):
//   • source.packets dan destination.packets adalah DUA ARAH BERBEDA:
//     source.packets      = outbound (client→server)
//     destination.packets = inbound  (server→client)
//     HTTP download: src=2, dst=150 → delivered = 150/2 = 7500% → SALAH
//
//   • hits.total.value di-cap 10.000 oleh OpenSearch secara default,
//     tapi filter aggregation menghitung semua dokumen → no_response > total → >100%
//
// SOLUSI:
//   1. Global query: tambahkan "track_total_hits": true agar hits.total tidak di-cap
//   2. Bucket queries (timeline/interface/hourly): doc_count per bucket TIDAK pernah
//      di-cap, jadi aman dipakai sebagai denominator
//   3. Loss proxy: flows dengan destination.packets = 0 DAN network.transport = "tcp"
//      → TCP yang tidak mendapat response = benar-benar potential loss
//      (UDP destination.packets = 0 adalah normal untuk DNS query, broadcast, dsb)

const indexSuricata = "ndr-suricata-*"

func suricataFlowFilter() map[string]interface{} {
	return map[string]interface{}{
		"term": map[string]interface{}{"event.dataset": "suricata.flow"},
	}
}

// tcpNoResponseFilter: TCP flow dengan destination.packets = 0
// Lebih akurat dari semua-protokol karena UDP one-way adalah normal.
func tcpNoResponseFilter() map[string]interface{} {
	return map[string]interface{}{
		"bool": map[string]interface{}{
			"must": []interface{}{
				map[string]interface{}{
					"term": map[string]interface{}{"network.transport": "TCP"},
				},
				map[string]interface{}{
					"term": map[string]interface{}{"destination.packets": 0},
				},
			},
		},
	}
}

// tcpFilter: hanya TCP flows (sebagai denominator untuk loss rate TCP)
func tcpFilter() map[string]interface{} {
	return map[string]interface{}{
		"term": map[string]interface{}{"network.transport": "TCP"},
	}
}

func baseFilter(gte, lte string) []interface{} {
	return []interface{}{
		map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": gte, "lte": lte},
			},
		},
		suricataFlowFilter(),
	}
}

type PacketLossRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewPacketLossRepository(osClient *opensearch.Client) PacketLossRepository {
	return &PacketLossRepositoryImpl{osClient: osClient}
}

// ─── Time range helpers ───────────────────────────────────────────────────────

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
		return "now-24h"
	}
}

func trPrevBounds(tr model.TimeRange) (string, string) {
	switch tr {
	case model.TimeRange1H:
		return "now-2h", "now-1h"
	case model.TimeRange6H:
		return "now-12h", "now-6h"
	case model.TimeRange24H:
		return "now-48h", "now-24h"
	case model.TimeRange7D:
		return "now-14d", "now-7d"
	case model.TimeRange30D:
		return "now-60d", "now-30d"
	default:
		return "now-48h", "now-24h"
	}
}

func histogramInterval(tr model.TimeRange) string {
	switch tr {
	case model.TimeRange1H:
		return "5m"
	case model.TimeRange6H:
		return "30m"
	case model.TimeRange24H:
		return "1h"
	case model.TimeRange7D:
		return "6h"
	case model.TimeRange30D:
		return "1d"
	default:
		return "1h"
	}
}

// queryLossStats adalah fungsi inti untuk menghitung loss secara global.
// Menggunakan "track_total_hits": true agar hits.total tidak di-cap 10k,
// dan "filters" aggregation untuk menghitung TCP total vs TCP no-response
// dalam satu query yang efisien.
func (r *PacketLossRepositoryImpl) queryLossStats(ctx context.Context, gte, lte string) (
	totalFlows int64, tcpFlows int64, tcpNoResponse int64, totalPackets int64, err error,
) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(gte, lte),
			},
		},
		"size": 0,
		// track_total_hits: true → paksa OpenSearch hitung semua docs, bukan cap 10k
		"track_total_hits": true,
		"aggs": map[string]interface{}{
			// filters agg: menghitung beberapa kondisi sekaligus dalam satu pass
			"flow_buckets": map[string]interface{}{
				"filters": map[string]interface{}{
					"filters": map[string]interface{}{
						// TCP flows total (denominator loss rate)
						"tcp_total": tcpFilter(),
						// TCP tanpa response = proxy packet loss
						"tcp_no_response": tcpNoResponseFilter(),
					},
				},
			},
			// Total network packets untuk volume display
			"total_packets": map[string]interface{}{
				"sum": map[string]interface{}{"field": "network.packets"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return 0, 0, 0, 0, err
	}

	// Total flows dari track_total_hits (akurat, tidak di-cap)
	if hits, ok := result["hits"].(map[string]interface{}); ok {
		if total, ok := hits["total"].(map[string]interface{}); ok {
			if v, ok := total["value"].(float64); ok {
				totalFlows = int64(v)
			}
		}
	}

	if aggs, ok := result["aggregations"].(map[string]interface{}); ok {
		// Parse filters aggregation buckets
		if fb, ok := aggs["flow_buckets"].(map[string]interface{}); ok {
			if buckets, ok := fb["buckets"].(map[string]interface{}); ok {
				if tcpTotal, ok := buckets["tcp_total"].(map[string]interface{}); ok {
					if dc, ok := tcpTotal["doc_count"].(float64); ok {
						tcpFlows = int64(dc)
					}
				}
				if tcpNoResp, ok := buckets["tcp_no_response"].(map[string]interface{}); ok {
					if dc, ok := tcpNoResp["doc_count"].(float64); ok {
						tcpNoResponse = int64(dc)
					}
				}
			}
		}
		totalPackets = int64(getMetricValue(aggs, "total_packets"))
	}

	return totalFlows, tcpFlows, tcpNoResponse, totalPackets, nil
}

// calcLossRate menghitung loss rate dari TCP flows: selalu dalam range 0–100%.
func calcLossRate(tcpFlows, tcpNoResponse int64) float64 {
	if tcpFlows == 0 {
		return 0
	}
	rate := float64(tcpNoResponse) / float64(tcpFlows) * 100
	if rate > 100 {
		return 100
	}
	return rate
}

// ─── Stats ────────────────────────────────────────────────────────────────────

func (r *PacketLossRepositoryImpl) GetStats(ctx context.Context, tr model.TimeRange) (*model.PacketLossStats, error) {
	prevGte, prevLte := trPrevBounds(tr)

	totalFlows, tcpFlows, tcpNoResp, totalPackets, err := r.queryLossStats(ctx, trToGte(tr), "now")
	if err != nil {
		return nil, err
	}
	_, prevTcpFlows, prevTcpNoResp, _, err := r.queryLossStats(ctx, prevGte, prevLte)
	if err != nil {
		return nil, err
	}

	lossRate := calcLossRate(tcpFlows, tcpNoResp)
	prevLossRate := calcLossRate(prevTcpFlows, prevTcpNoResp)

	reliability := 100.0 - lossRate
	prevReliability := 100.0 - prevLossRate

	_ = totalFlows // tersedia untuk future use

	return &model.PacketLossStats{
		PacketLossRate:       roundTo(lossRate, 2),
		PacketsSent:          totalPackets,
		PacketsLost:          tcpNoResp,
		NetworkReliability:   roundTo(reliability, 2),
		LossRateChange:       roundTo(lossRate-prevLossRate, 2),
		PacketsSentChange:    0,
		PacketsLostChange:    tcpNoResp - prevTcpNoResp,
		ReliabilityChange:    roundTo(reliability-prevReliability, 2),
		PacketsRetransmitted: 0,
		PacketsOutOfOrder:    0,
	}, nil
}

// ─── Timeline ─────────────────────────────────────────────────────────────────
// Dalam date_histogram bucket, doc_count TIDAK di-cap → aman dipakai.

func (r *PacketLossRepositoryImpl) GetTimeline(ctx context.Context, tr model.TimeRange) ([]model.PacketLossTimelinePoint, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":    "@timestamp",
					"interval": histogramInterval(tr),
				},
				"aggs": map[string]interface{}{
					// filters agg dalam bucket → tcp_total dan tcp_no_response
					"flow_buckets": map[string]interface{}{
						"filters": map[string]interface{}{
							"filters": map[string]interface{}{
								"tcp_total":       tcpFilter(),
								"tcp_no_response": tcpNoResponseFilter(),
							},
						},
					},
					"total_packets": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.packets"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "timeline")
	timeline := make([]model.PacketLossTimelinePoint, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		keyVal, ok := bucket["key"].(float64)
		if !ok {
			continue
		}

		tcpTotal, tcpNoResp := parseTCPBuckets(bucket)
		totalPkts := int64(getMetricValue(bucket, "total_packets"))
		lossRate := calcLossRate(tcpTotal, tcpNoResp)

		timeline = append(timeline, model.PacketLossTimelinePoint{
			Timestamp:   time.UnixMilli(int64(keyVal)).Format(time.RFC3339),
			LossRate:    roundTo(lossRate, 2),
			PacketsLost: tcpNoResp,
			PacketsSent: totalPkts,
		})
	}
	return timeline, nil
}

// ─── Interface Stats ──────────────────────────────────────────────────────────

func (r *PacketLossRepositoryImpl) GetInterfaceStats(ctx context.Context, tr model.TimeRange) ([]model.InterfacePacketLoss, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"interfaces": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "observer.product",
					"size":  50,
				},
				"aggs": map[string]interface{}{
					"flow_buckets": map[string]interface{}{
						"filters": map[string]interface{}{
							"filters": map[string]interface{}{
								"tcp_total":       tcpFilter(),
								"tcp_no_response": tcpNoResponseFilter(),
							},
						},
					},
					"total_packets": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.packets"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "interfaces")
	interfaces := make([]model.InterfacePacketLoss, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		iface, ok := bucket["key"].(string)
		if !ok {
			continue
		}

		tcpTotal, tcpNoResp := parseTCPBuckets(bucket)
		totalPkts := int64(getMetricValue(bucket, "total_packets"))
		lossRate := calcLossRate(tcpTotal, tcpNoResp)

		status := "Healthy"
		switch {
		case lossRate > 5.0:
			status = "Critical"
		case lossRate > 2.0:
			status = "Degraded"
		case lossRate > 1.0:
			status = "Warning"
		}

		interfaces = append(interfaces, model.InterfacePacketLoss{
			Interface:   iface,
			Label:       iface,
			PacketsSent: totalPkts,
			PacketsLost: tcpNoResp,
			LossRate:    roundTo(lossRate, 2),
			Retransmits: 0,
			OutOfOrder:  0,
			Status:      status,
		})
	}
	return interfaces, nil
}

// ─── Recent Events ────────────────────────────────────────────────────────────
// Ambil raw TCP flows tanpa response sebagai loss events.

func (r *PacketLossRepositoryImpl) GetRecentEvents(ctx context.Context, limit int) ([]model.LossEvent, error) {
	filter := append(baseFilter("now-1h", "now"),
		tcpNoResponseFilter(),
	)

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": filter,
			},
		},
		"size": limit,
		"sort": []map[string]interface{}{
			{"@timestamp": map[string]interface{}{"order": "desc"}},
		},
		"_source": []string{
			"@timestamp", "event.start", "event.end",
			"source.packets", "network.transport",
			"source.ip", "destination.ip", "destination.port",
			"observer.product",
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	hits, ok := result["hits"].(map[string]interface{})
	if !ok {
		return []model.LossEvent{}, nil
	}
	hitsArr, ok := hits["hits"].([]interface{})
	if !ok {
		return []model.LossEvent{}, nil
	}

	events := make([]model.LossEvent, 0, len(hitsArr))
	for _, h := range hitsArr {
		hit, ok := h.(map[string]interface{})
		if !ok {
			continue
		}
		src, ok := hit["_source"].(map[string]interface{})
		if !ok {
			continue
		}

		tsStr, _ := src["@timestamp"].(string)
		ts, _ := time.Parse(time.RFC3339, tsStr)

		iface := "unknown"
		if obs, ok := src["observer"].(map[string]interface{}); ok {
			if p, ok := obs["product"].(string); ok {
				iface = p
			}
		}

		duration := 0
		if ev, ok := src["event"].(map[string]interface{}); ok {
			startStr, _ := ev["start"].(string)
			endStr, _ := ev["end"].(string)
			start, err1 := time.Parse(time.RFC3339, startStr)
			end, err2 := time.Parse(time.RFC3339, endStr)
			if err1 == nil && err2 == nil {
				duration = int(end.Sub(start).Seconds())
			}
		}

		pktsSent := int64(0)
		if sp, ok := src["source"].(map[string]interface{}); ok {
			if p, ok := sp["packets"].(float64); ok {
				pktsSent = int64(p)
			}
		}

		impact := "Low"
		switch {
		case pktsSent > 100:
			impact = "Critical"
		case pktsSent > 50:
			impact = "High"
		case pktsSent > 10:
			impact = "Medium"
		}

		events = append(events, model.LossEvent{
			Timestamp:   ts.Format("15:04:05"),
			Interface:   iface,
			Duration:    duration,
			PacketsLost: pktsSent,
			LossRate:    100.0,
			Impact:      impact,
			Status:      "Detected",
		})
	}
	return events, nil
}

// ─── Top Destinations ─────────────────────────────────────────────────────────

func (r *PacketLossRepositoryImpl) GetTopDestinations(ctx context.Context, tr model.TimeRange, topN int) ([]model.DestinationLoss, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"destinations": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "destination.ip",
					"size":  topN,
				},
				"aggs": map[string]interface{}{
					"flow_buckets": map[string]interface{}{
						"filters": map[string]interface{}{
							"filters": map[string]interface{}{
								"tcp_total":       tcpFilter(),
								"tcp_no_response": tcpNoResponseFilter(),
							},
						},
					},
					"total_packets": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.packets"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	destTypes := map[string]string{
		"8.8.8.8": "DNS (Google)", "1.1.1.1": "DNS (Cloudflare)",
		"192.168.1.1": "Internal Gateway",
	}

	buckets := extractBuckets(result, "destinations")
	destinations := make([]model.DestinationLoss, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		dest, ok := bucket["key"].(string)
		if !ok {
			continue
		}

		tcpTotal, tcpNoResp := parseTCPBuckets(bucket)
		totalPkts := int64(getMetricValue(bucket, "total_packets"))
		lossRate := calcLossRate(tcpTotal, tcpNoResp)

		destType := destTypes[dest]
		if destType == "" {
			destType = "Unknown"
		}

		destinations = append(destinations, model.DestinationLoss{
			Destination: dest,
			Type:        destType,
			PacketsSent: totalPkts,
			PacketsLost: tcpNoResp,
			LossRate:    roundTo(lossRate, 2),
		})
	}
	return destinations, nil
}

// ─── Hourly Pattern ───────────────────────────────────────────────────────────

func (r *PacketLossRepositoryImpl) GetHourlyPattern(ctx context.Context) ([]model.HourlyLoss, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter("now-24h", "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"hours": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":    "@timestamp",
					"interval": "1h",
				},
				"aggs": map[string]interface{}{
					"flow_buckets": map[string]interface{}{
						"filters": map[string]interface{}{
							"filters": map[string]interface{}{
								"tcp_total":       tcpFilter(),
								"tcp_no_response": tcpNoResponseFilter(),
							},
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "hours")
	pattern := make([]model.HourlyLoss, 0, 24)

	for _, b := range buckets {
		bucket, ok := safeBucketToMap(b)
		if !ok {
			continue
		}
		keyVal, ok := bucket["key"].(float64)
		if !ok {
			continue
		}

		tcpTotal, tcpNoResp := parseTCPBuckets(bucket)
		lossRate := calcLossRate(tcpTotal, tcpNoResp)

		pattern = append(pattern, model.HourlyLoss{
			Hour:        time.UnixMilli(int64(keyVal)).Hour(),
			LossRate:    roundTo(lossRate, 2),
			PacketsLost: tcpNoResp,
		})
	}
	return pattern, nil
}

// ─── Quality Metrics ──────────────────────────────────────────────────────────

func (r *PacketLossRepositoryImpl) GetQualityMetrics(ctx context.Context, tr model.TimeRange) (*model.QualityMetrics, error) {
	_, tcpFlows, tcpNoResp, _, err := r.queryLossStats(ctx, trToGte(tr), "now")
	if err != nil {
		return nil, err
	}

	lossRate := calcLossRate(tcpFlows, tcpNoResp)
	delivery := 100.0 - lossRate

	return &model.QualityMetrics{
		PacketDelivery:     roundTo(delivery, 2),
		RetransmissionRate: 0,
		InOrderDelivery:    100.0,
		OverallReliability: roundTo(delivery, 2),
	}, nil
}

// ─── Loss Distribution ────────────────────────────────────────────────────────

func (r *PacketLossRepositoryImpl) GetLossDistribution(ctx context.Context, tr model.TimeRange) ([]model.LossDistribution, error) {
	_, tcpFlows, tcpNoResp, _, err := r.queryLossStats(ctx, trToGte(tr), "now")
	if err != nil {
		return nil, err
	}

	tcpResponded := tcpFlows - tcpNoResp
	if tcpResponded < 0 {
		tcpResponded = 0
	}

	safePct := func(num, den int64) float64 {
		if den == 0 {
			return 0
		}
		v := roundTo(float64(num)/float64(den)*100, 2)
		if v > 100 {
			return 100
		}
		return v
	}

	return []model.LossDistribution{
		{
			Category: "Delivered Successfully",
			Count:    tcpResponded,
			Percent:  safePct(tcpResponded, tcpFlows),
		},
		{
			Category: "No Response (Lost)",
			Count:    tcpNoResp,
			Percent:  safePct(tcpNoResp, tcpFlows),
		},
		{
			Category: "Retransmitted",
			Count:    0,
			Percent:  0,
		},
		{
			Category: "Out of Order",
			Count:    0,
			Percent:  0,
		},
	}, nil
}

// ─── Helper: parse filters agg TCP buckets ────────────────────────────────────

func parseTCPBuckets(bucket map[string]interface{}) (tcpTotal, tcpNoResponse int64) {
	fb, ok := bucket["flow_buckets"].(map[string]interface{})
	if !ok {
		return 0, 0
	}
	buckets, ok := fb["buckets"].(map[string]interface{})
	if !ok {
		return 0, 0
	}
	if tt, ok := buckets["tcp_total"].(map[string]interface{}); ok {
		if dc, ok := tt["doc_count"].(float64); ok {
			tcpTotal = int64(dc)
		}
	}
	if tn, ok := buckets["tcp_no_response"].(map[string]interface{}); ok {
		if dc, ok := tn["doc_count"].(float64); ok {
			tcpNoResponse = int64(dc)
		}
	}
	return tcpTotal, tcpNoResponse
}

// ─── OpenSearch client ────────────────────────────────────────────────────────

func (r *PacketLossRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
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

// ─── Utilities ────────────────────────────────────────────────────────────────

func extractBuckets(result map[string]interface{}, aggName string) []interface{} {
	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil
	}
	agg, ok := aggs[aggName].(map[string]interface{})
	if !ok {
		return nil
	}
	buckets, _ := agg["buckets"].([]interface{})
	return buckets
}

func getFloat(m map[string]interface{}, key string) float64 {
	v, _ := m[key].(float64)
	return v
}

func getMetricValue(bucket map[string]interface{}, metricName string) float64 {
	metric, ok := bucket[metricName].(map[string]interface{})
	if !ok {
		return 0
	}
	return getFloat(metric, "value")
}

func safeBucketToMap(b interface{}) (map[string]interface{}, bool) {
	if b == nil {
		return nil, false
	}
	bucket, ok := b.(map[string]interface{})
	return bucket, ok
}

func roundTo(val float64, precision int) float64 {
	ratio := 1.0
	for i := 0; i < precision; i++ {
		ratio *= 10
	}
	return float64(int(val*ratio+0.5)) / ratio
}
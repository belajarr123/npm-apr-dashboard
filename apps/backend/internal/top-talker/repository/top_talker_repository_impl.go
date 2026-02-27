package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"backend/internal/top-talker/model"
)

// ─── Index & field constants ──────────────────────────────────────────────────
//
// Index  : ndr-suricata-*  (sebelumnya s1-engine1-* Zeek)
// Filter : event.dataset = "suricata.flow"
//
// Field mapping dari Zeek native → ECS confirmed:
//   source.ip           : type ip  (tidak butuh .keyword untuk terms/cardinality)
//   destination.ip      : type ip  (tidak butuh .keyword)
//   source.port         : long
//   destination.port    : long
//   network.transport   : keyword  (sebelumnya proto / proto.keyword)
//   network.bytes       : long     (sebelumnya script orig_bytes + resp_bytes)
//   source.bytes        : long     (sebelumnya orig_bytes)
//   destination.bytes   : long     (sebelumnya resp_bytes)
//   event.duration      : long, ns (tidak ada di file ini, tapi available)
//   destination.geo.country_name : keyword (ECS GeoIP field, tetap sama)
//
// PENTING untuk CIDR matching pada type ip:
//   - `prefix` pada `.keyword` → TIDAK BEKERJA pada type ip
//   - `terms` dengan CIDR list  → TIDAK BEKERJA
//   - Gunakan bool/should dengan `term` per CIDR (satu-satunya cara)
//
// PENTING untuk script terms aggregation (conversations):
//   - doc['source.ip.keyword'] → TIDAK BEKERJA pada type ip
//   - Gunakan doc['source.ip'].value pada type ip field

const indexSuricata = "ndr-suricata-*"

// suricataFlowFilter filter utama untuk semua query
func suricataFlowFilter() map[string]interface{} {
	return map[string]interface{}{
		"term": map[string]interface{}{"event.dataset": "suricata.flow"},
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

// internalIPFilter: bool/should dengan term per CIDR (satu-satunya cara di OpenSearch untuk type ip)
func internalIPFilter(field string) map[string]interface{} {
	return map[string]interface{}{
		"bool": map[string]interface{}{
			"should": []interface{}{
				map[string]interface{}{"term": map[string]interface{}{field: "10.0.0.0/8"}},
				map[string]interface{}{"term": map[string]interface{}{field: "172.16.0.0/12"}},
				map[string]interface{}{"term": map[string]interface{}{field: "192.168.0.0/16"}},
			},
			"minimum_should_match": 1,
		},
	}
}

type TopTalkerRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewTopTalkerRepository(osClient *opensearch.Client) TopTalkerRepository {
	return &TopTalkerRepositoryImpl{osClient: osClient}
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
		return "now-1h"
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
		return "now-2h", "now-1h"
	}
}

func histogramInterval(tr model.TimeRange) (string, string) {
	switch tr {
	case model.TimeRange1H:
		return "fixed_interval", "5m"
	case model.TimeRange6H:
		return "fixed_interval", "15m"
	case model.TimeRange24H:
		return "fixed_interval", "1h"
	case model.TimeRange7D:
		return "fixed_interval", "6h"
	case model.TimeRange30D:
		return "calendar_interval", "1d"
	default:
		return "fixed_interval", "5m"
	}
}

func isInternalIP(ip string) bool {
	return strings.HasPrefix(ip, "10.") ||
		strings.HasPrefix(ip, "172.1") ||
		strings.HasPrefix(ip, "172.2") ||
		strings.HasPrefix(ip, "172.3") ||
		strings.HasPrefix(ip, "192.168.")
}

// ─── Stats ────────────────────────────────────────────────────────────────────

func (r *TopTalkerRepositoryImpl) GetStats(ctx context.Context, tr model.TimeRange) (*model.TopTalkerStats, error) {
	prevGte, prevLte := trPrevBounds(tr)

	statsAgg := map[string]interface{}{
		// source.ip: type ip — cardinality langsung tanpa .keyword
		"unique_hosts": map[string]interface{}{
			"cardinality": map[string]interface{}{"field": "source.ip"},
		},
		// Conversations: script untuk type ip menggunakan doc['field'].value (bukan .keyword)
		"unique_conversations": map[string]interface{}{
			"cardinality": map[string]interface{}{
				"script": map[string]interface{}{
					"source": "doc['source.ip'].value + '-' + doc['destination.ip'].value",
				},
			},
		},
		// network.bytes: ECS field langsung, tidak perlu script
		"total_traffic": map[string]interface{}{
			"sum": map[string]interface{}{"field": "network.bytes"},
		},
	}

	buildQuery := func(gte, lte string) map[string]interface{} {
		return map[string]interface{}{
			"query": map[string]interface{}{
				"bool": map[string]interface{}{
					"filter": baseFilter(gte, lte),
				},
			},
			"size": 0,
			"aggs": statsAgg,
		}
	}

	resCurr, err := r.executeQuery(ctx, buildQuery(trToGte(tr), "now"), indexSuricata)
	if err != nil {
		return nil, err
	}
	resPrev, err := r.executeQuery(ctx, buildQuery(prevGte, prevLte), indexSuricata)
	if err != nil {
		return nil, err
	}

	aggs, err := safeAggs(resCurr)
	if err != nil {
		return nil, fmt.Errorf("GetStats current: %w", err)
	}
	prevAggs, err := safeAggs(resPrev)
	if err != nil {
		return nil, fmt.Errorf("GetStats previous: %w", err)
	}

	totalHosts := int64(getMetricValue(aggs, "unique_hosts"))
	totalConversations := int64(getMetricValue(aggs, "unique_conversations"))
	totalTraffic := int64(getMetricValue(aggs, "total_traffic"))

	prevHosts := int64(getMetricValue(prevAggs, "unique_hosts"))
	prevConversations := int64(getMetricValue(prevAggs, "unique_conversations"))
	prevTraffic := int64(getMetricValue(prevAggs, "total_traffic"))

	avgBytesPerHost := int64(0)
	if totalHosts > 0 {
		avgBytesPerHost = totalTraffic / totalHosts
	}
	prevAvgBytes := int64(0)
	if prevHosts > 0 {
		prevAvgBytes = prevTraffic / prevHosts
	}

	return &model.TopTalkerStats{
		TotalHosts:          totalHosts,
		TotalConversations:  totalConversations,
		TotalTrafficBytes:   totalTraffic,
		AvgBytesPerHost:     avgBytesPerHost,
		TotalHostsChange:    totalHosts - prevHosts,
		ConversationsChange: totalConversations - prevConversations,
		TrafficChange:       totalTraffic - prevTraffic,
		AvgBytesChange:      avgBytesPerHost - prevAvgBytes,
	}, nil
}

// ─── Top Talkers By Bytes ─────────────────────────────────────────────────────

func (r *TopTalkerRepositoryImpl) GetTopTalkersByBytes(ctx context.Context, tr model.TimeRange, topN int) ([]model.TopHost, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"hosts": map[string]interface{}{
				"terms": map[string]interface{}{
					// source.ip: type ip, langsung tanpa .keyword
					"field": "source.ip",
					"size":  topN,
					"order": map[string]interface{}{"total_bytes": "desc"},
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
					// source.bytes = outbound (client→server)
					"bytes_sent": map[string]interface{}{
						"sum": map[string]interface{}{"field": "source.bytes"},
					},
					// destination.bytes = inbound (server→client)
					"bytes_received": map[string]interface{}{
						"sum": map[string]interface{}{"field": "destination.bytes"},
					},
					"connections": map[string]interface{}{
						"value_count": map[string]interface{}{"field": "event.id"},
					},
					"sample_doc": map[string]interface{}{
						"top_hits": map[string]interface{}{
							"size": 1,
							"_source": map[string]interface{}{
								"includes": []string{"observer.hostname", "observer.name"},
							},
						},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{"field": "network.bytes"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	aggs, err := safeAggs(result)
	if err != nil {
		return nil, fmt.Errorf("GetTopTalkersByBytes: %w", err)
	}

	totalTraffic := getMetricValue(aggs, "total_traffic")
	buckets := extractBuckets(result, "hosts")
	hosts := make([]model.TopHost, 0, len(buckets))

	for i, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		ip := getString(bucket, "key")
		totalBytes := int64(getMetricValue(bucket, "total_bytes"))
		bytesSent := int64(getMetricValue(bucket, "bytes_sent"))
		bytesReceived := int64(getMetricValue(bucket, "bytes_received"))
		connections := int64(getMetricValue(bucket, "connections"))
		hostname := extractHostname(bucket, ip)

		trafficPercent := 0.0
		if totalTraffic > 0 {
			trafficPercent = float64(totalBytes) / totalTraffic * 100
		}

		hostType := "External"
		if isInternalIP(ip) {
			hostType = "Internal"
		}

		hosts = append(hosts, model.TopHost{
			Rank:           i + 1,
			IPAddress:      ip,
			Hostname:       hostname,
			TotalBytes:     totalBytes,
			BytesSent:      bytesSent,
			BytesReceived:  bytesReceived,
			Connections:    connections,
			TrafficPercent: roundTo(trafficPercent, 1),
			HostType:       hostType,
		})
	}
	return hosts, nil
}

// ─── Top Talkers By Connections ───────────────────────────────────────────────

func (r *TopTalkerRepositoryImpl) GetTopTalkersByConnections(ctx context.Context, tr model.TimeRange, topN int) ([]model.TopHost, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"hosts": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip",
					"size":  topN,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
					"bytes_sent": map[string]interface{}{
						"sum": map[string]interface{}{"field": "source.bytes"},
					},
					"bytes_received": map[string]interface{}{
						"sum": map[string]interface{}{"field": "destination.bytes"},
					},
					"sample_doc": map[string]interface{}{
						"top_hits": map[string]interface{}{
							"size": 1,
							"_source": map[string]interface{}{
								"includes": []string{"observer.hostname", "observer.name"},
							},
						},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{"field": "network.bytes"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	aggs, err := safeAggs(result)
	if err != nil {
		return nil, fmt.Errorf("GetTopTalkersByConnections: %w", err)
	}

	totalTraffic := getMetricValue(aggs, "total_traffic")
	buckets := extractBuckets(result, "hosts")
	hosts := make([]model.TopHost, 0, len(buckets))

	for i, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		ip := getString(bucket, "key")
		totalBytes := int64(getMetricValue(bucket, "total_bytes"))
		bytesSent := int64(getMetricValue(bucket, "bytes_sent"))
		bytesReceived := int64(getMetricValue(bucket, "bytes_received"))
		connections := int64(getFloat(bucket, "doc_count"))
		hostname := extractHostname(bucket, ip)

		trafficPercent := 0.0
		if totalTraffic > 0 {
			trafficPercent = float64(totalBytes) / totalTraffic * 100
		}

		hostType := "External"
		if isInternalIP(ip) {
			hostType = "Internal"
		}

		hosts = append(hosts, model.TopHost{
			Rank:           i + 1,
			IPAddress:      ip,
			Hostname:       hostname,
			TotalBytes:     totalBytes,
			BytesSent:      bytesSent,
			BytesReceived:  bytesReceived,
			Connections:    connections,
			TrafficPercent: roundTo(trafficPercent, 1),
			HostType:       hostType,
		})
	}
	return hosts, nil
}

// ─── Top Conversations ────────────────────────────────────────────────────────
// Script terms pada type ip: gunakan doc['field'].value (bukan doc['field.keyword'].value)

func (r *TopTalkerRepositoryImpl) GetTopConversations(ctx context.Context, tr model.TimeRange, topN int) ([]model.Conversation, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"conversations": map[string]interface{}{
				"terms": map[string]interface{}{
					// Script pada type ip: doc['source.ip'].value (bukan .keyword)
					"script": map[string]interface{}{
						"source": "doc['source.ip'].value + '|' + doc['destination.ip'].value",
					},
					"size":  topN,
					"order": map[string]interface{}{"total_bytes": "desc"},
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
					"sample": map[string]interface{}{
						"top_hits": map[string]interface{}{
							"size": 1,
							"_source": map[string]interface{}{
								"includes": []string{"network.transport", "source.port", "destination.port", "event.duration"},
							},
						},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{"field": "network.bytes"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	aggs, err := safeAggs(result)
	if err != nil {
		return nil, fmt.Errorf("GetTopConversations: %w", err)
	}

	totalTraffic := getMetricValue(aggs, "total_traffic")
	buckets := extractBuckets(result, "conversations")
	conversations := make([]model.Conversation, 0, len(buckets))

	for i, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		key := getString(bucket, "key")
		parts := strings.Split(key, "|")
		if len(parts) != 2 {
			continue
		}

		totalBytes := int64(getMetricValue(bucket, "total_bytes"))
		packets := int64(getFloat(bucket, "doc_count"))

		trafficPercent := 0.0
		if totalTraffic > 0 {
			trafficPercent = float64(totalBytes) / totalTraffic * 100
		}

		// Parse protocol dan duration dari sample doc
		protocol := "tcp"
		duration := 0.0
		if sample, ok := bucket["sample"].(map[string]interface{}); ok {
			if hits, ok := sample["hits"].(map[string]interface{}); ok {
				if hitArr, ok := hits["hits"].([]interface{}); ok && len(hitArr) > 0 {
					if src, ok := hitArr[0].(map[string]interface{})["_source"].(map[string]interface{}); ok {
						if net, ok := src["network"].(map[string]interface{}); ok {
							if trans, ok := net["transport"].(string); ok && trans != "" {
								protocol = trans
							}
						}
						// event.duration: nanoseconds → seconds
						if ev, ok := src["event"].(map[string]interface{}); ok {
							if dur, ok := ev["duration"].(float64); ok {
								duration = dur / 1_000_000_000.0
							}
						}
					}
				}
			}
		}

		conversations = append(conversations, model.Conversation{
			Rank:           i + 1,
			SourceIP:       parts[0],
			SourceHostname: parts[0],
			DestIP:         parts[1],
			DestHostname:   parts[1],
			TotalBytes:     totalBytes,
			Packets:        packets,
			Duration:       roundTo(duration, 2),
			Protocol:       protocol,
			TrafficPercent: roundTo(trafficPercent, 1),
		})
	}
	return conversations, nil
}

// ─── Timeline ─────────────────────────────────────────────────────────────────

func (r *TopTalkerRepositoryImpl) GetTimeline(ctx context.Context, tr model.TimeRange) ([]model.TopTalkerTimeline, error) {
	intervalKey, intervalValue := histogramInterval(tr)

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
					"field":         "@timestamp",
					intervalKey:     intervalValue,
					"time_zone":     "Asia/Jakarta",
					"min_doc_count": 0,
				},
				"aggs": map[string]interface{}{
					"top_host": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.ip",
							"size":  1,
							"order": map[string]interface{}{"total_bytes": "desc"},
						},
						"aggs": map[string]interface{}{
							"total_bytes": map[string]interface{}{
								"sum": map[string]interface{}{"field": "network.bytes"},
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

	buckets := extractBuckets(result, "timeline")
	timeline := make([]model.TopTalkerTimeline, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		timestamp := getString(bucket, "key_as_string")
		if timestamp == "" {
			ts := int64(getFloat(bucket, "key"))
			timestamp = time.Unix(ts/1000, 0).Format(time.RFC3339)
		}

		host := "none"
		bts := int64(0)
		if topHost, ok := bucket["top_host"].(map[string]interface{}); ok {
			if hBuckets, ok := topHost["buckets"].([]interface{}); ok && len(hBuckets) > 0 {
				if hb, ok := hBuckets[0].(map[string]interface{}); ok {
					host = getString(hb, "key")
					bts = int64(getMetricValue(hb, "total_bytes"))
				}
			}
		}

		timeline = append(timeline, model.TopTalkerTimeline{
			Timestamp: timestamp,
			TopHost:   host,
			Bytes:     bts,
		})
	}
	return timeline, nil
}

// ─── Protocol Breakdown ───────────────────────────────────────────────────────
// network.transport: ECS keyword field (sebelumnya `proto`)

func (r *TopTalkerRepositoryImpl) GetProtocolBreakdown(ctx context.Context, tr model.TimeRange) ([]model.ProtocolBreakdown, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"protocols": map[string]interface{}{
				"terms": map[string]interface{}{
					// network.transport: keyword, tidak butuh .keyword
					"field": "network.transport",
					"size":  10,
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
					"unique_hosts": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "source.ip"},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{"field": "network.bytes"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	aggs, err := safeAggs(result)
	if err != nil {
		return nil, fmt.Errorf("GetProtocolBreakdown: %w", err)
	}

	totalTraffic := getMetricValue(aggs, "total_traffic")
	buckets := extractBuckets(result, "protocols")
	protocols := make([]model.ProtocolBreakdown, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		protocol := getString(bucket, "key")
		if protocol == "" {
			protocol = "unknown"
		}
		bts := int64(getMetricValue(bucket, "total_bytes"))
		connections := int64(getFloat(bucket, "doc_count"))
		hosts := int64(getMetricValue(bucket, "unique_hosts"))

		trafficPercent := 0.0
		if totalTraffic > 0 {
			trafficPercent = float64(bts) / totalTraffic * 100
		}

		protocols = append(protocols, model.ProtocolBreakdown{
			Protocol:       protocol,
			Bytes:          bts,
			Packets:        connections,
			Connections:    hosts,
			TrafficPercent: roundTo(trafficPercent, 1),
		})
	}
	return protocols, nil
}

// ─── Host Categories ──────────────────────────────────────────────────────────
// Gunakan internalIPFilter() — prefix pada type ip tidak bekerja

func (r *TopTalkerRepositoryImpl) GetHostCategories(ctx context.Context, tr model.TimeRange) ([]model.HostCategory, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"internal_hosts": map[string]interface{}{
				"filter": internalIPFilter("source.ip"),
				"aggs": map[string]interface{}{
					"hosts": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "source.ip"},
					},
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
			"external_hosts": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"must_not": []interface{}{internalIPFilter("source.ip")},
					},
				},
				"aggs": map[string]interface{}{
					"hosts": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "source.ip"},
					},
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{"field": "network.bytes"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	aggs, err := safeAggs(result)
	if err != nil {
		return nil, fmt.Errorf("GetHostCategories: %w", err)
	}

	totalTraffic := getMetricValue(aggs, "total_traffic")
	categories := make([]model.HostCategory, 0, 2)

	for _, catName := range []string{"internal_hosts", "external_hosts"} {
		label := "Internal"
		if catName == "external_hosts" {
			label = "External"
		}
		if cat, ok := aggs[catName].(map[string]interface{}); ok {
			hostCount := int64(getMetricValue(cat, "hosts"))
			bts := int64(getMetricValue(cat, "total_bytes"))
			percent := 0.0
			if totalTraffic > 0 {
				percent = float64(bts) / totalTraffic * 100
			}
			categories = append(categories, model.HostCategory{
				Category:       label,
				HostCount:      hostCount,
				TotalBytes:     bts,
				TrafficPercent: roundTo(percent, 1),
			})
		}
	}
	return categories, nil
}

// ─── Traffic Direction ────────────────────────────────────────────────────────

func (r *TopTalkerRepositoryImpl) GetTrafficDirection(ctx context.Context, tr model.TimeRange, topN int) ([]model.TrafficDirection, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": baseFilter(trToGte(tr), "now"),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"hosts": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip",
					"size":  topN,
					"order": map[string]interface{}{"total_bytes": "desc"},
				},
				"aggs": map[string]interface{}{
					// source.bytes = outbound (client → server)
					"outbound": map[string]interface{}{
						"sum": map[string]interface{}{"field": "source.bytes"},
					},
					// destination.bytes = inbound (server → client)
					"inbound": map[string]interface{}{
						"sum": map[string]interface{}{"field": "destination.bytes"},
					},
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "hosts")
	directions := make([]model.TrafficDirection, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		host := getString(bucket, "key")
		outbound := int64(getMetricValue(bucket, "outbound"))
		inbound := int64(getMetricValue(bucket, "inbound"))
		total := int64(getMetricValue(bucket, "total_bytes"))

		inboundPct := 0.0
		outboundPct := 0.0
		if total > 0 {
			inboundPct = float64(inbound) / float64(total) * 100
			outboundPct = float64(outbound) / float64(total) * 100
		}

		directions = append(directions, model.TrafficDirection{
			Host:            host,
			InboundBytes:    inbound,
			OutboundBytes:   outbound,
			TotalBytes:      total,
			InboundPercent:  roundTo(inboundPct, 1),
			OutboundPercent: roundTo(outboundPct, 1),
		})
	}
	return directions, nil
}

// ─── Geographic Distribution ──────────────────────────────────────────────────
// destination.geo.country_name: ECS GeoIP field, keyword type

func (r *TopTalkerRepositoryImpl) GetGeographicDistribution(ctx context.Context, tr model.TimeRange) ([]model.GeographicDistribution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": append(baseFilter(trToGte(tr), "now"),
					map[string]interface{}{
						"exists": map[string]interface{}{"field": "destination.geo.country_name"},
					},
				),
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"countries": map[string]interface{}{
				"terms": map[string]interface{}{
					// ECS GeoIP field: keyword type
					"field": "destination.geo.country_name",
					"size":  10,
				},
				"aggs": map[string]interface{}{
					"hosts": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "source.ip"},
					},
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{"field": "network.bytes"},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{"field": "network.bytes"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, indexSuricata)
	if err != nil {
		return nil, err
	}

	aggs, err := safeAggs(result)
	if err != nil {
		return nil, fmt.Errorf("GetGeographicDistribution: %w", err)
	}

	totalTraffic := getMetricValue(aggs, "total_traffic")
	buckets := extractBuckets(result, "countries")
	distribution := make([]model.GeographicDistribution, 0, len(buckets))

	for _, b := range buckets {
		bucket, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		country := getString(bucket, "key")
		if country == "" {
			country = "Unknown"
		}
		hostCount := int64(getMetricValue(bucket, "hosts"))
		bts := int64(getMetricValue(bucket, "total_bytes"))

		trafficPercent := 0.0
		if totalTraffic > 0 {
			trafficPercent = float64(bts) / totalTraffic * 100
		}

		distribution = append(distribution, model.GeographicDistribution{
			Country:        country,
			HostCount:      hostCount,
			TotalBytes:     bts,
			TrafficPercent: roundTo(trafficPercent, 1),
		})
	}
	return distribution, nil
}

// ─── OpenSearch client ────────────────────────────────────────────────────────

func (r *TopTalkerRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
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

func safeAggs(result map[string]interface{}) (map[string]interface{}, error) {
	aggs, ok := result["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no aggregations key in response")
	}
	return aggs, nil
}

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

func getString(m map[string]interface{}, key string) string {
	v, _ := m[key].(string)
	return v
}

func getMetricValue(bucket map[string]interface{}, metricName string) float64 {
	metric, ok := bucket[metricName].(map[string]interface{})
	if !ok {
		return 0
	}
	return getFloat(metric, "value")
}

func roundTo(val float64, precision int) float64 {
	ratio := 1.0
	for i := 0; i < precision; i++ {
		ratio *= 10
	}
	return float64(int(val*ratio+0.5)) / ratio
}

// extractHostname mencoba membaca hostname dari sample_doc top_hits aggregation.
// Fallback ke IP jika tidak ada.
func extractHostname(bucket map[string]interface{}, ip string) string {
	th, ok := bucket["sample_doc"].(map[string]interface{})
	if !ok {
		return ip
	}
	hits, ok := th["hits"].(map[string]interface{})
	if !ok {
		return ip
	}
	hitArr, ok := hits["hits"].([]interface{})
	if !ok || len(hitArr) == 0 {
		return ip
	}
	src, _ := hitArr[0].(map[string]interface{})["_source"].(map[string]interface{})
	if src == nil {
		return ip
	}
	if obs, ok := src["observer"].(map[string]interface{}); ok {
		if hn, ok := obs["hostname"].(string); ok && hn != "" && hn != "unknown" {
			return hn
		}
		if name, ok := obs["name"].(string); ok && name != "" && name != "unknown" {
			return name
		}
	}
	return ip
}
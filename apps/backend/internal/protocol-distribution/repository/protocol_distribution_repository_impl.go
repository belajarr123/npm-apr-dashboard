package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/protocol-distribution/model"
)

type ProtocolDistributionRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewProtocolDistributionRepository(osClient *opensearch.Client) ProtocolDistributionRepository {
	return &ProtocolDistributionRepositoryImpl{osClient: osClient}
}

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

func histogramInterval(tr model.TimeRange) string {
	switch tr {
	case model.TimeRange1H:
		return "5m"
	case model.TimeRange6H:
		return "15m"
	case model.TimeRange24H:
		return "1h"
	case model.TimeRange7D:
		return "6h"
	case model.TimeRange30D:
		return "1d"
	default:
		return "5m"
	}
}

func (r *ProtocolDistributionRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, indices []string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("error encoding query: %w", err)
	}

	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex(indices...),
		r.osClient.Search.WithBody(&buf),
		r.osClient.Search.WithIgnoreUnavailable(true),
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

func (r *ProtocolDistributionRepositoryImpl) GetStats(ctx context.Context, tr model.TimeRange) (*model.ProtocolStats, error) {
	prevGte, prevLte := trPrevBounds(tr)

	queryCurrent := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"protocols": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "network.transport",
					"size":  50,
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
				},
			},
			"app_layer_protocols": map[string]interface{}{
				"filter": map[string]interface{}{
					"exists": map[string]interface{}{
						"field": "http.request.method",
					},
				},
				"aggs": map[string]interface{}{
					"bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
				},
			},
			"encrypted_traffic": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"should": []interface{}{
							map[string]interface{}{
								"term": map[string]interface{}{"destination.port": 443},
							},
							map[string]interface{}{
								"term": map[string]interface{}{"destination.port": 22},
							},
							map[string]interface{}{
								"exists": map[string]interface{}{"field": "tls.version"},
							},
						},
					},
				},
				"aggs": map[string]interface{}{
					"bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{
					"field":   "network.bytes",
					"missing": 0,
				},
			},
		},
	}

	queryPrev := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": prevGte, "lte": prevLte},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"encrypted_traffic": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"should": []interface{}{
							map[string]interface{}{
								"term": map[string]interface{}{"destination.port": 443},
							},
							map[string]interface{}{
								"term": map[string]interface{}{"destination.port": 22},
							},
							map[string]interface{}{
								"exists": map[string]interface{}{"field": "tls.version"},
							},
						},
					},
				},
				"aggs": map[string]interface{}{
					"bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{
					"field":   "network.bytes",
					"missing": 0,
				},
			},
		},
	}

	resCurr, err := r.executeQuery(ctx, queryCurrent, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	resPrev, err := r.executeQuery(ctx, queryPrev, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	aggsCurr := resCurr["aggregations"].(map[string]interface{})
	aggsPrev := resPrev["aggregations"].(map[string]interface{})

	totalTraffic := getMetricValue(aggsCurr, "total_traffic")
	appLayerBytes := int64(0)
	if appLayer, ok := aggsCurr["app_layer_protocols"].(map[string]interface{}); ok {
		appLayerBytes = int64(getMetricValue(appLayer, "bytes"))
	}

	encryptedBytes := int64(0)
	if encrypted, ok := aggsCurr["encrypted_traffic"].(map[string]interface{}); ok {
		encryptedBytes = int64(getMetricValue(encrypted, "bytes"))
	}

	prevEncryptedBytes := int64(0)
	if encrypted, ok := aggsPrev["encrypted_traffic"].(map[string]interface{}); ok {
		prevEncryptedBytes = int64(getMetricValue(encrypted, "bytes"))
	}

	prevTotalTraffic := getMetricValue(aggsPrev, "total_traffic")

	encryptedPercent := 0.0
	if totalTraffic > 0 {
		encryptedPercent = float64(encryptedBytes) / totalTraffic * 100
	}

	prevEncryptedPercent := 0.0
	if prevTotalTraffic > 0 {
		prevEncryptedPercent = float64(prevEncryptedBytes) / prevTotalTraffic * 100
	}

	appPercent := 0.0
	if totalTraffic > 0 {
		appPercent = float64(appLayerBytes) / totalTraffic * 100
	}

	protocolBuckets := extractBuckets(resCurr, "protocols")
	dominantProtocol := "TCP"
	dominantBytes := int64(0)
	activeProtocols := len(protocolBuckets)

	for _, b := range protocolBuckets {
		bucket := b.(map[string]interface{})
		proto := getString(bucket, "key")
		bytes := int64(getMetricValue(bucket, "total_bytes"))

		if bytes > dominantBytes {
			dominantBytes = bytes
			dominantProtocol = proto
		}
	}

	dominantPercent := 0.0
	if totalTraffic > 0 {
		dominantPercent = float64(dominantBytes) / totalTraffic * 100
	}

	return &model.ProtocolStats{
		DominantProtocol:   dominantProtocol,
		DominantPercent:    roundTo(dominantPercent, 1),
		ActiveProtocols:    activeProtocols,
		ApplicationPercent: roundTo(appPercent, 1),
		EncryptedPercent:   roundTo(encryptedPercent, 1),
		EncryptedChange:    roundTo(encryptedPercent-prevEncryptedPercent, 1),
	}, nil
}

func (r *ProtocolDistributionRepositoryImpl) GetProtocolDistribution(ctx context.Context, tr model.TimeRange) ([]model.ProtocolDistribution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"protocols": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "network.transport",
					"size":  20,
				},
				"aggs": map[string]interface{}{
					"bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
					"packets": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.packets",
							"missing": 0,
						},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{
					"field":   "network.bytes",
					"missing": 0,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	totalTraffic := getMetricValue(aggs, "total_traffic")

	buckets := extractBuckets(result, "protocols")
	distribution := make([]model.ProtocolDistribution, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		protocol := getString(bucket, "key")
		bytes := int64(getMetricValue(bucket, "bytes"))
		packets := int64(getMetricValue(bucket, "packets"))

		trafficPercent := 0.0
		if totalTraffic > 0 {
			trafficPercent = float64(bytes) / totalTraffic * 100
		}

		distribution = append(distribution, model.ProtocolDistribution{
			Protocol:       protocol,
			Bytes:          bytes,
			Packets:        packets,
			TrafficPercent: roundTo(trafficPercent, 1),
		})
	}

	return distribution, nil
}

func (r *ProtocolDistributionRepositoryImpl) GetProtocolTrends(ctx context.Context, tr model.TimeRange) ([]model.ProtocolTrend, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":          "@timestamp",
					"fixed_interval": histogramInterval(tr),
					"min_doc_count":  0,
				},
				"aggs": map[string]interface{}{
					"protocols": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "network.transport",
							"size":  10,
						},
						"aggs": map[string]interface{}{
							"bytes": map[string]interface{}{
								"sum": map[string]interface{}{
									"field":   "network.bytes",
									"missing": 0,
								},
							},
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	buckets := extractBuckets(result, "timeline")
	trends := make([]model.ProtocolTrend, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		timestamp := bucket["key_as_string"].(string)

		protocolMap := make(map[string]int64)
		protoBuckets := []interface{}{}
		if protoAgg, ok := bucket["protocols"].(map[string]interface{}); ok {
			if pb, ok := protoAgg["buckets"].([]interface{}); ok {
				protoBuckets = pb
			}
		}

		for _, pb := range protoBuckets {
			protoBucket := pb.(map[string]interface{})
			protocol := getString(protoBucket, "key")
			bytes := int64(getMetricValue(protoBucket, "bytes"))
			protocolMap[protocol] = bytes
		}

		trends = append(trends, model.ProtocolTrend{
			Timestamp: timestamp,
			Protocols: protocolMap,
		})
	}

	return trends, nil
}

func (r *ProtocolDistributionRepositoryImpl) GetProtocolDetails(ctx context.Context, tr model.TimeRange) ([]model.ProtocolDetail, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"protocols": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "network.transport",
					"size":  20,
				},
				"aggs": map[string]interface{}{
					"bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
					"packets": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.packets",
							"missing": 0,
						},
					},
					"connections": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "network.community_id",
						},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{
					"field":   "network.bytes",
					"missing": 0,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	totalTraffic := getMetricValue(aggs, "total_traffic")

	buckets := extractBuckets(result, "protocols")
	details := make([]model.ProtocolDetail, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		protocol := getString(bucket, "key")
		bytes := int64(getMetricValue(bucket, "bytes"))
		packets := int64(getMetricValue(bucket, "packets"))
		connections := int64(getMetricValue(bucket, "connections"))

		trafficPercent := 0.0
		if totalTraffic > 0 {
			trafficPercent = float64(bytes) / totalTraffic * 100
		}

		avgPacketSize := int64(0)
		if packets > 0 {
			avgPacketSize = bytes / packets
		}

		layer := "Transport"
		status := "active"
		trend := "stable"

		details = append(details, model.ProtocolDetail{
			Protocol:       protocol,
			Layer:          layer,
			TrafficVolume:  bytes,
			Packets:        packets,
			Connections:    connections,
			TrafficPercent: roundTo(trafficPercent, 1),
			AvgPacketSize:  avgPacketSize,
			Status:         status,
			Trend:          trend,
		})
	}

	return details, nil
}

func (r *ProtocolDistributionRepositoryImpl) GetLayerDistribution(ctx context.Context, tr model.TimeRange) ([]model.LayerDistribution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"transport_layer": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "network.transport",
					"size":  10,
				},
				"aggs": map[string]interface{}{
					"bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
				},
			},
			"application_layer": map[string]interface{}{
				"filter": map[string]interface{}{
					"exists": map[string]interface{}{
						"field": "http.request.method",
					},
				},
				"aggs": map[string]interface{}{
					"bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{
					"field":   "network.bytes",
					"missing": 0,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	totalTraffic := getMetricValue(aggs, "total_traffic")

	layers := make([]model.LayerDistribution, 0)

	transportBytes := int64(0)
	transportProtocols := []string{}
	buckets := extractBuckets(result, "transport_layer")
	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		proto := getString(bucket, "key")
		bytes := int64(getMetricValue(bucket, "bytes"))
		transportBytes += bytes
		transportProtocols = append(transportProtocols, proto)
	}

	transportPercent := 0.0
	if totalTraffic > 0 {
		transportPercent = float64(transportBytes) / totalTraffic * 100
	}

	layers = append(layers, model.LayerDistribution{
		Layer:          "Transport",
		LayerNumber:    "L4",
		LayerName:      "Transport Layer",
		Protocols:      fmt.Sprintf("%v", transportProtocols),
		TrafficVolume:  transportBytes,
		TrafficPercent: roundTo(transportPercent, 1),
	})

	appBytes := int64(0)
	if appLayer, ok := aggs["application_layer"].(map[string]interface{}); ok {
		appBytes = int64(getMetricValue(appLayer, "bytes"))
	}

	appPercent := 0.0
	if totalTraffic > 0 {
		appPercent = float64(appBytes) / totalTraffic * 100
	}

	layers = append(layers, model.LayerDistribution{
		Layer:          "Application",
		LayerNumber:    "L7",
		LayerName:      "Application Layer",
		Protocols:      "HTTP, HTTPS, DNS, etc",
		TrafficVolume:  appBytes,
		TrafficPercent: roundTo(appPercent, 1),
	})

	return layers, nil
}

func (r *ProtocolDistributionRepositoryImpl) GetApplicationProtocols(ctx context.Context, tr model.TimeRange) ([]model.ApplicationProtocol, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"app_ports": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "destination.port",
					"size":  20,
				},
				"aggs": map[string]interface{}{
					"bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{
					"field":   "network.bytes",
					"missing": 0,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	totalTraffic := getMetricValue(aggs, "total_traffic")

	portInfo := map[int]struct {
		name      string
		icon      string
		encrypted bool
		port      string
	}{
		443:   {"HTTPS/SSL", "🔒", true, "TCP/443"},
		80:    {"HTTP", "🌐", false, "TCP/80"},
		53:    {"DNS", "🔍", false, "UDP/53"},
		25:    {"SMTP", "📧", false, "TCP/25"},
		21:    {"FTP", "📁", false, "TCP/21"},
		67:    {"DHCP", "⚙️", false, "UDP/67"},
		22:    {"SSH", "🔑", true, "TCP/22"},
		3306:  {"MySQL", "🗄️", false, "TCP/3306"},
		5432:  {"PostgreSQL", "🗄️", false, "TCP/5432"},
		1433:  {"SQL Server", "🗄️", false, "TCP/1433"},
		27017: {"MongoDB", "🗄️", false, "TCP/27017"},
		6379:  {"Redis", "💾", false, "TCP/6379"},
		8080:  {"HTTP Alt", "🌐", false, "TCP/8080"},
		8443:  {"HTTPS Alt", "🔒", true, "TCP/8443"},
	}

	buckets := extractBuckets(result, "app_ports")
	protocols := make([]model.ApplicationProtocol, 0)

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		port := int(getFloat(bucket, "key"))
		bytes := int64(getMetricValue(bucket, "bytes"))

		info, exists := portInfo[port]
		if !exists {
			info = struct {
				name      string
				icon      string
				encrypted bool
				port      string
			}{
				name:      fmt.Sprintf("Port %d", port),
				icon:      "🔌",
				encrypted: false,
				port:      fmt.Sprintf("TCP/%d", port),
			}
		}

		trafficPercent := 0.0
		if totalTraffic > 0 {
			trafficPercent = float64(bytes) / totalTraffic * 100
		}

		protocols = append(protocols, model.ApplicationProtocol{
			Name:           info.name,
			Port:           info.port,
			TrafficVolume:  bytes,
			TrafficPercent: roundTo(trafficPercent, 1),
			Encrypted:      info.encrypted,
			Icon:           info.icon,
		})
	}

	return protocols, nil
}

func (r *ProtocolDistributionRepositoryImpl) GetEncryptionStatus(ctx context.Context, tr model.TimeRange) ([]model.EncryptionStatus, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": trToGte(tr), "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"encrypted": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"should": []interface{}{
							map[string]interface{}{"term": map[string]interface{}{"destination.port": 22}},
							map[string]interface{}{"term": map[string]interface{}{"destination.port": 443}},
							map[string]interface{}{"exists": map[string]interface{}{"field": "tls.version"}},
						},
					},
				},
				"aggs": map[string]interface{}{
					"bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
				},
			},
			"plain": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"should": []interface{}{
							map[string]interface{}{"term": map[string]interface{}{"destination.port": 80}},
							map[string]interface{}{"term": map[string]interface{}{"destination.port": 21}},
							map[string]interface{}{
								"bool": map[string]interface{}{
									"must": []interface{}{
										map[string]interface{}{"exists": map[string]interface{}{"field": "http.request.method"}},
										map[string]interface{}{
											"bool": map[string]interface{}{
												"must_not": []interface{}{
													map[string]interface{}{"exists": map[string]interface{}{"field": "tls.version"}},
												},
											},
										},
									},
								},
							},
						},
					},
				},
				"aggs": map[string]interface{}{
					"bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field":   "network.bytes",
							"missing": 0,
						},
					},
				},
			},
			"total_traffic": map[string]interface{}{
				"sum": map[string]interface{}{
					"field":   "network.bytes",
					"missing": 0,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, []string{"ndr-suricata-*", "ndr-zeek-*"})
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	totalTraffic := getMetricValue(aggs, "total_traffic")

	status := make([]model.EncryptionStatus, 0, 3)

	if encrypted, ok := aggs["encrypted"].(map[string]interface{}); ok {
		bytes := int64(getMetricValue(encrypted, "bytes"))
		percent := 0.0
		if totalTraffic > 0 {
			percent = float64(bytes) / totalTraffic * 100
		}

		status = append(status, model.EncryptionStatus{
			Status:         "Encrypted",
			TrafficVolume:  bytes,
			TrafficPercent: roundTo(percent, 1),
		})
	}

	if plain, ok := aggs["plain"].(map[string]interface{}); ok {
		bytes := int64(getMetricValue(plain, "bytes"))
		percent := 0.0
		if totalTraffic > 0 {
			percent = float64(bytes) / totalTraffic * 100
		}

		status = append(status, model.EncryptionStatus{
			Status:         "Plain Text",
			TrafficVolume:  bytes,
			TrafficPercent: roundTo(percent, 1),
		})
	}

	encBytes := int64(0)
	plainBytes := int64(0)
	if len(status) > 0 {
		encBytes = status[0].TrafficVolume
	}
	if len(status) > 1 {
		plainBytes = status[1].TrafficVolume
	}
	unknownBytes := int64(totalTraffic) - encBytes - plainBytes
	unknownPercent := 0.0
	if totalTraffic > 0 {
		unknownPercent = float64(unknownBytes) / totalTraffic * 100
	}

	status = append(status, model.EncryptionStatus{
		Status:         "Unknown",
		TrafficVolume:  unknownBytes,
		TrafficPercent: roundTo(unknownPercent, 1),
	})

	return status, nil
}

func (r *ProtocolDistributionRepositoryImpl) GetSecurityRecommendations(ctx context.Context, tr model.TimeRange) ([]model.SecurityRecommendation, error) {
	encStatus, err := r.GetEncryptionStatus(ctx, tr)
	if err != nil {
		return nil, err
	}

	recommendations := make([]model.SecurityRecommendation, 0)

	var httpBytes int64
	var encryptedPercent float64

	for _, status := range encStatus {
		if status.Status == "Encrypted" {
			encryptedPercent = status.TrafficPercent
		}
		if status.Status == "Plain Text" {
			httpBytes = status.TrafficVolume
		}
	}

	if httpBytes > 0 {
		httpGB := float64(httpBytes) / 1000000000
		recommendations = append(recommendations, model.SecurityRecommendation{
			Type:        "warning",
			Title:       "HTTP Usage Detected",
			Description: fmt.Sprintf("%.1f GB of unencrypted HTTP traffic detected. Consider migrating to HTTPS.", httpGB),
			Severity:    "medium",
		})
	}

	recommendations = append(recommendations, model.SecurityRecommendation{
		Type:        "info",
		Title:       "DNS over HTTPS",
		Description: "Consider implementing DNS over HTTPS (DoH) for enhanced privacy.",
		Severity:    "low",
	})

	if encryptedPercent > 70 {
		recommendations = append(recommendations, model.SecurityRecommendation{
			Type:        "success",
			Title:       "Good Encryption Ratio",
			Description: fmt.Sprintf("%.1f%% of traffic is encrypted. This is above industry average.", encryptedPercent),
			Severity:    "info",
		})
	} else if encryptedPercent < 50 {
		recommendations = append(recommendations, model.SecurityRecommendation{
			Type:        "warning",
			Title:       "Low Encryption Ratio",
			Description: fmt.Sprintf("Only %.1f%% of traffic is encrypted. Consider increasing encrypted traffic.", encryptedPercent),
			Severity:    "high",
		})
	}

	return recommendations, nil
}

func (r *ProtocolDistributionRepositoryImpl) GetProtocolDistributionData(ctx context.Context, tr model.TimeRange) (*model.ProtocolDistributionData, error) {
	stats, err := r.GetStats(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	distribution, err := r.GetProtocolDistribution(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("failed to get protocol distribution: %w", err)
	}

	trends, err := r.GetProtocolTrends(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("failed to get protocol trends: %w", err)
	}

	details, err := r.GetProtocolDetails(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("failed to get protocol details: %w", err)
	}

	layers, err := r.GetLayerDistribution(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("failed to get layer distribution: %w", err)
	}

	apps, err := r.GetApplicationProtocols(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("failed to get application protocols: %w", err)
	}

	encryption, err := r.GetEncryptionStatus(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("failed to get encryption status: %w", err)
	}

	recommendations, err := r.GetSecurityRecommendations(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("failed to get security recommendations: %w", err)
	}

	return &model.ProtocolDistributionData{
		Stats:                   *stats,
		ProtocolDistribution:    distribution,
		ProtocolTrends:          trends,
		ProtocolDetails:         details,
		LayerDistribution:       layers,
		ApplicationProtocols:    apps,
		EncryptionStatus:        encryption,
		SecurityRecommendations: recommendations,
		LastUpdate:              time.Now().Format(time.RFC3339),
	}, nil
}
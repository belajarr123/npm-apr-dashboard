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

	"backend/internal/geolocation/model"
)

type GeolocationRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewGeolocationRepository(osClient *opensearch.Client) GeolocationRepository {
	return &GeolocationRepositoryImpl{osClient: osClient}
}

// ─── GetGeoStats ─────────────────────────────────────────────────────────────
// Get overall geolocation statistics

func (r *GeolocationRepositoryImpl) GetGeoStats(ctx context.Context) (*model.GeoStats, error) {
	// Query for 24h stats
	query24h := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-24h",
					"lte": "now",
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"unique_countries": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.geo.country_iso_code",
				},
			},
			"country_list": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.geo.country_iso_code",
					"size":  300,
				},
			},
			"total_bytes": map[string]interface{}{
				"sum": map[string]interface{}{
					"field": "network.bytes",
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query24h, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	stats := &model.GeoStats{}
	
	// Total connections
	stats.Connections24h = extractTotalHits(result)
	stats.TotalConnections = stats.Connections24h

	// Unique countries
	if uc, ok := result["aggregations"].(map[string]interface{})["unique_countries"].(map[string]interface{}); ok {
		stats.UniqueCountries = int(aggFloat64(uc))
	}

	// Total traffic bytes
	if tb, ok := result["aggregations"].(map[string]interface{})["total_bytes"].(map[string]interface{}); ok {
		stats.TotalTrafficBytes = int64(aggFloat64(tb))
		stats.TotalTrafficGB = float64(stats.TotalTrafficBytes) / (1024 * 1024 * 1024)
	}

	// Get high-risk countries count
	riskCountries, err := r.GetRiskCountries(ctx, 100)
	if err == nil {
		highRisk := 0
		blocked := 0
		for _, rc := range riskCountries {
			if rc.RiskLevel == model.RiskLevelHigh || rc.RiskLevel == model.RiskLevelCritical {
				highRisk++
			}
			if rc.BlockedEvents > 0 {
				blocked++
			}
		}
		stats.HighRiskCountries = highRisk
		stats.BlockedCountries = blocked
	}

	// Anomalies (countries with unusual traffic patterns)
	stats.Anomalies = calculateAnomalies(result)

	return stats, nil
}

// ─── GetCountryTraffic ───────────────────────────────────────────────────────
// Get top countries by traffic volume

func (r *GeolocationRepositoryImpl) GetCountryTraffic(ctx context.Context, limit int) ([]model.CountryTraffic, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-24h",
					"lte": "now",
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_country": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.geo.country_iso_code",
					"size":  limit,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"country_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_name",
							"size":  1,
						},
					},
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "network.bytes",
						},
					},
					"unique_ips": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "source.ip",
						},
					},
					"avg_bytes": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "network.bytes",
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	buckets := result["aggregations"].(map[string]interface{})["by_country"].(map[string]interface{})["buckets"].([]interface{})

	// Hitung total dari semua bucket (bukan hits.total yang di-cap 10000 oleh OpenSearch)
	totalConnections := int64(0)
	for _, b := range buckets {
		totalConnections += int64(b.(map[string]interface{})["doc_count"].(float64))
	}

	countries := make([]model.CountryTraffic, 0, len(buckets))

	for i, b := range buckets {
		bucket := b.(map[string]interface{})
		connections := int64(bucket["doc_count"].(float64))
		countryCode := bucket["key"].(string)

		// Extract country name
		countryName := extractFirstBucketKey(bucket, "country_name")
		if countryName == "" {
			countryName = countryCode
		}

		// Extract traffic bytes
		trafficBytes := int64(0)
		if tb, ok := bucket["total_bytes"].(map[string]interface{}); ok {
			trafficBytes = int64(aggFloat64(tb))
		}

		// Extract unique IPs
		uniqueIPs := 0
		if ui, ok := bucket["unique_ips"].(map[string]interface{}); ok {
			uniqueIPs = int(aggFloat64(ui))
		}

		// Extract avg bytes
		avgBytes := int64(0)
		if ab, ok := bucket["avg_bytes"].(map[string]interface{}); ok {
			avgBytes = int64(aggFloat64(ab))
		}

		// Calculate percentage
		percentage := 0.0
		if totalConnections > 0 {
			percentage = (float64(connections) / float64(totalConnections)) * 100
		}

		// Determine risk level based on connections and known threat sources
		riskLevel := determineRiskLevel(countryCode, connections, uniqueIPs)

		countries = append(countries, model.CountryTraffic{
			Rank:         i + 1,
			Country:      countryName,
			CountryCode:  countryCode,
			Connections:  connections,
			TrafficBytes: trafficBytes,
			TrafficHuman: formatBytes(trafficBytes),
			UniqueIPs:    uniqueIPs,
			RiskLevel:    riskLevel,
			AvgBytes:     avgBytes,
			Percentage:   percentage,
		})
	}

	return countries, nil
}

// ─── GetRegionDistribution ───────────────────────────────────────────────────
// Get traffic distribution by geographic region

func (r *GeolocationRepositoryImpl) GetRegionDistribution(ctx context.Context) ([]model.RegionDistribution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-24h",
					"lte": "now",
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_continent": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.geo.continent_code",
					"size":  10,
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "network.bytes",
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	buckets := result["aggregations"].(map[string]interface{})["by_continent"].(map[string]interface{})["buckets"].([]interface{})

	// Mapping continent_code ke nama lengkap
	continentNames := map[string]string{
		"AS": "Asia",
		"EU": "Europe",
		"NA": "North America",
		"SA": "South America",
		"AF": "Africa",
		"OC": "Oceania",
		"AN": "Antarctica",
	}

	// Hitung total dari semua bucket
	totalConnections := int64(0)
	for _, b := range buckets {
		totalConnections += int64(b.(map[string]interface{})["doc_count"].(float64))
	}

	regions := make([]model.RegionDistribution, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		connections := int64(bucket["doc_count"].(float64))
		code := bucket["key"].(string)

		region := continentNames[code]
		if region == "" {
			region = code
		}
		if region == "" {
			region = "Unknown"
		}

		trafficBytes := int64(0)
		if tb, ok := bucket["total_bytes"].(map[string]interface{}); ok {
			trafficBytes = int64(aggFloat64(tb))
		}

		percentage := 0.0
		if totalConnections > 0 {
			percentage = (float64(connections) / float64(totalConnections)) * 100
		}

		regions = append(regions, model.RegionDistribution{
			Region:       region,
			Connections:  connections,
			Percentage:   percentage,
			TrafficBytes: trafficBytes,
		})
	}

	// Sort by connections descending
	sort.Slice(regions, func(i, j int) bool {
		return regions[i].Connections > regions[j].Connections
	})

	return regions, nil
}

// ─── GetTimeline ─────────────────────────────────────────────────────────────
// Get connection timeline data

func (r *GeolocationRepositoryImpl) GetTimeline(ctx context.Context, hours int) ([]model.GeoTimelinePoint, error) {
	interval := "1h"
	if hours <= 6 {
		interval = "15m"
	} else if hours <= 24 {
		interval = "1h"
	} else if hours <= 168 { // 7 days
		interval = "6h"
	} else {
		interval = "1d"
	}

	query := map[string]interface{}{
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
					"fixed_interval":    interval,
					"min_doc_count":     0,
					"extended_bounds": map[string]interface{}{
						"min": fmt.Sprintf("now-%dh", hours),
						"max": "now",
					},
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "network.bytes",
						},
					},
					"unique_ips": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "source.ip",
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	buckets := result["aggregations"].(map[string]interface{})["timeline"].(map[string]interface{})["buckets"].([]interface{})
	timeline := make([]model.GeoTimelinePoint, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		timestamp := time.UnixMilli(int64(bucket["key"].(float64)))
		connections := int64(bucket["doc_count"].(float64))

		trafficBytes := int64(0)
		if tb, ok := bucket["total_bytes"].(map[string]interface{}); ok {
			trafficBytes = int64(aggFloat64(tb))
		}

		uniqueIPs := 0
		if ui, ok := bucket["unique_ips"].(map[string]interface{}); ok {
			uniqueIPs = int(aggFloat64(ui))
		}

		timeline = append(timeline, model.GeoTimelinePoint{
			Timestamp:    timestamp,
			Connections:  connections,
			TrafficBytes: trafficBytes,
			UniqueIPs:    uniqueIPs,
		})
	}

	return timeline, nil
}

// ─── GetRiskCountries ────────────────────────────────────────────────────────
// Get countries with high-risk indicators

func (r *GeolocationRepositoryImpl) GetRiskCountries(ctx context.Context, limit int) ([]model.RiskCountry, error) {
	// Query for countries with threat events
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-24h",
								"lte": "now",
							},
						},
					},
				},
				"should": []interface{}{
					// event.severity bertipe long — Suricata: 1=high, 2=medium, 3=low
					map[string]interface{}{
						"range": map[string]interface{}{
							"event.severity": map[string]interface{}{
								"lte": 2, // severity 1 (high) dan 2 (medium)
							},
						},
					},
					map[string]interface{}{
						"term": map[string]interface{}{
							"event.outcome": "failure",
						},
					},
				},
				"minimum_should_match": 1,
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_country": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.geo.country_iso_code",
					"size":  limit,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"country_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_name",
							"size":  1,
						},
					},
					"blocked": map[string]interface{}{
						"filter": map[string]interface{}{
							"term": map[string]interface{}{
								"event.outcome": "failure",
							},
						},
					},
					"severity_breakdown": map[string]interface{}{
						"range": map[string]interface{}{
							"field": "event.severity",
							"ranges": []interface{}{
								map[string]interface{}{"key": "high",   "to": 2},
								map[string]interface{}{"key": "medium", "from": 2, "to": 3},
								map[string]interface{}{"key": "low",    "from": 3},
							},
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	buckets := result["aggregations"].(map[string]interface{})["by_country"].(map[string]interface{})["buckets"].([]interface{})
	riskCountries := make([]model.RiskCountry, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		threatEvents := int(bucket["doc_count"].(float64))
		countryCode := bucket["key"].(string)

		countryName := extractFirstBucketKey(bucket, "country_name")
		if countryName == "" {
			countryName = countryCode
		}

		blockedEvents := 0
		if blocked, ok := bucket["blocked"].(map[string]interface{}); ok {
			blockedEvents = int(blocked["doc_count"].(float64))
		}

		// Determine risk level and score
		riskLevel, riskScore := calculateRiskLevel(threatEvents, blockedEvents, countryCode)
		reason := generateRiskReason(threatEvents, blockedEvents)

		riskCountries = append(riskCountries, model.RiskCountry{
			Country:       countryName,
			CountryCode:   countryCode,
			RiskLevel:     riskLevel,
			RiskScore:     riskScore,
			Connections:   int64(threatEvents),
			ThreatEvents:  threatEvents,
			BlockedEvents: blockedEvents,
			Reason:        reason,
		})
	}

	return riskCountries, nil
}

// ─── GetConnectionTypes ──────────────────────────────────────────────────────
// Get distribution of connection protocols

func (r *GeolocationRepositoryImpl) GetConnectionTypes(ctx context.Context) ([]model.ConnectionType, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-24h",
					"lte": "now",
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_protocol": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "network.protocol",
					"size":  20,
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "network.bytes",
						},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	buckets := result["aggregations"].(map[string]interface{})["by_protocol"].(map[string]interface{})["buckets"].([]interface{})

	// Hitung total dari semua bucket
	totalCount := int64(0)
	for _, b := range buckets {
		totalCount += int64(b.(map[string]interface{})["doc_count"].(float64))
	}

	connTypes := make([]model.ConnectionType, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		count := int64(bucket["doc_count"].(float64))
		protocol := bucket["key"].(string)

		if protocol == "" {
			protocol = "unknown"
		}

		trafficBytes := int64(0)
		if tb, ok := bucket["total_bytes"].(map[string]interface{}); ok {
			trafficBytes = int64(aggFloat64(tb))
		}

		percentage := 0.0
		if totalCount > 0 {
			percentage = (float64(count) / float64(totalCount)) * 100
		}

		connTypes = append(connTypes, model.ConnectionType{
			Protocol:     protocol,
			Count:        count,
			Percentage:   percentage,
			TrafficBytes: trafficBytes,
		})
	}

	return connTypes, nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func (r *GeolocationRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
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

func extractFirstBucketKey(bucket map[string]interface{}, aggName string) string {
	if agg, ok := bucket[aggName].(map[string]interface{}); ok {
		if buckets, ok := agg["buckets"].([]interface{}); ok && len(buckets) > 0 {
			return buckets[0].(map[string]interface{})["key"].(string)
		}
	}
	return ""
}

// toFloat64 safely extracts float64 dari aggregation value — OpenSearch bisa return null
func toFloat64(v interface{}) float64 {
	if v == nil {
		return 0
	}
	if f, ok := v.(float64); ok {
		return f
	}
	return 0
}

// aggFloat64 safely extracts "value" field dari metric aggregation result
func aggFloat64(agg map[string]interface{}) float64 {
	return toFloat64(agg["value"])
}

// extractTotalHits safely extracts hits.total.value dari OpenSearch response
func extractTotalHits(result map[string]interface{}) int64 {
	hits, ok := result["hits"].(map[string]interface{})
	if !ok {
		return 0
	}
	total, ok := hits["total"].(map[string]interface{})
	if !ok {
		return 0
	}
	return int64(toFloat64(total["value"]))
}

func formatBytes(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)

	switch {
	case bytes >= TB:
		return fmt.Sprintf("%.2f TB", float64(bytes)/TB)
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func determineRiskLevel(countryCode string, connections int64, uniqueIPs int) model.RiskLevel {
	// Known high-risk countries (common sources of attacks)
	highRiskCountries := map[string]bool{
		"CN": true, "RU": true, "KP": true, "IR": true,
		"VN": true, "IN": true, "BR": true, "UA": true,
	}

	if highRiskCountries[countryCode] {
		if connections > 10000 {
			return model.RiskLevelCritical
		}
		return model.RiskLevelHigh
	}

	// Based on volume
	if connections > 50000 {
		return model.RiskLevelHigh
	} else if connections > 10000 {
		return model.RiskLevelMedium
	}

	return model.RiskLevelLow
}

func calculateRiskLevel(threatEvents, blockedEvents int, countryCode string) (model.RiskLevel, int) {
	score := 0

	// Base score on threat events
	if threatEvents > 1000 {
		score += 50
	} else if threatEvents > 500 {
		score += 35
	} else if threatEvents > 100 {
		score += 20
	} else {
		score += 10
	}

	// Add score for blocked events
	if blockedEvents > 500 {
		score += 30
	} else if blockedEvents > 100 {
		score += 20
	} else if blockedEvents > 10 {
		score += 10
	}

	// Add score for known threat countries
	highRiskCountries := map[string]bool{
		"CN": true, "RU": true, "KP": true, "IR": true,
	}
	if highRiskCountries[countryCode] {
		score += 20
	}

	// Determine risk level
	var level model.RiskLevel
	if score >= 80 {
		level = model.RiskLevelCritical
	} else if score >= 60 {
		level = model.RiskLevelHigh
	} else if score >= 40 {
		level = model.RiskLevelMedium
	} else {
		level = model.RiskLevelLow
	}

	return level, min(score, 100)
}

func generateRiskReason(threatEvents, blockedEvents int) string {
	if blockedEvents > threatEvents/2 {
		return "High volume of blocked malicious connections"
	} else if threatEvents > 1000 {
		return "Significant threat activity detected"
	} else if blockedEvents > 100 {
		return "Multiple blocked attack attempts"
	}
	return "Elevated threat indicators"
}

func calculateAnomalies(result map[string]interface{}) int {
	// Simple anomaly detection: countries with unusually low doc count
	if agg, ok := result["aggregations"].(map[string]interface{})["country_list"].(map[string]interface{}); ok {
		if buckets, ok := agg["buckets"].([]interface{}); ok {
			anomalies := 0
			for _, b := range buckets {
				bucket := b.(map[string]interface{})
				count := int(bucket["doc_count"].(float64))
				// Countries with < 10 connections might be anomalous
				if count < 10 && count > 0 {
					anomalies++
				}
			}
			return anomalies
		}
	}
	return 0
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
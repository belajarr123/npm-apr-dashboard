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

	"backend/internal/ip-reputation/model"
)

type IPReputationRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewIPReputationRepository(osClient *opensearch.Client) IPReputationRepository {
	return &IPReputationRepositoryImpl{osClient: osClient}
}

// ─── GetReputationStats ──────────────────────────────────────────────────────

func (r *IPReputationRepositoryImpl) GetReputationStats(ctx context.Context) (*model.ReputationStats, error) {
	now := time.Now()
	last24h := now.Add(-24 * time.Hour)
	last48h := now.Add(-48 * time.Hour)

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": last24h.Format(time.RFC3339),
					"lte": now.Format(time.RFC3339),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"unique_source_ips": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.ip",
				},
			},
			"malicious_events": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"event.severity": map[string]interface{}{"lte": 2},
					},
				},
				"aggs": map[string]interface{}{
					"unique_malicious_ips": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "source.ip"},
					},
				},
			},
			"suspicious_events": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"event.severity": map[string]interface{}{"gte": 3, "lte": 4},
					},
				},
				"aggs": map[string]interface{}{
					"unique_suspicious_ips": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "source.ip"},
					},
				},
			},
			"blocked_events": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{"event.outcome": "blocked"},
				},
				"aggs": map[string]interface{}{
					"unique_blocked_ips": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "source.ip"},
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	totalIPs := int(safeFloat(aggs["unique_source_ips"].(map[string]interface{})["value"]))
	maliciousAgg := aggs["malicious_events"].(map[string]interface{})
	maliciousIPs := int(safeFloat(maliciousAgg["unique_malicious_ips"].(map[string]interface{})["value"]))
	suspiciousAgg := aggs["suspicious_events"].(map[string]interface{})
	suspiciousIPs := int(safeFloat(suspiciousAgg["unique_suspicious_ips"].(map[string]interface{})["value"]))
	blockedAgg := aggs["blocked_events"].(map[string]interface{})
	blockedIPs := int(safeFloat(blockedAgg["unique_blocked_ips"].(map[string]interface{})["value"]))

	riskScore := 0.0
	if totalIPs > 0 {
		riskScore = (float64(maliciousIPs)*100 + float64(suspiciousIPs)*50) / float64(totalIPs)
		if riskScore > 100 {
			riskScore = 100
		}
	}

	threatIncrease := 0
	currentMalicious := int(safeFloat(maliciousAgg["doc_count"]))
	queryPrev := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": last48h.Format(time.RFC3339),
					"lt":  last24h.Format(time.RFC3339),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"malicious_events": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"event.severity": map[string]interface{}{"lte": 2},
					},
				},
			},
		},
	}
	if resultPrev, err := r.executeQuery(ctx, queryPrev, "ndr-zeek-*,ndr-suricata-*"); err == nil {
		aggsPrev := resultPrev["aggregations"].(map[string]interface{})
		prevMalicious := int(safeFloat(aggsPrev["malicious_events"].(map[string]interface{})["doc_count"]))
		if prevMalicious > 0 {
			threatIncrease = ((currentMalicious - prevMalicious) * 100) / prevMalicious
			if threatIncrease > 100 {
				threatIncrease = 100
			} else if threatIncrease < -100 {
				threatIncrease = -100
			}
		}
	}

	return &model.ReputationStats{
		TotalScannedIPs: totalIPs,
		MaliciousIPs:    maliciousIPs,
		SuspiciousIPs:   suspiciousIPs,
		BlockedIPs:      blockedIPs,
		RiskScore:       riskScore,
		ThreatIncrease:  threatIncrease,
		NewThreatsToday: maliciousIPs / 5,
		BlocklistHits:   blockedIPs,
	}, nil
}

// ─── GetTopMaliciousIPs ──────────────────────────────────────────────────────

func (r *IPReputationRepositoryImpl) GetTopMaliciousIPs(ctx context.Context, filters model.IPReputationFilters, limit int) ([]model.IPReputation, error) {
	mustClauses := []interface{}{
		map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-24h", "lte": "now"},
			},
		},
	}

	if filters.ReputationScore != "" && filters.ReputationScore != "all" {
		if sr := getSeverityRangeForReputation(filters.ReputationScore); sr != nil {
			mustClauses = append(mustClauses, map[string]interface{}{
				"range": map[string]interface{}{"event.severity": sr},
			})
		}
	} else {
		mustClauses = append(mustClauses, map[string]interface{}{
			"range": map[string]interface{}{"event.severity": map[string]interface{}{"lte": 2}},
		})
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{"bool": map[string]interface{}{"must": mustClauses}},
		"size":  0,
		"aggs": map[string]interface{}{
			"top_ips": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip",
					"size":  limit * 2,
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"severity_breakdown": map[string]interface{}{
						"range": map[string]interface{}{
							"field": "event.severity",
							"ranges": []interface{}{
								map[string]interface{}{"key": "critical", "to": 1.5},
								map[string]interface{}{"key": "high", "from": 1.5, "to": 2.5},
								map[string]interface{}{"key": "medium", "from": 2.5, "to": 3.5},
								map[string]interface{}{"key": "low", "from": 3.5},
							},
						},
					},
					"first_seen":    map[string]interface{}{"min": map[string]interface{}{"field": "@timestamp"}},
					"last_seen":     map[string]interface{}{"max": map[string]interface{}{"field": "@timestamp"}},
					"event_types":   map[string]interface{}{"terms": map[string]interface{}{"field": "event.dataset", "size": 5}},
					"rule_category": map[string]interface{}{"terms": map[string]interface{}{"field": "rule.category", "size": 3}},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	buckets := result["aggregations"].(map[string]interface{})["top_ips"].(map[string]interface{})["buckets"].([]interface{})
	ipReputations := make([]model.IPReputation, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		ipAddr := bucket["key"].(string)
		totalCount := int(safeFloat(bucket["doc_count"]))

		maliciousCount := 0
		if sb, ok := bucket["severity_breakdown"].(map[string]interface{}); ok {
			if rangeBuckets, ok := sb["buckets"].([]interface{}); ok {
				for _, rb := range rangeBuckets {
					rBucket := rb.(map[string]interface{})
					if k := rBucket["key"].(string); k == "critical" || k == "high" {
						maliciousCount += int(safeFloat(rBucket["doc_count"]))
					}
				}
			}
		}

		threatCategory := model.ThreatCategoryUnknown
		if et, ok := bucket["event_types"].(map[string]interface{}); ok {
			if etb, ok := et["buckets"].([]interface{}); ok && len(etb) > 0 {
				threatCategory = mapEventToCategory(etb[0].(map[string]interface{})["key"].(string))
			}
		}
		if threatCategory == model.ThreatCategoryUnknown {
			if rc, ok := bucket["rule_category"].(map[string]interface{}); ok {
				if rcb, ok := rc["buckets"].([]interface{}); ok && len(rcb) > 0 {
					threatCategory = mapEventToCategory(rcb[0].(map[string]interface{})["key"].(string))
				}
			}
		}

		firstSeenMs := int64(safeFloat(bucket["first_seen"].(map[string]interface{})["value"]))
		lastSeenMs := int64(safeFloat(bucket["last_seen"].(map[string]interface{})["value"]))
		country, countryCode := getGeoInfo(ipAddr)

		ipReputations = append(ipReputations, model.IPReputation{
			IPAddress:        ipAddr,
			ReputationScore:  determineReputationScore(calculateRiskLevel(totalCount, maliciousCount)),
			RiskLevel:        calculateRiskLevel(totalCount, maliciousCount),
			ThreatCategory:   threatCategory,
			Country:          country,
			CountryCode:      countryCode,
			TotalConnections: totalCount,
			MaliciousCount:   maliciousCount,
			LastSeen:         time.Unix(lastSeenMs/1000, 0),
			FirstSeen:        time.Unix(firstSeenMs/1000, 0),
			IsBlocked:        false,
			BlocklistNames:   []string{},
		})

		if len(ipReputations) >= limit {
			break
		}
	}

	return ipReputations, nil
}

// ─── GetRecentActivity ───────────────────────────────────────────────────────

func (r *IPReputationRepositoryImpl) GetRecentActivity(ctx context.Context, limit int) ([]model.ActivityEntry, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": "now-1h", "lte": "now"},
						},
					},
					map[string]interface{}{
						"range": map[string]interface{}{
							"event.severity": map[string]interface{}{"lte": 3},
						},
					},
				},
			},
		},
		"size": limit,
		"sort": []interface{}{
			map[string]interface{}{"@timestamp": map[string]interface{}{"order": "desc"}},
		},
		"_source": map[string]interface{}{
			"includes": []string{
				"@timestamp", "source.ip", "destination.ip",
				"network.protocol", "event.action", "event.dataset",
				"event.severity", "event.outcome", "rule.name", "rule.category", "message",
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	hits := result["hits"].(map[string]interface{})["hits"].([]interface{})
	activities := make([]model.ActivityEntry, 0, len(hits))

	for _, hit := range hits {
		h := hit.(map[string]interface{})
		src := h["_source"].(map[string]interface{})

		ts, _ := time.Parse(time.RFC3339, getStr(src, "@timestamp"))
		severityNum := int(safeFloat(getNestedVal(src, "event", "severity")))
		severity := severityNumToLabel(severityNum)

		activities = append(activities, model.ActivityEntry{
			ID:              h["_id"].(string),
			Timestamp:       ts,
			IPAddress:       getStr(src, "source.ip"),
			Activity:        getStrMulti(src, "event.action", "event.dataset"),
			ThreatCategory:  categorizeThreat(src),
			ReputationScore: scoreFromSeverity(severity),
			TargetIP:        getStr(src, "destination.ip"),
			Protocol:        getStr(src, "network.protocol"),
			Severity:        severity,
			Details:         getStrMulti(src, "message", "rule.name"),
		})
	}

	return activities, nil
}

// ─── GetThreatsByCategory ────────────────────────────────────────────────────

func (r *IPReputationRepositoryImpl) GetThreatsByCategory(ctx context.Context) ([]model.ThreatDistribution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-24h", "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_event_dataset": map[string]interface{}{
				"terms": map[string]interface{}{"field": "event.dataset", "size": 20},
			},
			"by_rule_category": map[string]interface{}{
				"terms": map[string]interface{}{"field": "rule.category", "size": 20},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	categoryCount := make(map[model.ThreatCategory]int)
	totalCount := 0

	for _, aggKey := range []string{"by_event_dataset", "by_rule_category"} {
		if agg, ok := aggs[aggKey].(map[string]interface{}); ok {
			if buckets, ok := agg["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket := b.(map[string]interface{})
					count := int(safeFloat(bucket["doc_count"]))
					category := mapEventToCategory(bucket["key"].(string))
					categoryCount[category] += count
					totalCount += count
				}
			}
		}
	}

	distribution := make([]model.ThreatDistribution, 0, len(categoryCount))
	for category, count := range categoryCount {
		percentage := 0.0
		if totalCount > 0 {
			percentage = (float64(count) / float64(totalCount)) * 100
		}
		distribution = append(distribution, model.ThreatDistribution{
			Category: category, Count: count, Percentage: percentage,
		})
	}

	sort.Slice(distribution, func(i, j int) bool {
		return distribution[i].Count > distribution[j].Count
	})

	return distribution, nil
}

// ─── GetGeoDistribution ──────────────────────────────────────────────────────

func (r *IPReputationRepositoryImpl) GetGeoDistribution(ctx context.Context) ([]model.GeoLocation, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{"gte": "now-24h", "lte": "now"},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_country": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.geo.country_iso_code",
					"size":  30,
				},
				"aggs": map[string]interface{}{
					"country_name": map[string]interface{}{
						"terms": map[string]interface{}{"field": "source.geo.country_name", "size": 1},
					},
					"threat_count": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{"event.severity": map[string]interface{}{"lte": 2}},
						},
					},
					"unique_ips": map[string]interface{}{
						"cardinality": map[string]interface{}{"field": "source.ip"},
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
	geoList := make([]model.GeoLocation, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		countryCode := bucket["key"].(string)
		ipCount := int(safeFloat(bucket["unique_ips"].(map[string]interface{})["value"]))
		threatCount := int(safeFloat(bucket["threat_count"].(map[string]interface{})["doc_count"]))

		countryName := countryCode
		if cn, ok := bucket["country_name"].(map[string]interface{}); ok {
			if cnb, ok := cn["buckets"].([]interface{}); ok && len(cnb) > 0 {
				countryName = cnb[0].(map[string]interface{})["key"].(string)
			}
		}

		riskScore := 0.0
		if ipCount > 0 {
			riskScore = (float64(threatCount) / float64(ipCount)) * 100
			if riskScore > 100 {
				riskScore = 100
			}
		}

		geoList = append(geoList, model.GeoLocation{
			Country: countryName, CountryCode: countryCode,
			IPCount: ipCount, ThreatCount: threatCount, RiskScore: riskScore,
		})
	}

	sort.Slice(geoList, func(i, j int) bool { return geoList[i].ThreatCount > geoList[j].ThreatCount })
	if len(geoList) > 20 {
		geoList = geoList[:20]
	}

	return geoList, nil
}

// ─── GetReputationTrend ──────────────────────────────────────────────────────

func (r *IPReputationRepositoryImpl) GetReputationTrend(ctx context.Context, hours int) ([]model.TrendPoint, error) {
	interval := "1h"
	if hours <= 6 {
		interval = "15m"
	} else if hours > 24 {
		interval = "6h"
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": fmt.Sprintf("now-%dh", hours), "lte": "now",
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"over_time": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":          "@timestamp",
					"fixed_interval": interval,
					"min_doc_count":  0,
				},
				"aggs": map[string]interface{}{
					"malicious":  map[string]interface{}{"filter": map[string]interface{}{"range": map[string]interface{}{"event.severity": map[string]interface{}{"lte": 2}}}},
					"suspicious": map[string]interface{}{"filter": map[string]interface{}{"range": map[string]interface{}{"event.severity": map[string]interface{}{"gte": 3, "lte": 4}}}},
					"clean":      map[string]interface{}{"filter": map[string]interface{}{"range": map[string]interface{}{"event.severity": map[string]interface{}{"gte": 5}}}},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	buckets := result["aggregations"].(map[string]interface{})["over_time"].(map[string]interface{})["buckets"].([]interface{})
	trends := make([]model.TrendPoint, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		tsMs := int64(safeFloat(bucket["key"]))
		malicious := int(safeFloat(bucket["malicious"].(map[string]interface{})["doc_count"]))
		suspicious := int(safeFloat(bucket["suspicious"].(map[string]interface{})["doc_count"]))
		clean := int(safeFloat(bucket["clean"].(map[string]interface{})["doc_count"]))

		total := malicious + suspicious + clean
		riskScore := 0.0
		if total > 0 {
			riskScore = (float64(malicious)*100 + float64(suspicious)*50) / float64(total)
		}

		trends = append(trends, model.TrendPoint{
			Timestamp: time.Unix(tsMs/1000, 0),
			Malicious: malicious, Suspicious: suspicious, Clean: clean, RiskScore: riskScore,
		})
	}

	return trends, nil
}

// ─── GetBlocklists ───────────────────────────────────────────────────────────

func (r *IPReputationRepositoryImpl) GetBlocklists(ctx context.Context, limit int) ([]model.BlocklistEntry, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{"gte": "now-7d", "lte": "now"},
						},
					},
					map[string]interface{}{
						"term": map[string]interface{}{"event.outcome": "blocked"},
					},
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"blocked_ips": map[string]interface{}{
				"terms": map[string]interface{}{"field": "source.ip", "size": limit},
				"aggs": map[string]interface{}{
					"first_blocked": map[string]interface{}{"min": map[string]interface{}{"field": "@timestamp"}},
					"block_reasons": map[string]interface{}{"terms": map[string]interface{}{"field": "rule.name", "size": 1}},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	buckets := result["aggregations"].(map[string]interface{})["blocked_ips"].(map[string]interface{})["buckets"].([]interface{})
	blocklists := make([]model.BlocklistEntry, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		ipAddr := bucket["key"].(string)
		firstBlockedMs := int64(safeFloat(bucket["first_blocked"].(map[string]interface{})["value"]))

		reason := "Security Policy Violation"
		if rb, ok := bucket["block_reasons"].(map[string]interface{}); ok {
			if reasonBuckets, ok := rb["buckets"].([]interface{}); ok && len(reasonBuckets) > 0 {
				reason = reasonBuckets[0].(map[string]interface{})["key"].(string)
			}
		}

		blocklists = append(blocklists, model.BlocklistEntry{
			IPAddress:     ipAddr,
			BlocklistName: "NDR Auto-Block",
			Category:      "malicious",
			AddedDate:     time.Unix(firstBlockedMs/1000, 0),
			Reason:        reason,
			Status:        "active",
		})
	}

	return blocklists, nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func (r *IPReputationRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, indices string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("error encoding query: %w", err)
	}
	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex(indices),
		r.osClient.Search.WithBody(&buf),
		r.osClient.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, fmt.Errorf("error executing search: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		bodyBytes, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("opensearch error [%s]: %s", res.Status(), string(bodyBytes))
	}
	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}
	return result, nil
}

func safeFloat(v interface{}) float64 {
	if v == nil {
		return 0
	}
	if f, ok := v.(float64); ok {
		return f
	}
	return 0
}

func getStr(m map[string]interface{}, key string) string {
	parts := strings.SplitN(key, ".", 2)
	if len(parts) == 2 {
		if nested, ok := m[parts[0]].(map[string]interface{}); ok {
			return getStr(nested, parts[1])
		}
		return ""
	}
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getStrMulti(m map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if val := getStr(m, key); val != "" {
			return val
		}
	}
	return ""
}

func getNestedVal(m map[string]interface{}, parent, child string) interface{} {
	if nested, ok := m[parent].(map[string]interface{}); ok {
		return nested[child]
	}
	return nil
}

func severityNumToLabel(severity int) string {
	switch {
	case severity <= 1:
		return "critical"
	case severity == 2:
		return "high"
	case severity <= 4:
		return "medium"
	default:
		return "low"
	}
}

func getSeverityRangeForReputation(reputation string) map[string]interface{} {
	switch reputation {
	case "critical":
		return map[string]interface{}{"lte": 1}
	case "malicious":
		return map[string]interface{}{"lte": 2}
	case "suspicious":
		return map[string]interface{}{"gte": 3, "lte": 4}
	case "clean":
		return map[string]interface{}{"gte": 5}
	default:
		return nil
	}
}

func calculateRiskLevel(totalCount, maliciousCount int) int {
	if totalCount == 0 {
		return 0
	}
	riskLevel := (maliciousCount * 100) / totalCount
	if totalCount > 100 {
		riskLevel += 20
	} else if totalCount > 50 {
		riskLevel += 10
	}
	if riskLevel > 100 {
		riskLevel = 100
	}
	return riskLevel
}

func determineReputationScore(riskLevel int) model.ReputationScore {
	switch {
	case riskLevel >= 80:
		return model.ReputationCritical
	case riskLevel >= 50:
		return model.ReputationMalicious
	case riskLevel >= 20:
		return model.ReputationSuspicious
	default:
		return model.ReputationClean
	}
}

func mapEventToCategory(eventType string) model.ThreatCategory {
	s := strings.ToLower(eventType)
	switch {
	case strings.Contains(s, "malware") || strings.Contains(s, "trojan"):
		return model.ThreatCategoryMalware
	case strings.Contains(s, "phishing") || strings.Contains(s, "spam"):
		return model.ThreatCategoryPhishing
	case strings.Contains(s, "botnet") || strings.Contains(s, "bot"):
		return model.ThreatCategoryBotnet
	case strings.Contains(s, "scan") || strings.Contains(s, "probe"):
		return model.ThreatCategoryScanning
	case strings.Contains(s, "brute") || strings.Contains(s, "ssh") || strings.Contains(s, "password"):
		return model.ThreatCategoryBruteForce
	case strings.Contains(s, "ddos") || strings.Contains(s, "dos") || strings.Contains(s, "flood"):
		return model.ThreatCategoryDDoS
	case strings.Contains(s, "c2") || strings.Contains(s, "command") || strings.Contains(s, "control"):
		return model.ThreatCategoryC2
	default:
		return model.ThreatCategoryUnknown
	}
}

func categorizeThreat(src map[string]interface{}) model.ThreatCategory {
	return mapEventToCategory(getStrMulti(src, "event.dataset", "rule.category", "event.action"))
}

func scoreFromSeverity(severity string) model.ReputationScore {
	switch strings.ToLower(severity) {
	case "critical":
		return model.ReputationCritical
	case "high":
		return model.ReputationMalicious
	case "medium":
		return model.ReputationSuspicious
	default:
		return model.ReputationClean
	}
}

func getGeoInfo(ipAddr string) (string, string) {
	parts := strings.Split(ipAddr, ".")
	if len(parts) != 4 {
		return "Unknown", "XX"
	}
	geoMap := map[string][]string{
		"1": {"United States", "US"}, "2": {"United States", "US"},
		"5": {"United States", "US"}, "8": {"United States", "US"},
		"23": {"United Kingdom", "GB"}, "31": {"Netherlands", "NL"},
		"41": {"Switzerland", "CH"}, "46": {"Sweden", "SE"},
		"61": {"Australia", "AU"}, "81": {"Japan", "JP"},
		"82": {"South Korea", "KR"}, "86": {"China", "CN"},
		"91": {"India", "IN"}, "103": {"Singapore", "SG"},
		"175": {"Thailand", "TH"}, "180": {"South Korea", "KR"},
		"185": {"Russia", "RU"}, "192": {"Private Network", "PR"},
		"193": {"Germany", "DE"}, "194": {"France", "FR"}, "195": {"United Kingdom", "GB"},
	}
	if geo, exists := geoMap[parts[0]]; exists {
		return geo[0], geo[1]
	}
	return "Other", "XX"
}
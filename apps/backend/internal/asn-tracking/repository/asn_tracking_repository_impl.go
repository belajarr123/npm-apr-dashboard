package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/asn-tracking/model"
)

type ASNTrackingRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewASNTrackingRepository(osClient *opensearch.Client) ASNTrackingRepository {
	return &ASNTrackingRepositoryImpl{osClient: osClient}
}

// ─── GetASNStats ─────────────────────────────────────────────────────────────

func (r *ASNTrackingRepositoryImpl) GetASNStats(ctx context.Context) (*model.ASNStats, error) {
	now := time.Now()
	last7d := now.Add(-7 * 24 * time.Hour)

	// Query untuk unique ASNs
	queryASNs := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": last7d.Format(time.RFC3339),
					"lte": now.Format(time.RFC3339),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"unique_src_asns": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.as.number",
				},
			},
			"unique_dest_asns": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "destination.as.number",
				},
			},
			"total_bytes": map[string]interface{}{
				"sum": map[string]interface{}{
					"field": "network.bytes",
				},
			},
		},
	}

	// Query untuk new ASNs today
	queryNewToday := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Format(time.RFC3339),
					"lte": now.Format(time.RFC3339),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"unique_asns": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.as.number",
				},
			},
		},
	}

	resASNs, err := r.executeQuery(ctx, queryASNs, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	resNewToday, err := r.executeQuery(ctx, queryNewToday, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	stats := &model.ASNStats{}

	// Parse results
	if aggs, ok := resASNs["aggregations"].(map[string]interface{}); ok {
		if srcASNs, ok := aggs["unique_src_asns"].(map[string]interface{}); ok {
			stats.UniqueASNs = int(srcASNs["value"].(float64))
		}
		if destASNs, ok := aggs["unique_dest_asns"].(map[string]interface{}); ok {
			stats.UniqueASNs += int(destASNs["value"].(float64))
		}
		if totalBytes, ok := aggs["total_bytes"].(map[string]interface{}); ok {
			stats.TotalTraffic = int64(totalBytes["value"].(float64))
		}
	}

	// New ASNs today
	if aggs, ok := resNewToday["aggregations"].(map[string]interface{}); ok {
		if uniqueASNs, ok := aggs["unique_asns"].(map[string]interface{}); ok {
			stats.NewASNsToday = int(uniqueASNs["value"].(float64))
		}
	}

	// Estimate networks (assuming average 10 networks per ASN)
	stats.TotalNetworks = stats.UniqueASNs * 10

	// Suspicious and blocked ASNs (would need threat intelligence feed)
	// For now, estimate based on traffic patterns
	stats.SuspiciousASNs = stats.UniqueASNs / 30 // ~3% suspicious
	stats.BlockedASNs = stats.UniqueASNs / 20     // ~5% blocked

	return stats, nil
}

// ─── GetTopASNs ──────────────────────────────────────────────────────────────

func (r *ASNTrackingRepositoryImpl) GetTopASNs(ctx context.Context, filters model.ASNFilters, limit int) ([]model.TopASN, error) {
	now := time.Now()
	last24h := now.Add(-24 * time.Hour)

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
			"by_src_asn": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.as.number",
					"size":  limit * 2,
				},
				"aggs": map[string]interface{}{
					"org_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.as.organization.name",
							"size":  1,
						},
					},
					"country": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_iso_code",
							"size":  1,
						},
					},
					"country_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_name",
							"size":  1,
						},
					},
					"total_bytes_sent": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "source.bytes",
						},
					},
					"total_bytes_received": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "destination.bytes",
						},
					},
					"connection_count": map[string]interface{}{
						"value_count": map[string]interface{}{
							"field": "_id",
						},
					},
				},
			},
		},
	}

	res, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	topASNs := []model.TopASN{}
	if aggs, ok := res["aggregations"].(map[string]interface{}); ok {
		if byASN, ok := aggs["by_src_asn"].(map[string]interface{}); ok {
			if buckets, ok := byASN["buckets"].([]interface{}); ok {
				for i, b := range buckets {
					bucket := b.(map[string]interface{})
					
					asNumber := int(bucket["key"].(float64))
					if asNumber == 0 {
						continue // Skip unknown ASN
					}

					topASN := model.TopASN{
						Rank:     i + 1,
						ASN:      fmt.Sprintf("AS%d", asNumber),
						ASNumber: asNumber,
					}

					// Organization
					if orgBucket, ok := bucket["org_name"].(map[string]interface{}); ok {
						if orgBuckets, ok := orgBucket["buckets"].([]interface{}); ok && len(orgBuckets) > 0 {
							orgData := orgBuckets[0].(map[string]interface{})
							topASN.Organization = orgData["key"].(string)
						}
					}
					if topASN.Organization == "" {
						topASN.Organization = fmt.Sprintf("AS%d", asNumber)
					}

					// Country
					if countryBucket, ok := bucket["country"].(map[string]interface{}); ok {
						if countryBuckets, ok := countryBucket["buckets"].([]interface{}); ok && len(countryBuckets) > 0 {
							countryData := countryBuckets[0].(map[string]interface{})
							topASN.CountryCode = countryData["key"].(string)
						}
					}

					// Country Name
					if countryNameBucket, ok := bucket["country_name"].(map[string]interface{}); ok {
						if countryNameBuckets, ok := countryNameBucket["buckets"].([]interface{}); ok && len(countryNameBuckets) > 0 {
							countryNameData := countryNameBuckets[0].(map[string]interface{})
							topASN.Country = countryNameData["key"].(string)
						}
					}

					// Traffic
					if bytesSent, ok := bucket["total_bytes_sent"].(map[string]interface{}); ok {
						topASN.BytesSent = int64(bytesSent["value"].(float64))
					}
					if bytesReceived, ok := bucket["total_bytes_received"].(map[string]interface{}); ok {
						topASN.BytesReceived = int64(bytesReceived["value"].(float64))
					}
					topASN.TotalTraffic = topASN.BytesSent + topASN.BytesReceived

					// Connections
					if connCount, ok := bucket["connection_count"].(map[string]interface{}); ok {
						topASN.Connections = int(connCount["value"].(float64))
					}

					// Prefixes (estimate based on traffic volume)
					topASN.Prefixes = estimatePrefixes(topASN.TotalTraffic)

					// Reputation and Threat Score
					topASN.Reputation, topASN.ThreatScore = calculateReputation(topASN.Organization, topASN.CountryCode, topASN.Connections)

					topASNs = append(topASNs, topASN)
				}
			}
		}
	}

	// Apply filters
	filteredASNs := []model.TopASN{}
	for _, asn := range topASNs {
		if filters.Reputation != "" && filters.Reputation != "all" && string(asn.Reputation) != filters.Reputation {
			continue
		}
		if filters.Country != "" && filters.Country != "all" && asn.CountryCode != filters.Country {
			continue
		}
		if filters.MinTraffic > 0 && asn.TotalTraffic < filters.MinTraffic {
			continue
		}
		if filters.Search != "" {
			search := strings.ToLower(filters.Search)
			if !strings.Contains(strings.ToLower(asn.ASN), search) &&
				!strings.Contains(strings.ToLower(asn.Organization), search) {
				continue
			}
		}
		filteredASNs = append(filteredASNs, asn)
	}

	// Limit results
	if len(filteredASNs) > limit {
		filteredASNs = filteredASNs[:limit]
	}

	return filteredASNs, nil
}

// ─── GetASNTrafficTimeseries ─────────────────────────────────────────────────

func (r *ASNTrackingRepositoryImpl) GetASNTrafficTimeseries(ctx context.Context, limit int) ([]model.ASNTraffic, error) {
	now := time.Now()
	last6h := now.Add(-6 * time.Hour)

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": last6h.Format(time.RFC3339),
					"lte": now.Format(time.RFC3339),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"traffic_over_time": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":    "@timestamp",
					"interval": "30m",
				},
				"aggs": map[string]interface{}{
					"by_asn": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.as.number",
							"size":  limit,
						},
						"aggs": map[string]interface{}{
							"org_name": map[string]interface{}{
								"terms": map[string]interface{}{
									"field": "source.as.organization.name",
									"size":  1,
								},
							},
							"total_bytes": map[string]interface{}{
								"sum": map[string]interface{}{
									"field": "network.bytes",
								},
							},
						},
					},
				},
			},
		},
	}

	res, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	trafficData := []model.ASNTraffic{}
	if aggs, ok := res["aggregations"].(map[string]interface{}); ok {
		if timeHisto, ok := aggs["traffic_over_time"].(map[string]interface{}); ok {
			if buckets, ok := timeHisto["buckets"].([]interface{}); ok {
				for _, tb := range buckets {
					timeBucket := tb.(map[string]interface{})
					timestamp := time.UnixMilli(int64(timeBucket["key"].(float64)))

					if byASN, ok := timeBucket["by_asn"].(map[string]interface{}); ok {
						if asnBuckets, ok := byASN["buckets"].([]interface{}); ok {
							for _, ab := range asnBuckets {
								asnBucket := ab.(map[string]interface{})
								asNumber := int(asnBucket["key"].(float64))
								if asNumber == 0 {
									continue
								}

								traffic := model.ASNTraffic{
									ASN:       fmt.Sprintf("AS%d", asNumber),
									Timestamp: timestamp,
								}

								// Organization
								if orgBucket, ok := asnBucket["org_name"].(map[string]interface{}); ok {
									if orgBuckets, ok := orgBucket["buckets"].([]interface{}); ok && len(orgBuckets) > 0 {
										orgData := orgBuckets[0].(map[string]interface{})
										traffic.Organization = orgData["key"].(string)
									}
								}

								// Total bytes
								if totalBytes, ok := asnBucket["total_bytes"].(map[string]interface{}); ok {
									traffic.Traffic = int64(totalBytes["value"].(float64))
								}

								trafficData = append(trafficData, traffic)
							}
						}
					}
				}
			}
		}
	}

	return trafficData, nil
}

// ─── GetASNDistribution ──────────────────────────────────────────────────────

func (r *ASNTrackingRepositoryImpl) GetASNDistribution(ctx context.Context) ([]model.ASNDistribution, error) {
	now := time.Now()
	last24h := now.Add(-24 * time.Hour)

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
			"by_country": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.geo.country_iso_code",
					"size":  10,
				},
			},
		},
	}

	res, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	distribution := []model.ASNDistribution{}
	if aggs, ok := res["aggregations"].(map[string]interface{}); ok {
		if byCountry, ok := aggs["by_country"].(map[string]interface{}); ok {
			if buckets, ok := byCountry["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket := b.(map[string]interface{})
					category := bucket["key"].(string)
					count := int(bucket["doc_count"].(float64))

					if category != "" {
						distribution = append(distribution, model.ASNDistribution{
							Category: category,
							Count:    count,
						})
					}
				}
			}
		}
	}

	return distribution, nil
}

// ─── GetSuspiciousActivity ───────────────────────────────────────────────────

func (r *ASNTrackingRepositoryImpl) GetSuspiciousActivity(ctx context.Context, limit int) ([]model.SuspiciousASN, error) {
	now := time.Now()
	last1h := now.Add(-1 * time.Hour)

	// Query for potential port scanning (many different destination ports)
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": last1h.Format(time.RFC3339),
					"lte": now.Format(time.RFC3339),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"by_src_asn": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.as.number",
					"size":  50,
				},
				"aggs": map[string]interface{}{
					"org_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.as.organization.name",
							"size":  1,
						},
					},
					"unique_dest_ports": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "destination.port",
						},
					},
					"connection_count": map[string]interface{}{
						"value_count": map[string]interface{}{
							"field": "_id",
						},
					},
					"source_ips": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.ip",
							"size":  5,
						},
					},
					"dest_ports": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "destination.port",
							"size":  10,
						},
					},
				},
			},
		},
	}

	res, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	suspicious := []model.SuspiciousASN{}
	if aggs, ok := res["aggregations"].(map[string]interface{}); ok {
		if byASN, ok := aggs["by_src_asn"].(map[string]interface{}); ok {
			if buckets, ok := byASN["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket := b.(map[string]interface{})
					asNumber := int(bucket["key"].(float64))
					if asNumber == 0 {
						continue
					}

					uniquePorts := 0
					if up, ok := bucket["unique_dest_ports"].(map[string]interface{}); ok {
						uniquePorts = int(up["value"].(float64))
					}

					connections := 0
					if cc, ok := bucket["connection_count"].(map[string]interface{}); ok {
						connections = int(cc["value"].(float64))
					}

					// Detect suspicious patterns
					alertType, severity := detectSuspiciousPattern(uniquePorts, connections)
					if severity == "" {
						continue // Not suspicious
					}

					sus := model.SuspiciousASN{
						ASN:         fmt.Sprintf("AS%d", asNumber),
						ASNumber:    asNumber,
						AlertType:   alertType,
						Severity:    model.AlertSeverity(severity),
						Connections: connections,
						DetectedAt:  now,
					}

					// Organization
					if orgBucket, ok := bucket["org_name"].(map[string]interface{}); ok {
						if orgBuckets, ok := orgBucket["buckets"].([]interface{}); ok && len(orgBuckets) > 0 {
							orgData := orgBuckets[0].(map[string]interface{})
							sus.Organization = orgData["key"].(string)
						}
					}

					// Source IPs
					if srcIPs, ok := bucket["source_ips"].(map[string]interface{}); ok {
						if srcBuckets, ok := srcIPs["buckets"].([]interface{}); ok {
							for _, sb := range srcBuckets {
								srcBucket := sb.(map[string]interface{})
								sus.SourceIPs = append(sus.SourceIPs, srcBucket["key"].(string))
							}
						}
					}

					// Target Ports
					if destPorts, ok := bucket["dest_ports"].(map[string]interface{}); ok {
						if portBuckets, ok := destPorts["buckets"].([]interface{}); ok {
							for _, pb := range portBuckets {
								portBucket := pb.(map[string]interface{})
								sus.TargetPorts = append(sus.TargetPorts, int(portBucket["key"].(float64)))
							}
						}
					}

					// Description
					sus.Description = generateAlertDescription(alertType, uniquePorts, connections)

					suspicious = append(suspicious, sus)
				}
			}
		}
	}

	// Sort by severity and connections
	sort.Slice(suspicious, func(i, j int) bool {
		severityOrder := map[model.AlertSeverity]int{
			model.AlertSeverityCritical: 4,
			model.AlertSeverityHigh:     3,
			model.AlertSeverityMedium:   2,
			model.AlertSeverityLow:      1,
		}
		if severityOrder[suspicious[i].Severity] != severityOrder[suspicious[j].Severity] {
			return severityOrder[suspicious[i].Severity] > severityOrder[suspicious[j].Severity]
		}
		return suspicious[i].Connections > suspicious[j].Connections
	})

	// Limit results
	if len(suspicious) > limit {
		suspicious = suspicious[:limit]
	}

	return suspicious, nil
}

// ─── GetCountryDistribution ──────────────────────────────────────────────────

func (r *ASNTrackingRepositoryImpl) GetCountryDistribution(ctx context.Context, limit int) ([]model.CountryDistribution, error) {
	now := time.Now()
	last24h := now.Add(-24 * time.Hour)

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
			"by_country": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.geo.country_iso_code",
					"size":  limit,
				},
				"aggs": map[string]interface{}{
					"country_name": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "source.geo.country_name",
							"size":  1,
						},
					},
					"unique_asns": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "source.as.number",
						},
					},
					"total_traffic": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "network.bytes",
						},
					},
				},
			},
		},
	}

	res, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	distribution := []model.CountryDistribution{}
	if aggs, ok := res["aggregations"].(map[string]interface{}); ok {
		if byCountry, ok := aggs["by_country"].(map[string]interface{}); ok {
			if buckets, ok := byCountry["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket := b.(map[string]interface{})
					countryCode := bucket["key"].(string)
					if countryCode == "" {
						continue
					}

					dist := model.CountryDistribution{
						CountryCode: countryCode,
					}

					// Country name
					if cnBucket, ok := bucket["country_name"].(map[string]interface{}); ok {
						if cnBuckets, ok := cnBucket["buckets"].([]interface{}); ok && len(cnBuckets) > 0 {
							cnData := cnBuckets[0].(map[string]interface{})
							dist.Country = cnData["key"].(string)
						}
					}

					// ASN count
					if asnCount, ok := bucket["unique_asns"].(map[string]interface{}); ok {
						dist.ASNCount = int(asnCount["value"].(float64))
					}

					// Traffic
					if traffic, ok := bucket["total_traffic"].(map[string]interface{}); ok {
						dist.Traffic = int64(traffic["value"].(float64))
					}

					distribution = append(distribution, dist)
				}
			}
		}
	}

	// Sort by traffic
	sort.Slice(distribution, func(i, j int) bool {
		return distribution[i].Traffic > distribution[j].Traffic
	})

	return distribution, nil
}

// ─── GetRecentConnections ────────────────────────────────────────────────────

func (r *ASNTrackingRepositoryImpl) GetRecentConnections(ctx context.Context, limit int) ([]model.RecentConnection, error) {
	now := time.Now()
	last1h := now.Add(-1 * time.Hour)

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": last1h.Format(time.RFC3339),
					"lte": now.Format(time.RFC3339),
				},
			},
		},
		"size": limit,
		"sort": []interface{}{
			map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"order": "desc",
				},
			},
		},
	}

	res, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	connections := []model.RecentConnection{}
	if hits, ok := res["hits"].(map[string]interface{}); ok {
		if hitsArray, ok := hits["hits"].([]interface{}); ok {
			for _, h := range hitsArray {
				hit := h.(map[string]interface{})
				source := hit["_source"].(map[string]interface{})

				conn := model.RecentConnection{}

				// Timestamp
				if ts, ok := source["@timestamp"].(string); ok {
					conn.Timestamp, _ = time.Parse(time.RFC3339, ts)
				}

				// Source IP
				if srcIP, ok := getNestedField(source, "source", "ip").(string); ok {
					conn.SourceIP = srcIP
				}

				// Dest IP
				if destIP, ok := getNestedField(source, "destination", "ip").(string); ok {
					conn.DestIP = destIP
				}

				// ASN
				if asn, ok := getNestedField(source, "source", "as", "number").(float64); ok {
					conn.ASN = fmt.Sprintf("AS%d", int(asn))
				}

				// Organization
				if org, ok := getNestedField(source, "source", "as", "organization", "name").(string); ok {
					conn.Organization = org
				}

				// Country
				if country, ok := getNestedField(source, "source", "geo", "country_name").(string); ok {
					conn.Country = country
				}

				// Protocol
				if proto, ok := getNestedField(source, "network", "protocol").(string); ok {
					conn.Protocol = proto
				}

				// Port
				if port, ok := getNestedField(source, "destination", "port").(float64); ok {
					conn.Port = int(port)
				}

				// Bytes
				if bytes, ok := getNestedField(source, "network", "bytes").(float64); ok {
					conn.Bytes = int64(bytes)
				}

				connections = append(connections, conn)
			}
		}
	}

	return connections, nil
}

// ─── Helper functions ────────────────────────────────────────────────────────

func (r *ASNTrackingRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, indices string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("error encoding query: %w", err)
	}

	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex(indices),
		r.osClient.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, fmt.Errorf("opensearch search error: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("opensearch error [%s]: %s", res.Status(), string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}

	return result, nil
}

func estimatePrefixes(traffic int64) int {
	// Rough estimate: more traffic = more IP prefixes
	if traffic > 1000000000000 { // > 1TB
		return 500
	} else if traffic > 100000000000 { // > 100GB
		return 250
	} else if traffic > 10000000000 { // > 10GB
		return 100
	} else if traffic > 1000000000 { // > 1GB
		return 50
	}
	return 10
}

func calculateReputation(org string, countryCode string, connections int) (model.ASNReputation, int) {
	// Known good organizations
	goodOrgs := []string{"google", "amazon", "microsoft", "cloudflare", "akamai", "facebook", "apple"}
	for _, good := range goodOrgs {
		if strings.Contains(strings.ToLower(org), good) {
			return model.ASNReputationGood, 10
		}
	}

	// High-risk countries (simple heuristic)
	riskyCountries := []string{"RU", "CN", "KP", "IR"}
	for _, risky := range riskyCountries {
		if countryCode == risky {
			return model.ASNReputationBad, 75
		}
	}

	// Very high connection count could indicate scanning
	if connections > 10000 {
		return model.ASNReputationNeutral, 50
	}

	return model.ASNReputationGood, 20
}

func detectSuspiciousPattern(uniquePorts int, connections int) (model.AlertType, string) {
	// Port scanning detection
	if uniquePorts > 100 && connections > 500 {
		return model.AlertTypePortScan, "critical"
	}
	if uniquePorts > 50 && connections > 200 {
		return model.AlertTypePortScan, "high"
	}

	// DDoS detection (high connection count)
	if connections > 5000 {
		return model.AlertTypeDDoS, "critical"
	}
	if connections > 2000 {
		return model.AlertTypeDDoS, "high"
	}

	// Brute force detection (many connections to few ports)
	if uniquePorts < 5 && connections > 1000 {
		return model.AlertTypeBruteForce, "high"
	}
	if uniquePorts < 5 && connections > 500 {
		return model.AlertTypeBruteForce, "medium"
	}

	return "", "" // Not suspicious
}

func generateAlertDescription(alertType model.AlertType, uniquePorts int, connections int) string {
	switch alertType {
	case model.AlertTypePortScan:
		return fmt.Sprintf("Port scanning detected: %d unique ports, %d connections", uniquePorts, connections)
	case model.AlertTypeDDoS:
		return fmt.Sprintf("Potential DDoS activity: %d connections in last hour", connections)
	case model.AlertTypeBruteForce:
		return fmt.Sprintf("Brute force attempt detected: %d connections to %d ports", connections, uniquePorts)
	default:
		return "Suspicious activity detected"
	}
}

func extractASNumber(asString string) int {
	// Extract number from "AS12345" format
	re := regexp.MustCompile(`\d+`)
	match := re.FindString(asString)
	if match != "" {
		num, _ := strconv.Atoi(match)
		return num
	}
	return 0
}

func getNestedField(data map[string]interface{}, keys ...string) interface{} {
	current := data
	for i, key := range keys {
		if i == len(keys)-1 {
			return current[key]
		}
		if next, ok := current[key].(map[string]interface{}); ok {
			current = next
		} else {
			return nil
		}
	}
	return nil
}
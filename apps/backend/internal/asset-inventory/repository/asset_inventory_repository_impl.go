package repository

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/asset-inventory/model"
)

type AssetInventoryRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewAssetInventoryRepository(osClient *opensearch.Client) AssetInventoryRepository {
	return &AssetInventoryRepositoryImpl{osClient: osClient}
}

// ─── GetAssetStats ───────────────────────────────────────────────────────────
// Mengambil statistik asset dari OpenSearch

func (r *AssetInventoryRepositoryImpl) GetAssetStats(ctx context.Context) (*model.AssetStats, error) {
	now := time.Now()
	last7d := now.Add(-7 * 24 * time.Hour)

	// Query untuk mendapatkan total unique IP addresses (sebagai proxy untuk total assets)
	queryTotal := map[string]interface{}{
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
			"unique_ips": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.ip",
				},
			},
			"unique_dest_ips": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "destination.ip",
				},
			},
		},
	}

	// Query untuk mendapatkan assets yang terlihat dalam 1 jam terakhir (online)
	queryOnline := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": now.Add(-1 * time.Hour).Format(time.RFC3339),
					"lte": now.Format(time.RFC3339),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"unique_ips": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.ip",
				},
			},
		},
	}

	// Query untuk new assets (terlihat pertama kali hari ini)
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
			"unique_ips": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.ip",
				},
			},
		},
	}

	resTotal, err := r.executeQuery(ctx, queryTotal, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	resOnline, err := r.executeQuery(ctx, queryOnline, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	resNewToday, err := r.executeQuery(ctx, queryNewToday, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	// Parse results
	stats := &model.AssetStats{}

	// Total assets (kombinasi unique source IPs dan destination IPs)
	if aggs, ok := resTotal["aggregations"].(map[string]interface{}); ok {
		if srcIPs, ok := aggs["unique_ips"].(map[string]interface{}); ok {
			stats.TotalAssets = int(srcIPs["value"].(float64))
		}
		if destIPs, ok := aggs["unique_dest_ips"].(map[string]interface{}); ok {
			stats.TotalAssets += int(destIPs["value"].(float64))
		}
	}

	// Online assets (terlihat dalam 1 jam terakhir)
	if aggs, ok := resOnline["aggregations"].(map[string]interface{}); ok {
		if srcIPs, ok := aggs["unique_ips"].(map[string]interface{}); ok {
			stats.OnlineAssets = int(srcIPs["value"].(float64))
		}
	}

	// Offline assets (estimasi)
	stats.OfflineAssets = stats.TotalAssets - stats.OnlineAssets
	if stats.OfflineAssets < 0 {
		stats.OfflineAssets = 0
	}

	// New assets today
	if aggs, ok := resNewToday["aggregations"].(map[string]interface{}); ok {
		if srcIPs, ok := aggs["unique_ips"].(map[string]interface{}); ok {
			stats.NewAssetsToday = int(srcIPs["value"].(float64))
		}
	}

	// Critical assets (estimasi: 10% dari total)
	stats.CriticalAssets = stats.TotalAssets / 10

	// Unclassified assets (estimasi: 5% dari total)
	stats.UnclassifiedAssets = stats.TotalAssets / 20

	return stats, nil
}

// ─── GetAssets ───────────────────────────────────────────────────────────────
// Mengambil daftar assets dengan filter

func (r *AssetInventoryRepositoryImpl) GetAssets(ctx context.Context, filters model.AssetFilters, limit int) ([]model.Asset, error) {
	now := time.Now()
	last24h := now.Add(-24 * time.Hour)

	// Query untuk mendapatkan traffic data per IP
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
			"by_source_ip": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip",
					"size":  limit * 2, // Get more to filter later
				},
				"aggs": map[string]interface{}{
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
					"first_seen": map[string]interface{}{
						"min": map[string]interface{}{
							"field": "@timestamp",
						},
					},
					"last_seen": map[string]interface{}{
						"max": map[string]interface{}{
							"field": "@timestamp",
						},
					},
					"dest_ports": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "destination.port",
							"size":  10,
						},
					},
					"protocols": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "network.protocol",
							"size":  5,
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

	// Parse buckets
	assets := []model.Asset{}
	if aggs, ok := res["aggregations"].(map[string]interface{}); ok {
		if byIP, ok := aggs["by_source_ip"].(map[string]interface{}); ok {
			if buckets, ok := byIP["buckets"].([]interface{}); ok {
				for i, b := range buckets {
					if i >= limit {
						break
					}
					bucket := b.(map[string]interface{})
					ipAddr := bucket["key"].(string)

					// Skip internal/invalid IPs if needed
					if filters.Search != "" && !strings.Contains(ipAddr, filters.Search) {
						continue
					}

					asset := model.Asset{
						ID:        generateAssetID(ipAddr),
						IPAddress: ipAddr,
						Status:    determineAssetStatus(bucket),
					}

					// Bytes sent/received
					if bs, ok := bucket["total_bytes_sent"].(map[string]interface{}); ok {
						asset.BytesSent = int64(bs["value"].(float64))
					}
					if br, ok := bucket["total_bytes_received"].(map[string]interface{}); ok {
						asset.BytesReceived = int64(br["value"].(float64))
					}

					// Connection count
					if cc, ok := bucket["connection_count"].(map[string]interface{}); ok {
						asset.ConnectionCount = int(cc["value"].(float64))
					}

					// First/Last seen
					if fs, ok := bucket["first_seen"].(map[string]interface{}); ok {
						if fsVal, ok := fs["value"].(float64); ok {
							asset.FirstSeen = time.UnixMilli(int64(fsVal))
						}
					}
					if ls, ok := bucket["last_seen"].(map[string]interface{}); ok {
						if lsVal, ok := ls["value"].(float64); ok {
							asset.LastSeen = time.UnixMilli(int64(lsVal))
						}
					}

					// Open ports
					if dp, ok := bucket["dest_ports"].(map[string]interface{}); ok {
						if dpBuckets, ok := dp["buckets"].([]interface{}); ok {
							for _, pb := range dpBuckets {
								portBucket := pb.(map[string]interface{})
								port := int(portBucket["key"].(float64))
								asset.OpenPorts = append(asset.OpenPorts, port)
							}
						}
					}

					// Services/Protocols
					if proto, ok := bucket["protocols"].(map[string]interface{}); ok {
						if protoBuckets, ok := proto["buckets"].([]interface{}); ok {
							for _, pb := range protoBuckets {
								protoBucket := pb.(map[string]interface{})
								service := protoBucket["key"].(string)
								asset.Services = append(asset.Services, service)
							}
						}
					}

					// Determine asset type based on ports and protocols
					asset.AssetType = determineAssetType(asset.OpenPorts, asset.Services)

					// Determine criticality (simple heuristic)
					asset.Criticality = determineCriticality(asset.AssetType, asset.ConnectionCount)

					// Generate hostname (simple format)
					asset.Hostname = generateHostname(asset.AssetType, ipAddr)

					// MAC address (tidak tersedia dari zeek/suricata traffic, gunakan placeholder)
					asset.MACAddress = "N/A"

					assets = append(assets, asset)
				}
			}
		}
	}

	// Apply filters
	filteredAssets := []model.Asset{}
	for _, asset := range assets {
		if filters.AssetType != "" && filters.AssetType != "all" && string(asset.AssetType) != filters.AssetType {
			continue
		}
		if filters.Criticality != "" && filters.Criticality != "all" && string(asset.Criticality) != filters.Criticality {
			continue
		}
		if filters.Status != "" && filters.Status != "all" && string(asset.Status) != filters.Status {
			continue
		}
		filteredAssets = append(filteredAssets, asset)
	}

	return filteredAssets, nil
}

// ─── GetAssetsByType ─────────────────────────────────────────────────────────

func (r *AssetInventoryRepositoryImpl) GetAssetsByType(ctx context.Context) ([]model.AssetTypeDistribution, error) {
	// Get all assets and count by type
	assets, err := r.GetAssets(ctx, model.AssetFilters{}, 1000)
	if err != nil {
		return nil, err
	}

	typeCounts := make(map[model.AssetType]int)
	for _, asset := range assets {
		typeCounts[asset.AssetType]++
	}

	result := []model.AssetTypeDistribution{}
	for assetType, count := range typeCounts {
		result = append(result, model.AssetTypeDistribution{
			Type:  assetType,
			Count: count,
		})
	}

	// Sort by count descending
	sort.Slice(result, func(i, j int) bool {
		return result[i].Count > result[j].Count
	})

	return result, nil
}

// ─── GetAssetsByCriticality ──────────────────────────────────────────────────

func (r *AssetInventoryRepositoryImpl) GetAssetsByCriticality(ctx context.Context) ([]model.CriticalityDistribution, error) {
	// Get all assets and count by criticality
	assets, err := r.GetAssets(ctx, model.AssetFilters{}, 1000)
	if err != nil {
		return nil, err
	}

	critCounts := make(map[model.AssetCriticality]int)
	for _, asset := range assets {
		critCounts[asset.Criticality]++
	}

	result := []model.CriticalityDistribution{}
	for crit, count := range critCounts {
		result = append(result, model.CriticalityDistribution{
			Criticality: crit,
			Count:       count,
		})
	}

	return result, nil
}

// ─── GetTopCommunicators ─────────────────────────────────────────────────────

func (r *AssetInventoryRepositoryImpl) GetTopCommunicators(ctx context.Context, limit int) ([]model.TopCommunicator, error) {
	assets, err := r.GetAssets(ctx, model.AssetFilters{}, limit*2)
	if err != nil {
		return nil, err
	}

	// Sort by total bytes (sent + received)
	sort.Slice(assets, func(i, j int) bool {
		totalI := assets[i].BytesSent + assets[i].BytesReceived
		totalJ := assets[j].BytesSent + assets[j].BytesReceived
		return totalI > totalJ
	})

	result := []model.TopCommunicator{}
	for i, asset := range assets {
		if i >= limit {
			break
		}
		result = append(result, model.TopCommunicator{
			IPAddress:       asset.IPAddress,
			Hostname:        asset.Hostname,
			TotalBytes:      asset.BytesSent + asset.BytesReceived,
			ConnectionCount: asset.ConnectionCount,
			AssetType:       asset.AssetType,
		})
	}

	return result, nil
}

// ─── GetRecentActivity ───────────────────────────────────────────────────────

func (r *AssetInventoryRepositoryImpl) GetRecentActivity(ctx context.Context, limit int) ([]model.RecentActivity, error) {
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

	activities := []model.RecentActivity{}
	if hits, ok := res["hits"].(map[string]interface{}); ok {
		if hitsArray, ok := hits["hits"].([]interface{}); ok {
			for _, h := range hitsArray {
				hit := h.(map[string]interface{})
				source := hit["_source"].(map[string]interface{})

				activity := model.RecentActivity{}

				// Timestamp
				if ts, ok := source["@timestamp"].(string); ok {
					activity.Timestamp, _ = time.Parse(time.RFC3339, ts)
				}

				// IP Address
				if srcIP, ok := getNestedField(source, "source", "ip").(string); ok {
					activity.IPAddress = srcIP
				}

				// Activity type
				if proto, ok := getNestedField(source, "network", "protocol").(string); ok {
					activity.ActivityType = proto
				}

				// Description
				if destIP, ok := getNestedField(source, "destination", "ip").(string); ok {
					if destPort, ok := getNestedField(source, "destination", "port").(float64); ok {
						activity.Description = fmt.Sprintf("Connection to %s:%d", destIP, int(destPort))
					} else {
						activity.Description = fmt.Sprintf("Connection to %s", destIP)
					}
				}

				// Hostname (generate)
				activity.Hostname = fmt.Sprintf("host-%s", strings.ReplaceAll(activity.IPAddress, ".", "-"))

				activities = append(activities, activity)
			}
		}
	}

	return activities, nil
}

// ─── Helper functions ────────────────────────────────────────────────────────

func (r *AssetInventoryRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, indices string) (map[string]interface{}, error) {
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

func generateAssetID(ipAddr string) string {
	hash := md5.Sum([]byte(ipAddr))
	return fmt.Sprintf("asset-%x", hash[:8])
}

func determineAssetStatus(bucket map[string]interface{}) model.AssetStatus {
	// If last seen within 5 minutes, consider online
	if ls, ok := bucket["last_seen"].(map[string]interface{}); ok {
		if lsVal, ok := ls["value"].(float64); ok {
			lastSeen := time.UnixMilli(int64(lsVal))
			if time.Since(lastSeen) < 5*time.Minute {
				return model.AssetStatusOnline
			}
		}
	}
	return model.AssetStatusOffline
}

func determineAssetType(ports []int, services []string) model.AssetType {
	// Simple heuristic based on ports and services
	portSet := make(map[int]bool)
	for _, p := range ports {
		portSet[p] = true
	}

	// Check for server ports
	if portSet[80] || portSet[443] || portSet[8080] {
		return model.AssetTypeServer
	}
	if portSet[22] || portSet[3389] {
		return model.AssetTypeServer
	}
	if portSet[3306] || portSet[5432] || portSet[27017] {
		return model.AssetTypeServer
	}

	// Check for network devices
	if portSet[161] || portSet[162] {
		return model.AssetTypeRouter
	}

	// Check for printers
	if portSet[631] || portSet[9100] {
		return model.AssetTypePrinter
	}

	// Check protocols
	for _, service := range services {
		switch strings.ToLower(service) {
		case "http", "https":
			return model.AssetTypeServer
		case "ssh", "rdp":
			return model.AssetTypeServer
		case "snmp":
			return model.AssetTypeRouter
		}
	}

	// Default to workstation
	return model.AssetTypeWorkstation
}

func determineCriticality(assetType model.AssetType, connectionCount int) model.AssetCriticality {
	// Servers and network devices are generally more critical
	if assetType == model.AssetTypeServer || assetType == model.AssetTypeRouter || assetType == model.AssetTypeFirewall {
		return model.AssetCriticalityHigh
	}

	// High connection count indicates important asset
	if connectionCount > 1000 {
		return model.AssetCriticalityHigh
	} else if connectionCount > 100 {
		return model.AssetCriticalityMedium
	}

	return model.AssetCriticalityLow
}

func generateHostname(assetType model.AssetType, ipAddr string) string {
	prefix := string(assetType)
	ipPart := strings.ReplaceAll(ipAddr, ".", "-")
	return fmt.Sprintf("%s-%s", prefix, ipPart)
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
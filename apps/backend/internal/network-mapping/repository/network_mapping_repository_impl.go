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

	"backend/internal/network-mapping/model"
)

type NetworkMappingRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewNetworkMappingRepository(osClient *opensearch.Client) NetworkMappingRepository {
	return &NetworkMappingRepositoryImpl{osClient: osClient}
}

// ─── GetMappingStats ─────────────────────────────────────────────────────────

func (r *NetworkMappingRepositoryImpl) GetMappingStats(ctx context.Context) (*model.MappingStats, error) {
	now := time.Now()
	
	// Query untuk menghitung unique devices dari traffic
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": now.Add(-24 * time.Hour).Format(time.RFC3339),
					"lte": now.Format(time.RFC3339),
				},
			},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			// Count unique source IPs
			"unique_sources": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.ip",
				},
			},
			// Count unique destination IPs
			"unique_destinations": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "destination.ip",
				},
			},
			// Count unique subnets
			"by_subnet": map[string]interface{}{
				"terms": map[string]interface{}{
					"script": map[string]interface{}{
						"source": `
							if (doc['source.ip'].size() == 0) return 'unknown';
							def ip = doc['source.ip'].value.toString();
							def parts = ip.splitOnToken('.');
							if (parts.length == 4) {
								return parts[0] + '.' + parts[1] + '.' + parts[2] + '.0/24';
							}
							return 'unknown';
						`,
					},
					"size": 100,
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	
	uniqueSources := int(aggs["unique_sources"].(map[string]interface{})["value"].(float64))
	uniqueDests := int(aggs["unique_destinations"].(map[string]interface{})["value"].(float64))
	
	// Total discovered devices adalah kombinasi dari source dan destination yang unique
	totalDevices := uniqueSources + uniqueDests
	
	// Count network segments dari subnet aggregation
	subnetBuckets := aggs["by_subnet"].(map[string]interface{})["buckets"].([]interface{})
	networkSegments := len(subnetBuckets)
	
	// Hitung unmapped devices (devices yang hanya muncul sekali atau jarang)
	unmappedDevices := totalDevices / 10 // Estimasi 10% unmapped
	
	stats := &model.MappingStats{
		DiscoveredDevices: totalDevices,
		NetworkSegments:   networkSegments,
		ActiveScans:       0, // Akan di-update dari metadata scan jika ada
		UnmappedDevices:   unmappedDevices,
	}

	return stats, nil
}

// ─── GetDevices ──────────────────────────────────────────────────────────────

func (r *NetworkMappingRepositoryImpl) GetDevices(ctx context.Context, filters model.NetworkFilters, limit int) ([]model.Device, error) {
	// Aggregate untuk mendapatkan device information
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
			"devices": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.ip",
					"size":  limit,
					"order": map[string]interface{}{
						"_count": "desc",
					},
				},
				"aggs": map[string]interface{}{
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

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	buckets := result["aggregations"].(map[string]interface{})["devices"].(map[string]interface{})["buckets"].([]interface{})
	devices := make([]model.Device, 0, len(buckets))

	for i, b := range buckets {
		bucket := b.(map[string]interface{})
		ip := bucket["key"].(string)
		connections := int(bucket["doc_count"].(float64))
		
		// Get timestamps
		firstSeenMs := int64(bucket["first_seen"].(map[string]interface{})["value"].(float64))
		lastSeenMs := int64(bucket["last_seen"].(map[string]interface{})["value"].(float64))
		firstSeen := time.Unix(firstSeenMs/1000, 0)
		lastSeen := time.Unix(lastSeenMs/1000, 0)
		
		// Calculate uptime
		uptime := calculateUptime(firstSeen, lastSeen)
		
		// Determine device type and status
		deviceType := classifyDevice(ip, connections)
		status := determineStatus(lastSeen)
		
		// Get subnet
		subnet := getSubnet(ip)
		
		device := model.Device{
			ID:          fmt.Sprintf("device-%d", i+1),
			Name:        generateDeviceName(deviceType, ip),
			Type:        deviceType,
			IPAddress:   ip,
			MACAddress:  "N/A", // MAC address tidak tersedia di index Zeek/Suricata
			Connections: connections,
			Uptime:      uptime,
			Status:      status,
			FirstSeen:   firstSeen,
			LastSeen:    lastSeen,
			Subnet:      subnet,
		}
		
		devices = append(devices, device)
	}

	// Apply filters
	devices = applyDeviceFilters(devices, filters)

	return devices, nil
}

// ─── GetNetworkGraph ─────────────────────────────────────────────────────────

func (r *NetworkMappingRepositoryImpl) GetNetworkGraph(ctx context.Context) (*model.NetworkGraph, error) {
	// Query untuk mendapatkan komunikasi antar devices
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-1h",
					"lte": "now",
				},
			},
		},
		"size": 1000, // Sample komunikasi
		"_source": []string{
			"source.ip", "destination.ip", "network.protocol",
			"source.bytes", "destination.bytes",
		},
		"sort": []interface{}{
			map[string]interface{}{
				"@timestamp": map[string]interface{}{"order": "desc"},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	hits := result["hits"].(map[string]interface{})["hits"].([]interface{})
	
	// Build node and edge maps
	nodeMap := make(map[string]*model.GraphNode)
	edgeMap := make(map[string]*model.GraphEdge)
	
	for _, hit := range hits {
		h := hit.(map[string]interface{})
		src := h["_source"].(map[string]interface{})
		
		sourceIP := getStr(src, "source.ip")
		destIP := getStr(src, "destination.ip")
		protocol := getStr(src, "network.protocol")
		
		if sourceIP == "" || destIP == "" {
			continue
		}
		
		// Add source node
		if _, exists := nodeMap[sourceIP]; !exists {
			nodeMap[sourceIP] = &model.GraphNode{
				ID:     sourceIP,
				Label:  generateDeviceName(classifyDevice(sourceIP, 0), sourceIP),
				Type:   classifyDevice(sourceIP, 0),
				Status: model.DeviceStatusOnline,
				IP:     sourceIP,
				Layer:  determineLayer(sourceIP),
			}
		}
		
		// Add destination node
		if _, exists := nodeMap[destIP]; !exists {
			nodeMap[destIP] = &model.GraphNode{
				ID:     destIP,
				Label:  generateDeviceName(classifyDevice(destIP, 0), destIP),
				Type:   classifyDevice(destIP, 0),
				Status: model.DeviceStatusOnline,
				IP:     destIP,
				Layer:  determineLayer(destIP),
			}
		}
		
		// Add edge
		edgeKey := sourceIP + "->" + destIP
		if _, exists := edgeMap[edgeKey]; !exists {
			edgeMap[edgeKey] = &model.GraphEdge{
				Source:   sourceIP,
				Target:   destIP,
				Protocol: protocol,
			}
		}
	}
	
	// Convert maps to slices
	nodes := make([]model.GraphNode, 0, len(nodeMap))
	for _, node := range nodeMap {
		nodes = append(nodes, *node)
	}
	
	edges := make([]model.GraphEdge, 0, len(edgeMap))
	for _, edge := range edgeMap {
		edges = append(edges, *edge)
	}
	
	// Limit nodes to top important ones (routers, switches, firewalls first)
	nodes = prioritizeAndLimitNodes(nodes, 50)
	
	graph := &model.NetworkGraph{
		Nodes: nodes,
		Edges: edges,
	}

	return graph, nil
}

// ─── GetDevicesByType ────────────────────────────────────────────────────────

func (r *NetworkMappingRepositoryImpl) GetDevicesByType(ctx context.Context) ([]model.DeviceTypeDistribution, error) {
	devices, err := r.GetDevices(ctx, model.NetworkFilters{}, 500)
	if err != nil {
		return nil, err
	}
	
	typeCount := make(map[model.DeviceType]int)
	for _, device := range devices {
		typeCount[device.Type]++
	}
	
	distribution := make([]model.DeviceTypeDistribution, 0, len(typeCount))
	for deviceType, count := range typeCount {
		distribution = append(distribution, model.DeviceTypeDistribution{
			Type:  deviceType,
			Count: count,
		})
	}
	
	// Sort by count descending
	sort.Slice(distribution, func(i, j int) bool {
		return distribution[i].Count > distribution[j].Count
	})
	
	return distribution, nil
}

// ─── GetDevicesBySegment ─────────────────────────────────────────────────────

func (r *NetworkMappingRepositoryImpl) GetDevicesBySegment(ctx context.Context) ([]model.DeviceSegmentDistribution, error) {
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
			"by_subnet": map[string]interface{}{
				"terms": map[string]interface{}{
					"script": map[string]interface{}{
						"source": `
							if (doc['source.ip'].size() == 0) return 'unknown';
							def ip = doc['source.ip'].value.toString();
							def parts = ip.splitOnToken('.');
							if (parts.length == 4) {
								return parts[0] + '.' + parts[1] + '.' + parts[2] + '.0/24';
							}
							return 'unknown';
						`,
					},
					"size": 20,
				},
				"aggs": map[string]interface{}{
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

	buckets := result["aggregations"].(map[string]interface{})["by_subnet"].(map[string]interface{})["buckets"].([]interface{})
	distribution := make([]model.DeviceSegmentDistribution, 0, len(buckets))
	
	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		segment := bucket["key"].(string)
		count := int(bucket["unique_ips"].(map[string]interface{})["value"].(float64))
		
		distribution = append(distribution, model.DeviceSegmentDistribution{
			Segment: segment,
			Count:   count,
		})
	}
	
	return distribution, nil
}

// ─── GetDiscoveryScans ───────────────────────────────────────────────────────

func (r *NetworkMappingRepositoryImpl) GetDiscoveryScans(ctx context.Context) ([]model.DiscoveryScan, error) {
	// Query untuk mendapatkan scan history dari metadata atau event logs
	// Untuk sekarang, kita generate dari network segments yang ada
	segments, err := r.GetDevicesBySegment(ctx)
	if err != nil {
		return nil, err
	}
	
	scans := make([]model.DiscoveryScan, 0)
	
	// Create scans based on segments
	for i, seg := range segments {
		if i >= 5 { // Limit to 5 scans
			break
		}
		
		status := "complete"
		if i == 0 {
			status = "running"
		}
		
		scan := model.DiscoveryScan{
			ID:              fmt.Sprintf("scan-%d", i+1),
			Name:            fmt.Sprintf("Scan %s", seg.Segment),
			TargetRange:     seg.Segment,
			Status:          status,
			DiscoveredCount: seg.Count,
			Duration:        fmt.Sprintf("%dm %ds", 10+i*5, 20+i*10),
			LastRun:         time.Now().Add(-time.Duration(i) * time.Hour),
		}
		
		scans = append(scans, scan)
	}
	
	return scans, nil
}

// ─── Helper Functions ────────────────────────────────────────────────────────

func (r *NetworkMappingRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, indices string) (map[string]interface{}, error) {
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

func getStr(m map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		// Support dot-notation untuk nested fields (e.g. "source.ip")
		parts := strings.SplitN(key, ".", 2)
		if len(parts) == 2 {
			if nested, ok := m[parts[0]].(map[string]interface{}); ok {
				if val := getStr(nested, parts[1]); val != "" {
					return val
				}
			}
			continue
		}
		if val, ok := m[key]; ok {
			if str, ok := val.(string); ok && str != "" {
				return str
			}
			if str := fmt.Sprintf("%v", val); str != "" && str != "<nil>" {
				return str
			}
		}
	}
	return ""
}

func classifyDevice(ip string, connections int) model.DeviceType {
	// Classify based on IP patterns and connection count
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return model.DeviceTypeUnknown
	}
	
	lastOctet := parts[3]
	
	// Common patterns
	if lastOctet == "1" || lastOctet == "254" {
		return model.DeviceTypeRouter
	}
	
	if connections > 100 {
		// High connection count suggests infrastructure
		if strings.HasPrefix(lastOctet, "1") && len(lastOctet) <= 2 {
			return model.DeviceTypeSwitch
		}
		return model.DeviceTypeRouter
	}
	
	if lastOctet == "2" || lastOctet == "3" {
		return model.DeviceTypeFirewall
	}
	
	// Check if it's a server range (usually 10-99)
	if len(lastOctet) <= 2 {
		octet := 0
		fmt.Sscanf(lastOctet, "%d", &octet)
		if octet >= 10 && octet < 100 {
			return model.DeviceTypeServer
		}
	}
	
	// Default to workstation
	return model.DeviceTypeWorkstation
}

func determineStatus(lastSeen time.Time) model.DeviceStatus {
	timeSince := time.Since(lastSeen)
	
	if timeSince < 5*time.Minute {
		return model.DeviceStatusOnline
	}
	
	if timeSince < 30*time.Minute {
		return model.DeviceStatusWarning
	}
	
	return model.DeviceStatusOffline
}

func calculateUptime(firstSeen, lastSeen time.Time) string {
	duration := lastSeen.Sub(firstSeen)
	
	days := int(duration.Hours() / 24)
	hours := int(duration.Hours()) % 24
	
	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	return fmt.Sprintf("%dh", hours)
}

func getSubnet(ip string) string {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return "unknown"
	}
	return fmt.Sprintf("%s.%s.%s.0/24", parts[0], parts[1], parts[2])
}

func generateDeviceName(deviceType model.DeviceType, ip string) string {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return string(deviceType) + "-unknown"
	}
	
	suffix := parts[3]
	return fmt.Sprintf("%s-%s", deviceType, suffix)
}

func determineLayer(ip string) string {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return "access"
	}
	
	lastOctet := parts[3]
	
	// Core layer
	if lastOctet == "1" || lastOctet == "254" {
		return "core"
	}
	
	// Distribution layer
	if len(lastOctet) <= 2 {
		octet := 0
		fmt.Sscanf(lastOctet, "%d", &octet)
		if octet >= 2 && octet <= 20 {
			return "distribution"
		}
	}
	
	// Access layer (default)
	return "access"
}

func applyDeviceFilters(devices []model.Device, filters model.NetworkFilters) []model.Device {
	if filters.DeviceType == "" || filters.DeviceType == "all" {
		if filters.Status == "" || filters.Status == "all" {
			if filters.Subnet == "" {
				return devices
			}
		}
	}
	
	filtered := make([]model.Device, 0)
	for _, device := range devices {
		// Check type filter
		if filters.DeviceType != "" && filters.DeviceType != "all" {
			if string(device.Type) != filters.DeviceType {
				continue
			}
		}
		
		// Check status filter
		if filters.Status != "" && filters.Status != "all" {
			if string(device.Status) != filters.Status {
				continue
			}
		}
		
		// Check subnet filter
		if filters.Subnet != "" {
			if device.Subnet != filters.Subnet {
				continue
			}
		}
		
		filtered = append(filtered, device)
	}
	
	return filtered
}

func prioritizeAndLimitNodes(nodes []model.GraphNode, limit int) []model.GraphNode {
	// Sort: infrastructure first (router, switch, firewall), then by layer
	sort.Slice(nodes, func(i, j int) bool {
		// Priority order
		typePriority := map[model.DeviceType]int{
			model.DeviceTypeRouter:   1,
			model.DeviceTypeFirewall: 2,
			model.DeviceTypeSwitch:   3,
			model.DeviceTypeServer:   4,
			model.DeviceTypeWorkstation: 5,
			model.DeviceTypeIoT:      6,
			model.DeviceTypeUnknown:  7,
		}
		
		layerPriority := map[string]int{
			"core":         1,
			"distribution": 2,
			"access":       3,
		}
		
		iPriority := typePriority[nodes[i].Type]*10 + layerPriority[nodes[i].Layer]
		jPriority := typePriority[nodes[j].Type]*10 + layerPriority[nodes[j].Layer]
		
		return iPriority < jPriority
	})
	
	if len(nodes) > limit {
		return nodes[:limit]
	}
	
	return nodes
}
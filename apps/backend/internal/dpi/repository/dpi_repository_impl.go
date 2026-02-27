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

	"backend/internal/dpi/model"
)

type DPIRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewDPIRepository(osClient *opensearch.Client) DPIRepository {
	return &DPIRepositoryImpl{osClient: osClient}
}

// ─── GetDPIStats ─────────────────────────────────────────────────────────────

func (r *DPIRepositoryImpl) GetDPIStats(ctx context.Context) (*model.DPIStats, error) {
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
			"total_bytes": map[string]interface{}{
				"sum": map[string]interface{}{
					"field": "network.bytes",
				},
			},
			"unique_protocols": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "network.transport",
				},
			},
			"suspicious_patterns": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"event.severity": map[string]interface{}{
							"gte": 3,
						},
					},
				},
			},
			"malicious_payloads": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{
						"event.outcome": "failure",
					},
				},
			},
			"blocked_packets": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{
						"event.action": "blocked",
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}

	stats := &model.DPIStats{}

	// Total packets
	stats.PacketsLast24h = int64(result["hits"].(map[string]interface{})["total"].(map[string]interface{})["value"].(float64))
	stats.PacketsAnalyzed = stats.PacketsLast24h

	// Total bytes
	if tb, ok := result["aggregations"].(map[string]interface{})["total_bytes"].(map[string]interface{}); ok {
		stats.TotalBytes = int64(tb["value"].(float64))
		stats.TotalBytesGB = float64(stats.TotalBytes) / (1024 * 1024 * 1024)
	}

	// Average packet size
	if stats.PacketsLast24h > 0 {
		stats.AvgPacketSize = stats.TotalBytes / stats.PacketsLast24h
	}

	// Unique protocols
	if up, ok := result["aggregations"].(map[string]interface{})["unique_protocols"].(map[string]interface{}); ok {
		stats.ProtocolsDetected = int(up["value"].(float64))
	}

	// Suspicious patterns
	if sp, ok := result["aggregations"].(map[string]interface{})["suspicious_patterns"].(map[string]interface{}); ok {
		stats.SuspiciousPatterns = int(sp["doc_count"].(float64))
	}

	// Malicious payloads
	if mp, ok := result["aggregations"].(map[string]interface{})["malicious_payloads"].(map[string]interface{}); ok {
		stats.MaliciousPayloads = int(mp["doc_count"].(float64))
	}

	// Blocked packets
	if bp, ok := result["aggregations"].(map[string]interface{})["blocked_packets"].(map[string]interface{}); ok {
		stats.BlockedPackets = int(bp["doc_count"].(float64))
	}

	return stats, nil
}

// ─── GetProtocolAnalysis ─────────────────────────────────────────────────────

func (r *DPIRepositoryImpl) GetProtocolAnalysis(ctx context.Context, limit int) ([]model.ProtocolAnalysis, error) {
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
					"field": "network.transport",
					"size":  limit,
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "network.bytes",
						},
					},
					"avg_bytes": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "network.bytes",
						},
					},
					"unique_flows": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"script": map[string]interface{}{
								"source": "doc['source.ip'].value + ':' + doc['destination.ip'].value",
							},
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
					"suspicious": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"event.severity": map[string]interface{}{
									"gte": 3,
								},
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

	buckets := result["aggregations"].(map[string]interface{})["by_protocol"].(map[string]interface{})["buckets"].([]interface{})
	totalHits := int64(result["hits"].(map[string]interface{})["total"].(map[string]interface{})["value"].(float64))

	protocols := make([]model.ProtocolAnalysis, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		packetCount := int64(bucket["doc_count"].(float64))
		protocol := bucket["key"].(string)

		if protocol == "" {
			protocol = "unknown"
		}

		totalBytes := int64(0)
		if tb, ok := bucket["total_bytes"].(map[string]interface{}); ok {
			totalBytes = int64(tb["value"].(float64))
		}

		avgBytes := int64(0)
		if ab, ok := bucket["avg_bytes"].(map[string]interface{}); ok {
			avgBytes = int64(ab["value"].(float64))
		}

		uniqueFlows := 0
		if uf, ok := bucket["unique_flows"].(map[string]interface{}); ok {
			uniqueFlows = int(uf["value"].(float64))
		}

		firstSeen := time.Now().Add(-24 * time.Hour)
		if fs, ok := bucket["first_seen"].(map[string]interface{}); ok {
			if fsVal, ok := fs["value"].(float64); ok {
				firstSeen = time.UnixMilli(int64(fsVal))
			}
		}

		lastSeen := time.Now()
		if ls, ok := bucket["last_seen"].(map[string]interface{}); ok {
			if lsVal, ok := ls["value"].(float64); ok {
				lastSeen = time.UnixMilli(int64(lsVal))
			}
		}

		percentage := 0.0
		if totalHits > 0 {
			percentage = (float64(packetCount) / float64(totalHits)) * 100
		}

		// Determine status
		status := model.ProtocolStatusNormal
		if susp, ok := bucket["suspicious"].(map[string]interface{}); ok {
			suspCount := int(susp["doc_count"].(float64))
			if suspCount > 0 {
				suspRate := float64(suspCount) / float64(packetCount) * 100
				if suspRate > 5 {
					status = model.ProtocolStatusSuspicious
				}
				if suspRate > 20 {
					status = model.ProtocolStatusMalicious
				}
			}
		}

		protocols = append(protocols, model.ProtocolAnalysis{
			Protocol:       strings.ToUpper(protocol),
			PacketCount:    packetCount,
			TotalBytes:     totalBytes,
			BytesHuman:     formatBytes(totalBytes),
			TrafficPercent: percentage,
			AvgPacketSize:  avgBytes,
			Status:         status,
			UniqueFlows:    uniqueFlows,
			FirstSeen:      firstSeen,
			LastSeen:       lastSeen,
		})
	}

	return protocols, nil
}

// ─── GetPacketCaptures ───────────────────────────────────────────────────────

func (r *DPIRepositoryImpl) GetPacketCaptures(ctx context.Context, filters model.DPIFilters, limit int) ([]model.PacketCapture, error) {
	mustClauses := []interface{}{
		map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-1h",
					"lte": "now",
				},
			},
		},
	}

	if filters.Protocol != "" && filters.Protocol != "all" {
		mustClauses = append(mustClauses, map[string]interface{}{
			"term": map[string]interface{}{
				"network.transport": strings.ToLower(filters.Protocol),
			},
		})
	}

	if filters.SourceIP != "" {
		mustClauses = append(mustClauses, map[string]interface{}{
			"term": map[string]interface{}{
				"source.ip": filters.SourceIP,
			},
		})
	}

	if filters.DestIP != "" {
		mustClauses = append(mustClauses, map[string]interface{}{
			"term": map[string]interface{}{
				"destination.ip": filters.DestIP,
			},
		})
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": mustClauses,
			},
		},
		"size": limit,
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
	captures := make([]model.PacketCapture, 0, len(hits))

	for _, hit := range hits {
		h := hit.(map[string]interface{})
		src := h["_source"].(map[string]interface{})

		ts, _ := time.Parse(time.RFC3339, getStr(src, "@timestamp"))

		// Parse flags
		flags := model.PacketFlags{}
		flagsStr := ""
		if tcpFlags, ok := src["tcp"].(map[string]interface{}); ok {
			if flagsVal, ok := tcpFlags["flags"].(string); ok {
				flagsStr = flagsVal
				flags = parseTCPFlags(flagsVal)
			}
		}

		// Get ports
		srcPort := getInt(src, "source.port")
		destPort := getInt(src, "destination.port")

		// Get size
		size := int64(0)
		if sizeVal, ok := src["network"].(map[string]interface{}); ok {
			if bytes, ok := sizeVal["bytes"].(float64); ok {
				size = int64(bytes)
			}
		}

		// Get protocol
		protocol := strings.ToUpper(getStr(src, "network.transport"))
		appProtocol := getStr(src, "network.protocol", "suricata.app_proto", "zeek.service")

		// Determine status
		status := model.ProtocolStatusNormal
		severity := getInt(src, "event.severity")
		if severity >= 3 {
			status = model.ProtocolStatusSuspicious
		}
		if getStr(src, "event.outcome") == "failure" {
			status = model.ProtocolStatusMalicious
		}

		capture := model.PacketCapture{
			ID:          h["_id"].(string),
			Timestamp:   ts,
			SourceIP:    getStr(src, "source.ip"),
			SourcePort:  srcPort,
			DestIP:      getStr(src, "destination.ip"),
			DestPort:    destPort,
			Protocol:    protocol,
			AppProtocol: appProtocol,
			Size:        size,
			Flags:       flags,
			FlagsString: formatTCPFlags(flags, flagsStr),
			HasPayload:  size > 54, // Standard TCP/IP header is ~54 bytes
			Status:      status,
		}

		captures = append(captures, capture)
	}

	return captures, nil
}

// ─── GetTimeline ─────────────────────────────────────────────────────────────

func (r *DPIRepositoryImpl) GetTimeline(ctx context.Context, hours int) ([]model.DPITimelinePoint, error) {
	interval := "1h"
	if hours <= 6 {
		interval = "15m"
	} else if hours <= 24 {
		interval = "1h"
	} else {
		interval = "6h"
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
					"field":          "@timestamp",
					"fixed_interval": interval,
					"min_doc_count":  0,
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "network.bytes",
						},
					},
					"protocols": map[string]interface{}{
						"cardinality": map[string]interface{}{
							"field": "network.transport",
						},
					},
					"suspicious": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"event.severity": map[string]interface{}{
									"gte": 3,
								},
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

	buckets := result["aggregations"].(map[string]interface{})["timeline"].(map[string]interface{})["buckets"].([]interface{})
	timeline := make([]model.DPITimelinePoint, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		timestamp := time.UnixMilli(int64(bucket["key"].(float64)))
		packetCount := int64(bucket["doc_count"].(float64))

		bytesTotal := int64(0)
		if tb, ok := bucket["total_bytes"].(map[string]interface{}); ok {
			bytesTotal = int64(tb["value"].(float64))
		}

		protocols := 0
		if p, ok := bucket["protocols"].(map[string]interface{}); ok {
			protocols = int(p["value"].(float64))
		}

		suspicious := 0
		if s, ok := bucket["suspicious"].(map[string]interface{}); ok {
			suspicious = int(s["doc_count"].(float64))
		}

		timeline = append(timeline, model.DPITimelinePoint{
			Timestamp:   timestamp,
			PacketCount: packetCount,
			BytesTotal:  bytesTotal,
			Protocols:   protocols,
			Suspicious:  suspicious,
		})
	}

	return timeline, nil
}

// ─── GetPayloadAnalysis ──────────────────────────────────────────────────────

func (r *DPIRepositoryImpl) GetPayloadAnalysis(ctx context.Context) ([]model.PayloadAnalysis, error) {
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
			"by_payload_type": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "event.dataset",
					"size":  20,
				},
				"aggs": map[string]interface{}{
					"total_size": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "network.bytes",
						},
					},
					"suspicious": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"event.severity": map[string]interface{}{
									"gte": 3,
								},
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

	buckets := result["aggregations"].(map[string]interface{})["by_payload_type"].(map[string]interface{})["buckets"].([]interface{})
	totalHits := int64(result["hits"].(map[string]interface{})["total"].(map[string]interface{})["value"].(float64))

	payloads := make([]model.PayloadAnalysis, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		count := int64(bucket["doc_count"].(float64))
		payloadType := bucket["key"].(string)

		totalSize := int64(0)
		if ts, ok := bucket["total_size"].(map[string]interface{}); ok {
			totalSize = int64(ts["value"].(float64))
		}

		percentage := 0.0
		if totalHits > 0 {
			percentage = (float64(count) / float64(totalHits)) * 100
		}

		suspiciousRate := 0.0
		if susp, ok := bucket["suspicious"].(map[string]interface{}); ok {
			suspCount := int(susp["doc_count"].(float64))
			if count > 0 {
				suspiciousRate = (float64(suspCount) / float64(count)) * 100
			}
		}

		payloads = append(payloads, model.PayloadAnalysis{
			PayloadType:    payloadType,
			Count:          count,
			TotalSize:      totalSize,
			Percentage:     percentage,
			SuspiciousRate: suspiciousRate,
		})
	}

	// Sort by count descending
	sort.Slice(payloads, func(i, j int) bool {
		return payloads[i].Count > payloads[j].Count
	})

	return payloads, nil
}

// ─── GetApplicationProtocols ─────────────────────────────────────────────────

func (r *DPIRepositoryImpl) GetApplicationProtocols(ctx context.Context, limit int) ([]model.ApplicationProtocol, error) {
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
			"by_app_proto": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "network.protocol",
					"size":  limit,
				},
				"aggs": map[string]interface{}{
					"total_bytes": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "network.bytes",
						},
					},
					"common_port": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "destination.port",
							"size":  1,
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

	buckets := result["aggregations"].(map[string]interface{})["by_app_proto"].(map[string]interface{})["buckets"].([]interface{})
	totalHits := int64(result["hits"].(map[string]interface{})["total"].(map[string]interface{})["value"].(float64))

	appProtos := make([]model.ApplicationProtocol, 0, len(buckets))

	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		count := int64(bucket["doc_count"].(float64))
		protocol := bucket["key"].(string)

		if protocol == "" {
			protocol = "unknown"
		}

		bytes := int64(0)
		if tb, ok := bucket["total_bytes"].(map[string]interface{}); ok {
			bytes = int64(tb["value"].(float64))
		}

		percentage := 0.0
		if totalHits > 0 {
			percentage = (float64(count) / float64(totalHits)) * 100
		}

		port := 0
		if cp, ok := bucket["common_port"].(map[string]interface{}); ok {
			if buckets, ok := cp["buckets"].([]interface{}); ok && len(buckets) > 0 {
				port = int(buckets[0].(map[string]interface{})["key"].(float64))
			}
		}

		description := getProtocolDescription(protocol, port)

		appProtos = append(appProtos, model.ApplicationProtocol{
			Protocol:    strings.ToUpper(protocol),
			Count:       count,
			Bytes:       bytes,
			Percentage:  percentage,
			Port:        port,
			Description: description,
		})
	}

	return appProtos, nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func (r *DPIRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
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

func getStr(src map[string]interface{}, fields ...string) string {
	for _, f := range fields {
		if strings.Contains(f, ".") {
			parts := strings.Split(f, ".")
			current := src
			for i, part := range parts {
				if val, ok := current[part]; ok {
					if i == len(parts)-1 {
						if str, ok := val.(string); ok {
							return str
						}
					} else if next, ok := val.(map[string]interface{}); ok {
						current = next
					} else {
						break
					}
				} else {
					break
				}
			}
		} else if v, ok := src[f].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func getInt(src map[string]interface{}, fields ...string) int {
	for _, f := range fields {
		if strings.Contains(f, ".") {
			parts := strings.Split(f, ".")
			current := src
			for i, part := range parts {
				if val, ok := current[part]; ok {
					if i == len(parts)-1 {
						if num, ok := val.(float64); ok {
							return int(num)
						}
					} else if next, ok := val.(map[string]interface{}); ok {
						current = next
					} else {
						break
					}
				} else {
					break
				}
			}
		} else if v, ok := src[f].(float64); ok {
			return int(v)
		}
	}
	return 0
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

func parseTCPFlags(flagsStr string) model.PacketFlags {
	flags := model.PacketFlags{}
	flagsUpper := strings.ToUpper(flagsStr)
	
	flags.SYN = strings.Contains(flagsUpper, "S")
	flags.ACK = strings.Contains(flagsUpper, "A")
	flags.FIN = strings.Contains(flagsUpper, "F")
	flags.RST = strings.Contains(flagsUpper, "R")
	flags.PSH = strings.Contains(flagsUpper, "P")
	flags.URG = strings.Contains(flagsUpper, "U")
	
	return flags
}

func formatTCPFlags(flags model.PacketFlags, original string) string {
	if original != "" {
		return original
	}
	
	var parts []string
	if flags.SYN {
		parts = append(parts, "SYN")
	}
	if flags.ACK {
		parts = append(parts, "ACK")
	}
	if flags.FIN {
		parts = append(parts, "FIN")
	}
	if flags.RST {
		parts = append(parts, "RST")
	}
	if flags.PSH {
		parts = append(parts, "PSH")
	}
	if flags.URG {
		parts = append(parts, "URG")
	}
	
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, ", ")
}

func getProtocolDescription(protocol string, port int) string {
	descriptions := map[string]string{
		"http":  "Hypertext Transfer Protocol",
		"https": "HTTP Secure",
		"dns":   "Domain Name System",
		"ssh":   "Secure Shell",
		"ftp":   "File Transfer Protocol",
		"smtp":  "Simple Mail Transfer Protocol",
		"pop3":  "Post Office Protocol v3",
		"imap":  "Internet Message Access Protocol",
		"tls":   "Transport Layer Security",
		"ssl":   "Secure Sockets Layer",
	}

	protocolLower := strings.ToLower(protocol)
	if desc, ok := descriptions[protocolLower]; ok {
		return desc
	}

	// Port-based description
	portDescriptions := map[int]string{
		80:   "HTTP",
		443:  "HTTPS",
		53:   "DNS",
		22:   "SSH",
		21:   "FTP",
		25:   "SMTP",
		110:  "POP3",
		143:  "IMAP",
		3389: "RDP",
		3306: "MySQL",
		5432: "PostgreSQL",
	}

	if desc, ok := portDescriptions[port]; ok {
		return desc
	}

	return "Application Protocol"
}
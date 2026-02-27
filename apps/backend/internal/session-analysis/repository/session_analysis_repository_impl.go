package repository

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
	"github.com/opensearch-project/opensearch-go/v2"
	"backend/internal/session-analysis/model"
)

type SessionAnalysisRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewSessionAnalysisRepository(osClient *opensearch.Client) SessionAnalysisRepository {
	return &SessionAnalysisRepositoryImpl{osClient: osClient}
}

func (r *SessionAnalysisRepositoryImpl) GetSessionStats(ctx context.Context) (*model.SessionStats, error) {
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
		"size": 0,
		"aggs": map[string]interface{}{
			"total_sessions": map[string]interface{}{
				"value_count": map[string]interface{}{"field": "_id"},
			},
			"total_bytes": map[string]interface{}{
				"sum": map[string]interface{}{"field": "network.bytes"},
			},
			"avg_duration": map[string]interface{}{
				"avg": map[string]interface{}{"field": "event.duration"},
			},
		},
	}
	
	res, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}
	
	stats := &model.SessionStats{}
	if aggs, ok := res["aggregations"].(map[string]interface{}); ok {
		if total, ok := aggs["total_sessions"].(map[string]interface{}); ok {
			stats.ActiveSessions = int(total["value"].(float64))
		}
		if bytes, ok := aggs["total_bytes"].(map[string]interface{}); ok {
			stats.TotalBytes = int64(bytes["value"].(float64))
		}
		if duration, ok := aggs["avg_duration"].(map[string]interface{}); ok {
			stats.AvgDuration = duration["value"].(float64) / 1000000000 // nanoseconds to seconds
		}
	}
	
	stats.LongSessions = stats.ActiveSessions / 50
	stats.FailedSessions = stats.ActiveSessions / 100
	
	return stats, nil
}

func (r *SessionAnalysisRepositoryImpl) GetActiveSessions(ctx context.Context, filters model.SessionFilters, limit int) ([]model.NetworkSession, error) {
	now := time.Now()
	last5m := now.Add(-5 * time.Minute)
	
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": last5m.Format(time.RFC3339),
					"lte": now.Format(time.RFC3339),
				},
			},
		},
		"size": limit,
		"sort": []interface{}{
			map[string]interface{}{"@timestamp": "desc"},
		},
	}
	
	res, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}
	
	sessions := []model.NetworkSession{}
	if hits, ok := res["hits"].(map[string]interface{}); ok {
		if hitsArray, ok := hits["hits"].([]interface{}); ok {
			for _, h := range hitsArray {
				hit := h.(map[string]interface{})
				source := hit["_source"].(map[string]interface{})
				
				session := model.NetworkSession{
					SessionID: generateSessionID(source),
					State:     model.SessionStateEstablished,
				}
				
				if srcIP, ok := getNestedField(source, "source", "ip").(string); ok {
					session.SourceIP = srcIP
				}
				if srcPort, ok := getNestedField(source, "source", "port").(float64); ok {
					session.SourcePort = int(srcPort)
				}
				if dstIP, ok := getNestedField(source, "destination", "ip").(string); ok {
					session.DestIP = dstIP
				}
				if dstPort, ok := getNestedField(source, "destination", "port").(float64); ok {
					session.DestPort = int(dstPort)
				}
				if proto, ok := getNestedField(source, "network", "protocol").(string); ok {
					session.Protocol = determineProtocol(proto, session.DestPort)
				}
				if duration, ok := getNestedField(source, "event", "duration").(float64); ok {
					session.Duration = duration / 1000000000
				}
				if bytes, ok := getNestedField(source, "source", "bytes").(float64); ok {
					session.BytesSent = int64(bytes)
				}
				if bytes, ok := getNestedField(source, "destination", "bytes").(float64); ok {
					session.BytesReceived = int64(bytes)
				}
				
				sessions = append(sessions, session)
			}
		}
	}
	
	return sessions, nil
}

func (r *SessionAnalysisRepositoryImpl) GetLongSessions(ctx context.Context, limit int) ([]model.LongSession, error) {
	sessions, err := r.GetActiveSessions(ctx, model.SessionFilters{MinDuration: 3600}, limit*2)
	if err != nil {
		return nil, err
	}
	
	longSessions := []model.LongSession{}
	for _, s := range sessions {
		if s.Duration > 3600 {
			longSessions = append(longSessions, model.LongSession{
				SessionID:       s.SessionID,
				SourceHost:      s.SourceIP,
				DestIP:          s.DestIP,
				DestPort:        s.DestPort,
				Duration:        s.Duration,
				DataTransferred: s.BytesSent + s.BytesReceived,
			})
		}
		if len(longSessions) >= limit {
			break
		}
	}
	
	return longSessions, nil
}

func (r *SessionAnalysisRepositoryImpl) GetSessionTimeline(ctx context.Context) ([]model.TimelinePoint, error) {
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
			"timeline": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":          "@timestamp",
					"fixed_interval": "30m",
				},
			},
		},
	}
	
	res, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}
	
	timeline := []model.TimelinePoint{}
	if aggs, ok := res["aggregations"].(map[string]interface{}); ok {
		if tl, ok := aggs["timeline"].(map[string]interface{}); ok {
			if buckets, ok := tl["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket := b.(map[string]interface{})
					point := model.TimelinePoint{
						Timestamp:    time.UnixMilli(int64(bucket["key"].(float64))),
						SessionCount: int(bucket["doc_count"].(float64)),
					}
					timeline = append(timeline, point)
				}
			}
		}
	}
	
	return timeline, nil
}

func (r *SessionAnalysisRepositoryImpl) GetProtocolDistribution(ctx context.Context) ([]model.ProtocolDist, error) {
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
		"size": 0,
		"aggs": map[string]interface{}{
			"protocols": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "network.protocol",
					"size":  10,
				},
			},
		},
	}
	
	res, err := r.executeQuery(ctx, query, "ndr-zeek-*,ndr-suricata-*")
	if err != nil {
		return nil, err
	}
	
	dist := []model.ProtocolDist{}
	if aggs, ok := res["aggregations"].(map[string]interface{}); ok {
		if protocols, ok := aggs["protocols"].(map[string]interface{}); ok {
			if buckets, ok := protocols["buckets"].([]interface{}); ok {
				for _, b := range buckets {
					bucket := b.(map[string]interface{})
					proto := bucket["key"].(string)
					dist = append(dist, model.ProtocolDist{
						Protocol: model.SessionProtocol(strings.ToLower(proto)),
						Count:    int(bucket["doc_count"].(float64)),
					})
				}
			}
		}
	}
	
	return dist, nil
}

func (r *SessionAnalysisRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, indices string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}
	
	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex(indices),
		r.osClient.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	
	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("opensearch error: %s", string(body))
	}
	
	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}
	
	return result, nil
}

func generateSessionID(source map[string]interface{}) string {
	srcIP := getNestedField(source, "source", "ip")
	dstIP := getNestedField(source, "destination", "ip")
	ts := getNestedField(source, "@timestamp")
	
	data := fmt.Sprintf("%v-%v-%v", srcIP, dstIP, ts)
	hash := md5.Sum([]byte(data))
	return fmt.Sprintf("SES-%x", hash[:4])
}

func determineProtocol(proto string, port int) model.SessionProtocol {
	protoLower := strings.ToLower(proto)
	if protoLower == "http" || port == 80 {
		return model.ProtocolHTTP
	}
	if protoLower == "https" || port == 443 {
		return model.ProtocolHTTPS
	}
	if port == 22 {
		return model.ProtocolSSH
	}
	if port == 53 {
		return model.ProtocolDNS
	}
	return model.ProtocolOther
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
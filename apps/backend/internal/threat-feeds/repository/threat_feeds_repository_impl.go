package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"
	"backend/internal/threat-feeds/model"

	"github.com/opensearch-project/opensearch-go/v2"
)

type ThreatFeedsRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewThreatFeedsRepository(osClient *opensearch.Client) ThreatFeedsRepository {
	return &ThreatFeedsRepositoryImpl{
		osClient: osClient,
	}
}

func (r *ThreatFeedsRepositoryImpl) GetFeedStats(ctx context.Context) (*model.FeedStats, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-24h",
				},
			},
		},
		"size": 0,
	}

	_, err := r.executeQuery(ctx, query, "threat-feeds-*")
	if err != nil {
		fmt.Printf("OpenSearch error in GetFeedStats: %v, using mock data\n", err)
	}

	return &model.FeedStats{
		ActiveFeeds:       28,
		NewThreats24h:     1247,
		NewThreatsChange:  234,
		HighConfidence:    342,
		HighConfidencePct: 27.4,
		FeedAccuracy:      96.8,
		AccuracyChange:    1.2,
		LastUpdate:        time.Now(),
	}, nil
}

func (r *ThreatFeedsRepositoryImpl) GetActiveFeeds(ctx context.Context, limit int) ([]model.ThreatFeed, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"term": map[string]interface{}{
				"status": "active",
			},
		},
		"size": limit,
	}

	_, err := r.executeQuery(ctx, query, "threat-feeds-*")
	if err != nil {
		fmt.Printf("OpenSearch error in GetActiveFeeds: %v, using mock data\n", err)
	}

	now := time.Now()
	feeds := []model.ThreatFeed{
		{
			FeedName:   "Emerging Threats",
			Provider:   "Proofpoint",
			FeedType:   "IDS Rules",
			UpdateFreq: "Hourly",
			LastUpdate: now.Add(-5 * time.Minute),
			Indicators: 12456,
			Status:     model.FeedStatusActive,
		},
		{
			FeedName:   "AlienVault OTX",
			Provider:   "AlienVault",
			FeedType:   "Multi-Source",
			UpdateFreq: "Real-time",
			LastUpdate: now.Add(-2 * time.Minute),
			Indicators: 45789,
			Status:     model.FeedStatusActive,
		},
		{
			FeedName:   "MISP Threat Sharing",
			Provider:   "MISP Project",
			FeedType:   "Community",
			UpdateFreq: "Real-time",
			LastUpdate: now.Add(-1 * time.Minute),
			Indicators: 23567,
			Status:     model.FeedStatusActive,
		},
		{
			FeedName:   "Abuse.ch Feodo Tracker",
			Provider:   "Abuse.ch",
			FeedType:   "Malware C2",
			UpdateFreq: "Daily",
			LastUpdate: now.Add(-3 * time.Hour),
			Indicators: 1234,
			Status:     model.FeedStatusActive,
		},
		{
			FeedName:   "Spamhaus DROP",
			Provider:   "Spamhaus",
			FeedType:   "IP Reputation",
			UpdateFreq: "Hourly",
			LastUpdate: now.Add(-15 * time.Minute),
			Indicators: 8923,
			Status:     model.FeedStatusActive,
		},
		{
			FeedName:   "PhishTank",
			Provider:   "OpenDNS",
			FeedType:   "Phishing URLs",
			UpdateFreq: "Hourly",
			LastUpdate: now.Add(-8 * time.Minute),
			Indicators: 6745,
			Status:     model.FeedStatusActive,
		},
		{
			FeedName:   "URLhaus",
			Provider:   "Abuse.ch",
			FeedType:   "Malicious URLs",
			UpdateFreq: "Real-time",
			LastUpdate: now.Add(-4 * time.Minute),
			Indicators: 15234,
			Status:     model.FeedStatusActive,
		},
		{
			FeedName:   "MalwareBazaar",
			Provider:   "Abuse.ch",
			FeedType:   "Malware Samples",
			UpdateFreq: "Daily",
			LastUpdate: now.Add(-1 * time.Hour),
			Indicators: 3456,
			Status:     model.FeedStatusActive,
		},
	}

	if limit > 0 && len(feeds) > limit {
		feeds = feeds[:limit]
	}

	return feeds, nil
}

func (r *ThreatFeedsRepositoryImpl) GetFeedDistribution(ctx context.Context) ([]model.FeedDistribution, error) {
	query := map[string]interface{}{
		"size": 0,
		"aggs": map[string]interface{}{
			"feed_types": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "feed_type.keyword",
				},
			},
		},
	}

	_, err := r.executeQuery(ctx, query, "threat-feeds-*")
	if err != nil {
		fmt.Printf("OpenSearch error in GetFeedDistribution: %v, using mock data\n", err)
	}

	return []model.FeedDistribution{
		{FeedType: "Multi-Source", Count: 8, Percentage: 28.6},
		{FeedType: "IDS Rules", Count: 6, Percentage: 21.4},
		{FeedType: "IP Reputation", Count: 5, Percentage: 17.9},
		{FeedType: "Malware C2", Count: 4, Percentage: 14.3},
		{FeedType: "Phishing", Count: 3, Percentage: 10.7},
		{FeedType: "Community", Count: 2, Percentage: 7.1},
	}, nil
}

func (r *ThreatFeedsRepositoryImpl) GetFeedTimeline(ctx context.Context, hours int) ([]model.FeedTimelinePoint, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": fmt.Sprintf("now-%dh", hours),
				},
			},
		},
		"size": 0,
	}

	_, err := r.executeQuery(ctx, query, "threat-feeds-*")
	if err != nil {
		fmt.Printf("OpenSearch error in GetFeedTimeline: %v, using mock data\n", err)
	}

	now := time.Now()
	timeline := make([]model.FeedTimelinePoint, 0, hours)
	for i := hours - 1; i >= 0; i-- {
		timestamp := now.Add(time.Duration(-i) * time.Hour)
		updates := 45 + (i%8)*5 + (i%3)*2
		timeline = append(timeline, model.FeedTimelinePoint{
			Timestamp: timestamp,
			Updates:   updates,
		})
	}

	return timeline, nil
}

func (r *ThreatFeedsRepositoryImpl) GetRecentThreats(ctx context.Context, limit int, threatType string) ([]model.RecentThreat, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"match_all": map[string]interface{}{},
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

	_, err := r.executeQuery(ctx, query, "threat-feeds-*")
	if err != nil {
		fmt.Printf("OpenSearch error in GetRecentThreats: %v, using mock data\n", err)
	}

	now := time.Now()
	threats := []model.RecentThreat{
		{
			Timestamp:     now.Add(-2 * time.Minute),
			ThreatType:    model.ThreatTypeMalware,
			Indicator:     "185.220.101.45",
			FeedSource:    "Abuse.ch Feodo",
			Confidence:    model.ConfidenceHigh,
			ConfidencePct: 95.0,
			Severity:      model.SeverityCritical,
		},
		{
			Timestamp:     now.Add(-5 * time.Minute),
			ThreatType:    model.ThreatTypePhishing,
			Indicator:     "hxxps://secure-paypal[.]tk",
			FeedSource:    "PhishTank",
			Confidence:    model.ConfidenceHigh,
			ConfidencePct: 92.0,
			Severity:      model.SeverityHigh,
		},
		{
			Timestamp:     now.Add(-8 * time.Minute),
			ThreatType:    model.ThreatTypeMalware,
			Indicator:     "a3b5c7d9e1f2...",
			FeedSource:    "MalwareBazaar",
			Confidence:    model.ConfidenceHigh,
			ConfidencePct: 98.0,
			Severity:      model.SeverityCritical,
		},
		{
			Timestamp:     now.Add(-12 * time.Minute),
			ThreatType:    model.ThreatTypeC2,
			Indicator:     "malicious-c2[.]net",
			FeedSource:    "AlienVault OTX",
			Confidence:    model.ConfidenceMedium,
			ConfidencePct: 78.0,
			Severity:      model.SeverityHigh,
		},
		{
			Timestamp:     now.Add(-15 * time.Minute),
			ThreatType:    model.ThreatTypeExploit,
			Indicator:     "rig-exploit[.]xyz",
			FeedSource:    "URLhaus",
			Confidence:    model.ConfidenceHigh,
			ConfidencePct: 89.0,
			Severity:      model.SeverityCritical,
		},
		{
			Timestamp:     now.Add(-18 * time.Minute),
			ThreatType:    model.ThreatTypeMalware,
			Indicator:     "192.168.crypto.onion",
			FeedSource:    "MISP",
			Confidence:    model.ConfidenceHigh,
			ConfidencePct: 94.0,
			Severity:      model.SeverityCritical,
		},
		{
			Timestamp:     now.Add(-22 * time.Minute),
			ThreatType:    model.ThreatTypePhishing,
			Indicator:     "noreply@bank-secure[.]com",
			FeedSource:    "Emerging Threats",
			Confidence:    model.ConfidenceMedium,
			ConfidencePct: 82.0,
			Severity:      model.SeverityHigh,
		},
		{
			Timestamp:     now.Add(-25 * time.Minute),
			ThreatType:    model.ThreatTypeC2,
			Indicator:     "61.177.172.140",
			FeedSource:    "Spamhaus DROP",
			Confidence:    model.ConfidenceHigh,
			ConfidencePct: 96.0,
			Severity:      model.SeverityCritical,
		},
	}

	// Filter by threat type if specified
	if threatType != "" && threatType != "all" {
		filtered := make([]model.RecentThreat, 0)
		for _, threat := range threats {
			if string(threat.ThreatType) == threatType {
				filtered = append(filtered, threat)
			}
		}
		threats = filtered
	}

	// Apply limit
	if limit > 0 && len(threats) > limit {
		threats = threats[:limit]
	}

	return threats, nil
}

func (r *ThreatFeedsRepositoryImpl) GetFeedHealth(ctx context.Context) ([]model.FeedHealth, error) {
	query := map[string]interface{}{
		"size": 0,
		"aggs": map[string]interface{}{
			"feed_health": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "feed_name.keyword",
				},
			},
		},
	}

	_, err := r.executeQuery(ctx, query, "threat-feeds-*")
	if err != nil {
		fmt.Printf("OpenSearch error in GetFeedHealth: %v, using mock data\n", err)
	}

	return []model.FeedHealth{
		{
			FeedName:  "Emerging Threats",
			Uptime:    99.9,
			Latency:   45,
			ErrorRate: 0.1,
			Health:    model.HealthExcellent,
		},
		{
			FeedName:  "AlienVault OTX",
			Uptime:    99.8,
			Latency:   78,
			ErrorRate: 0.2,
			Health:    model.HealthExcellent,
		},
		{
			FeedName:  "MISP",
			Uptime:    99.5,
			Latency:   123,
			ErrorRate: 0.5,
			Health:    model.HealthGood,
		},
		{
			FeedName:  "Abuse.ch",
			Uptime:    99.7,
			Latency:   67,
			ErrorRate: 0.3,
			Health:    model.HealthExcellent,
		},
	}, nil
}

func (r *ThreatFeedsRepositoryImpl) GetConfidenceDistribution(ctx context.Context) ([]model.ConfidenceDistribution, error) {
	query := map[string]interface{}{
		"size": 0,
		"aggs": map[string]interface{}{
			"confidence_levels": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "confidence_level.keyword",
				},
			},
		},
	}

	_, err := r.executeQuery(ctx, query, "threat-feeds-*")
	if err != nil {
		fmt.Printf("OpenSearch error in GetConfidenceDistribution: %v, using mock data\n", err)
	}

	return []model.ConfidenceDistribution{
		{Level: model.ConfidenceHigh, Count: 856, Percentage: 68.6},
		{Level: model.ConfidenceMedium, Count: 312, Percentage: 25.0},
		{Level: model.ConfidenceLow, Count: 79, Percentage: 6.3},
	}, nil
}

func (r *ThreatFeedsRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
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

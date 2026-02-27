package model

import "time"

type FeedStatus string

const (
	FeedStatusActive   FeedStatus = "active"
	FeedStatusInactive FeedStatus = "inactive"
	FeedStatusError    FeedStatus = "error"
)

type ThreatType string

const (
	ThreatTypeMalware  ThreatType = "malware"
	ThreatTypePhishing ThreatType = "phishing"
	ThreatTypeC2       ThreatType = "c2"
	ThreatTypeExploit  ThreatType = "exploit"
)

type ConfidenceLevel string

const (
	ConfidenceHigh   ConfidenceLevel = "high"
	ConfidenceMedium ConfidenceLevel = "medium"
	ConfidenceLow    ConfidenceLevel = "low"
)

type SeverityLevel string

const (
	SeverityCritical SeverityLevel = "critical"
	SeverityHigh     SeverityLevel = "high"
	SeverityMedium   SeverityLevel = "medium"
	SeverityLow      SeverityLevel = "low"
)

type HealthStatus string

const (
	HealthExcellent HealthStatus = "excellent"
	HealthGood      HealthStatus = "good"
	HealthFair      HealthStatus = "fair"
	HealthPoor      HealthStatus = "poor"
)

// FeedStats represents overall feed statistics
type FeedStats struct {
	ActiveFeeds      int       `json:"activeFeeds"`
	NewThreats24h    int       `json:"newThreats24h"`
	NewThreatsChange int       `json:"newThreatsChange"`
	HighConfidence   int       `json:"highConfidence"`
	HighConfidencePct float64  `json:"highConfidencePct"`
	FeedAccuracy     float64   `json:"feedAccuracy"`
	AccuracyChange   float64   `json:"accuracyChange"`
	LastUpdate       time.Time `json:"lastUpdate"`
}

// ThreatFeed represents a threat intelligence feed
type ThreatFeed struct {
	FeedName      string     `json:"feedName"`
	Provider      string     `json:"provider"`
	FeedType      string     `json:"feedType"`
	UpdateFreq    string     `json:"updateFreq"`
	LastUpdate    time.Time  `json:"lastUpdate"`
	Indicators    int        `json:"indicators"`
	Status        FeedStatus `json:"status"`
}

// FeedDistribution represents feed type distribution
type FeedDistribution struct {
	FeedType   string  `json:"feedType"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// FeedTimelinePoint represents feed updates over time
type FeedTimelinePoint struct {
	Timestamp time.Time `json:"timestamp"`
	Updates   int       `json:"updates"`
}

// RecentThreat represents a recent threat from feeds
type RecentThreat struct {
	Timestamp  time.Time       `json:"timestamp"`
	ThreatType ThreatType      `json:"threatType"`
	Indicator  string          `json:"indicator"`
	FeedSource string          `json:"feedSource"`
	Confidence ConfidenceLevel `json:"confidence"`
	ConfidencePct float64      `json:"confidencePct"`
	Severity   SeverityLevel   `json:"severity"`
}

// FeedHealth represents feed health metrics
type FeedHealth struct {
	FeedName  string       `json:"feedName"`
	Uptime    float64      `json:"uptime"`
	Latency   int          `json:"latency"`
	ErrorRate float64      `json:"errorRate"`
	Health    HealthStatus `json:"health"`
}

// ConfidenceDistribution represents confidence level distribution
type ConfidenceDistribution struct {
	Level      ConfidenceLevel `json:"level"`
	Count      int             `json:"count"`
	Percentage float64         `json:"percentage"`
}

// ThreatFeedsData represents all threat feeds data
type ThreatFeedsData struct {
	Stats                  FeedStats                    `json:"stats"`
	ActiveFeeds            []ThreatFeed                 `json:"activeFeeds"`
	FeedDistribution       []FeedDistribution           `json:"feedDistribution"`
	FeedTimeline           []FeedTimelinePoint          `json:"feedTimeline"`
	RecentThreats          []RecentThreat               `json:"recentThreats"`
	FeedHealth             []FeedHealth                 `json:"feedHealth"`
	ConfidenceDistribution []ConfidenceDistribution     `json:"confidenceDistribution"`
}

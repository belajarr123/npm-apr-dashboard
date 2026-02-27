package model

import "time"

// TimeRange filter
type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

func ParseTimeRange(s string) TimeRange {
	switch s {
	case "1h":
		return TimeRange1H
	case "6h":
		return TimeRange6H
	case "24h":
		return TimeRange24H
	case "30d":
		return TimeRange30D
	default:
		return TimeRange7D
	}
}

// ─── Top-level response ───────────────────────────────────────────────────────

type ThreatIntelligenceData struct {
	Stats               IntelStats       `json:"stats"`
	IocTypeDistribution []IocTypeItem    `json:"iocTypeDistribution"`
	RecentSourceIPs     []SourceIPEntry  `json:"recentSourceIPs"`
	Campaigns           []ThreatCampaign `json:"campaigns"`
	CampaignTrends      []CampaignTrend  `json:"campaignTrends"`
	LastUpdate          time.Time        `json:"lastUpdate"`
}

// ─── Stats ────────────────────────────────────────────────────────────────────
// BACKWARD COMPAT: activeFeeds dipertahankan sebagai alias ActiveThreatTypes
// agar frontend yang masih menggunakan stats.activeFeeds tidak crash.

type IntelStats struct {
	IOCCount            int     `json:"iocCount"`
	IOCChangePercent    float64 `json:"iocChangePercent"`
	IOCToday            int     `json:"iocToday"`
	ActiveFeeds         int     `json:"activeFeeds"`         // json key dipertahankan untuk compat frontend
	ActiveThreatTypes   int     `json:"activeThreatTypes"`   // alias yang sama, field baru
	HighConfidence      int     `json:"highConfidence"`
	HighConfidenceToday int     `json:"highConfidenceToday"`
	HighChangePercent   float64 `json:"highChangePercent"`
	MatchingIPs         int     `json:"matchingIPs"`
}

// ─── IOC Type Distribution ────────────────────────────────────────────────────

type IocTypeItem struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// ─── Recent Source IPs ────────────────────────────────────────────────────────

type SourceIPEntry struct {
	IPAddress   string `json:"ipAddress"`
	Country     string `json:"country"`
	CountryCode string `json:"countryCode"`
	ThreatType  string `json:"threatType"`
	Severity    string `json:"severity"`
	AlertCount  int    `json:"alertCount"`
	LastSeen    string `json:"lastSeen"`
	Protocol    string `json:"protocol"`
}

// ─── Campaigns ────────────────────────────────────────────────────────────────

type ThreatCampaign struct {
	Severity    string   `json:"severity"`
	Date        string   `json:"date"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	IOCs        int      `json:"iocs"`
	Victims     int      `json:"victims"`
	Confidence  int      `json:"confidence"`
}

// ─── Campaign Trends ──────────────────────────────────────────────────────────

type CampaignTrend struct {
	Label  string       `json:"label"`
	Points []IntelPoint `json:"points"`
}

// IntelPoint: Timestamp sebagai string RFC3339 (bukan time.Time) untuk menghindari
// format ambiguity di frontend chart library. Chart library seperti recharts
// memerlukan nilai yang bisa di-.toString() — string selalu aman.
type IntelPoint struct {
	Timestamp string `json:"timestamp"` // RFC3339 string, e.g. "2024-02-17T15:04:05+07:00"
	Count     int    `json:"count"`
}
package model

import "time"

// ─── Reputation & Threat Level enums ─────────────────────────────────────────

type ReputationScore string

const (
	ReputationClean      ReputationScore = "clean"
	ReputationSuspicious ReputationScore = "suspicious"
	ReputationMalicious  ReputationScore = "malicious"
	ReputationCritical   ReputationScore = "critical"
)

type ThreatCategory string

const (
	ThreatCategoryMalware    ThreatCategory = "malware"
	ThreatCategoryPhishing   ThreatCategory = "phishing"
	ThreatCategoryBotnet     ThreatCategory = "botnet"
	ThreatCategoryScanning   ThreatCategory = "scanning"
	ThreatCategoryBruteForce ThreatCategory = "brute_force"
	ThreatCategoryDDoS       ThreatCategory = "ddos"
	ThreatCategoryC2         ThreatCategory = "c2"
	ThreatCategoryUnknown    ThreatCategory = "unknown"
)

// ─── Top-level response ──────────────────────────────────────────────────────

type IPReputationData struct {
	Stats            ReputationStats       `json:"stats"`
	TopMaliciousIPs  []IPReputation        `json:"topMaliciousIPs"`
	RecentActivity   []ActivityEntry       `json:"recentActivity"`
	ThreatsByCategory []ThreatDistribution `json:"threatsByCategory"`
	GeoDistribution  []GeoLocation         `json:"geoDistribution"`
	ReputationTrend  []TrendPoint          `json:"reputationTrend"`
	Blocklists       []BlocklistEntry      `json:"blocklists"`
	LastUpdate       time.Time             `json:"lastUpdate"`
}

// ─── Stats ───────────────────────────────────────────────────────────────────

type ReputationStats struct {
	TotalScannedIPs   int     `json:"totalScannedIPs"`
	MaliciousIPs      int     `json:"maliciousIPs"`
	SuspiciousIPs     int     `json:"suspiciousIPs"`
	BlockedIPs        int     `json:"blockedIPs"`
	RiskScore         float64 `json:"riskScore"`         // 0-100
	ThreatIncrease    int     `json:"threatIncrease"`    // percentage change
	NewThreatsToday   int     `json:"newThreatsToday"`
	BlocklistHits     int     `json:"blocklistHits"`
}

// ─── IP Reputation Entry ─────────────────────────────────────────────────────

type IPReputation struct {
	IPAddress        string          `json:"ipAddress"`
	ReputationScore  ReputationScore `json:"reputationScore"`
	RiskLevel        int             `json:"riskLevel"` // 0-100
	ThreatCategory   ThreatCategory  `json:"threatCategory"`
	Country          string          `json:"country"`
	CountryCode      string          `json:"countryCode"`
	TotalConnections int             `json:"totalConnections"`
	MaliciousCount   int             `json:"maliciousCount"`
	LastSeen         time.Time       `json:"lastSeen"`
	FirstSeen        time.Time       `json:"firstSeen"`
	IsBlocked        bool            `json:"isBlocked"`
	BlocklistNames   []string        `json:"blocklistNames,omitempty"`
}

// ─── Activity Feed ───────────────────────────────────────────────────────────

type ActivityEntry struct {
	ID               string          `json:"id"`
	Timestamp        time.Time       `json:"timestamp"`
	IPAddress        string          `json:"ipAddress"`
	Activity         string          `json:"activity"`
	ThreatCategory   ThreatCategory  `json:"threatCategory"`
	ReputationScore  ReputationScore `json:"reputationScore"`
	TargetIP         string          `json:"targetIp"`
	Protocol         string          `json:"protocol"`
	Severity         string          `json:"severity"`
	Details          string          `json:"details"`
}

// ─── Threat Distribution ─────────────────────────────────────────────────────

type ThreatDistribution struct {
	Category ThreatCategory `json:"category"`
	Count    int            `json:"count"`
	Percentage float64      `json:"percentage"`
}

// ─── Geo Location ────────────────────────────────────────────────────────────

type GeoLocation struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"countryCode"`
	IPCount     int     `json:"ipCount"`
	ThreatCount int     `json:"threatCount"`
	RiskScore   float64 `json:"riskScore"`
}

// ─── Reputation Trend ────────────────────────────────────────────────────────

type TrendPoint struct {
	Timestamp   time.Time `json:"timestamp"`
	Malicious   int       `json:"malicious"`
	Suspicious  int       `json:"suspicious"`
	Clean       int       `json:"clean"`
	RiskScore   float64   `json:"riskScore"`
}

// ─── Blocklist Entry ─────────────────────────────────────────────────────────

type BlocklistEntry struct {
	IPAddress    string    `json:"ipAddress"`
	BlocklistName string   `json:"blocklistName"`
	Category     string    `json:"category"`
	AddedDate    time.Time `json:"addedDate"`
	Reason       string    `json:"reason"`
	Status       string    `json:"status"` // "active", "expired"
}

// ─── Query filters ───────────────────────────────────────────────────────────

type IPReputationFilters struct {
	ReputationScore string // "all" | "clean" | "suspicious" | "malicious" | "critical"
	ThreatCategory  string // "all" | specific category
	Country         string // empty for all, or country code
	MinRiskLevel    int    // 0-100
}

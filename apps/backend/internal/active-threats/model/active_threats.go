package model

import "time"

// ─── Severity & Status enums ─────────────────────────────────────────────────

type ThreatSeverity string

const (
	ThreatSeverityCritical ThreatSeverity = "critical"
	ThreatSeverityHigh     ThreatSeverity = "high"
	ThreatSeverityMedium   ThreatSeverity = "medium"
	ThreatSeverityLow      ThreatSeverity = "low"
)

type ThreatStatus string

const (
	ThreatStatusActive       ThreatStatus = "active"
	ThreatStatusBlocked      ThreatStatus = "blocked"
	ThreatStatusInvestigating ThreatStatus = "investigating"
	ThreatStatusQuarantined  ThreatStatus = "quarantined"
	ThreatStatusMitigating   ThreatStatus = "mitigating"
	ThreatStatusMonitoring   ThreatStatus = "monitoring"
	ThreatStatusMitigated    ThreatStatus = "mitigated"
)

// ─── Top-level response ──────────────────────────────────────────────────────

type ActiveThreatsData struct {
	Stats          ThreatStats             `json:"stats"`
	ThreatFeed     []ThreatFeedEntry       `json:"threatFeed"`
	ThreatActors   []ThreatActor           `json:"threatActors"`
	AttackVectors  []AttackVector          `json:"attackVectors"`
	ThreatTypes    []ThreatTypeDistribution `json:"threatTypes"`
	SourceTimeline []SourceTimelinePoint   `json:"sourceTimeline"`
	SeverityDist   []SeverityDistribution  `json:"severityDist"`
	LastUpdate     time.Time               `json:"lastUpdate"`
}

// ─── Stats ───────────────────────────────────────────────────────────────────

type ThreatStats struct {
	ActiveThreats      int     `json:"activeThreats"`   // Rename or Add
	CriticalThreats    int     `json:"criticalThreats"` // Rename or Add
	CriticalCount      int `json:"criticalCount"`
	CriticalLastHour   int `json:"criticalLastHour"`
	HighCount          int `json:"highCount"`
	HighLastHourDelta  int `json:"highLastHourDelta"` // negative = decrease
	UnderInvestigation int `json:"underInvestigation"`
	InvestigationNew   int `json:"investigationNew"`
	MitigatedToday     int `json:"mitigatedToday"`
	MitigationRate     float64 `json:"mitigationRate"` // percentage
}

// ─── Threat Feed (real-time table rows) ──────────────────────────────────────

type ThreatFeedEntry struct {
	ID          string         `json:"id"`
	Timestamp   time.Time      `json:"timestamp"`
	ThreatType  string         `json:"threatType"`
	Description string         `json:"description"`
	Severity    ThreatSeverity `json:"severity"`
	SourceIP    string         `json:"sourceIp"`
	Target      string         `json:"target"`
	Status      ThreatStatus   `json:"status"`
}

// ─── Top Threat Actors ───────────────────────────────────────────────────────

type ThreatActor struct {
	Rank        int          `json:"rank"`
	IPAddress   string       `json:"ipAddress"`
	Country     string       `json:"country"`
	CountryCode string       `json:"countryCode"`
	Attacks     int          `json:"attacks"`
	ThreatScore int          `json:"threatScore"` // 0–100
	Status      ThreatStatus `json:"status"`
}

// ─── Attack Vectors ──────────────────────────────────────────────────────────

type AttackVector struct {
	AttackType string  `json:"attackType"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
	TrendDelta int     `json:"trendDelta"` // positive = up, negative = down (percent)
}

// ─── Charts ──────────────────────────────────────────────────────────────────

type ThreatTypeDistribution struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

type SourceTimelinePoint struct {
	Timestamp time.Time `json:"timestamp"`
	Zeek      int       `json:"zeek"`
	Suricata  int       `json:"suricata"`
}

type SeverityDistribution struct {
	Severity ThreatSeverity `json:"severity"`
	Count    int            `json:"count"`
}

// ─── Query filters passed from handler ──────────────────────────────────────

type ThreatFilters struct {
	Severity string // "all" | "critical" | "high" | "medium"
}

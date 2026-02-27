package model

import "time"

// ─── Risk Level enum ─────────────────────────────────────────────────────────

type RiskLevel string

const (
	RiskLevelLow      RiskLevel = "low"
	RiskLevelMedium   RiskLevel = "medium"
	RiskLevelHigh     RiskLevel = "high"
	RiskLevelCritical RiskLevel = "critical"
)

// ─── Top-level response ──────────────────────────────────────────────────────

type GeolocationData struct {
	Stats           GeoStats            `json:"stats"`
	CountryTraffic  []CountryTraffic    `json:"countryTraffic"`
	RegionDist      []RegionDistribution `json:"regionDist"`
	Timeline        []GeoTimelinePoint  `json:"timeline"`
	RiskCountries   []RiskCountry       `json:"riskCountries"`
	ConnectionTypes []ConnectionType    `json:"connectionTypes"`
	LastUpdate      time.Time           `json:"lastUpdate"`
}

// ─── Stats ───────────────────────────────────────────────────────────────────

type GeoStats struct {
	UniqueCountries    int     `json:"uniqueCountries"`
	TotalConnections   int64   `json:"totalConnections"`
	Connections24h     int64   `json:"connections24h"`
	HighRiskCountries  int     `json:"highRiskCountries"`
	BlockedCountries   int     `json:"blockedCountries"`
	Anomalies          int     `json:"anomalies"`
	TotalTrafficBytes  int64   `json:"totalTrafficBytes"`
	TotalTrafficGB     float64 `json:"totalTrafficGB"`
}

// ─── Country Traffic ─────────────────────────────────────────────────────────

type CountryTraffic struct {
	Rank          int       `json:"rank"`
	Country       string    `json:"country"`
	CountryCode   string    `json:"countryCode"`
	Connections   int64     `json:"connections"`
	TrafficBytes  int64     `json:"trafficBytes"`
	TrafficHuman  string    `json:"trafficHuman"`
	UniqueIPs     int       `json:"uniqueIps"`
	RiskLevel     RiskLevel `json:"riskLevel"`
	AvgBytes      int64     `json:"avgBytes"`
	Percentage    float64   `json:"percentage"`
}

// ─── Region Distribution ─────────────────────────────────────────────────────

type RegionDistribution struct {
	Region       string  `json:"region"`
	Connections  int64   `json:"connections"`
	Percentage   float64 `json:"percentage"`
	TrafficBytes int64   `json:"trafficBytes"`
}

// ─── Timeline ────────────────────────────────────────────────────────────────

type GeoTimelinePoint struct {
	Timestamp    time.Time `json:"timestamp"`
	Connections  int64     `json:"connections"`
	TrafficBytes int64     `json:"trafficBytes"`
	UniqueIPs    int       `json:"uniqueIps"`
}

// ─── Risk Countries ──────────────────────────────────────────────────────────

type RiskCountry struct {
	Country       string    `json:"country"`
	CountryCode   string    `json:"countryCode"`
	RiskLevel     RiskLevel `json:"riskLevel"`
	RiskScore     int       `json:"riskScore"`
	Connections   int64     `json:"connections"`
	ThreatEvents  int       `json:"threatEvents"`
	BlockedEvents int       `json:"blockedEvents"`
	Reason        string    `json:"reason"`
}

// ─── Connection Types ────────────────────────────────────────────────────────

type ConnectionType struct {
	Protocol    string  `json:"protocol"`
	Count       int64   `json:"count"`
	Percentage  float64 `json:"percentage"`
	TrafficBytes int64  `json:"trafficBytes"`
}

// ─── Query filters ───────────────────────────────────────────────────────────

type GeoFilters struct {
	TimeRange   string // "1h", "24h", "7d", "30d"
	RiskLevel   string // "all", "low", "medium", "high", "critical"
	Country     string // country code or "all"
	MinConnections int64
}

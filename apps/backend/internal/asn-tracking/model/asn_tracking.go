package model

import "time"

// ─── ASN Reputation & Alert Type enums ───────────────────────────────────────

type ASNReputation string

const (
	ASNReputationGood    ASNReputation = "good"
	ASNReputationNeutral ASNReputation = "neutral"
	ASNReputationBad     ASNReputation = "bad"
	ASNReputationUnknown ASNReputation = "unknown"
)

type AlertType string

const (
	AlertTypePortScan    AlertType = "port_scan"
	AlertTypeBruteForce  AlertType = "brute_force"
	AlertTypeDDoS        AlertType = "ddos"
	AlertTypeMalware     AlertType = "malware"
	AlertTypePhishing    AlertType = "phishing"
	AlertTypeC2          AlertType = "c2_communication"
	AlertTypeDataExfil   AlertType = "data_exfiltration"
)

type AlertSeverity string

const (
	AlertSeverityCritical AlertSeverity = "critical"
	AlertSeverityHigh     AlertSeverity = "high"
	AlertSeverityMedium   AlertSeverity = "medium"
	AlertSeverityLow      AlertSeverity = "low"
)

// ─── Top-level response ──────────────────────────────────────────────────────

type ASNTrackingData struct {
	Stats              ASNStats              `json:"stats"`
	TopASNs            []TopASN              `json:"topASNs"`
	TrafficByASN       []ASNTraffic          `json:"trafficByASN"`
	ASNDistribution    []ASNDistribution     `json:"asnDistribution"`
	SuspiciousActivity []SuspiciousASN       `json:"suspiciousActivity"`
	CountryDistribution []CountryDistribution `json:"countryDistribution"`
	RecentConnections  []RecentConnection    `json:"recentConnections"`
	LastUpdate         time.Time             `json:"lastUpdate"`
}

// ─── Stats ───────────────────────────────────────────────────────────────────

type ASNStats struct {
	UniqueASNs     int `json:"uniqueASNs"`
	TotalNetworks  int `json:"totalNetworks"`
	SuspiciousASNs int `json:"suspiciousASNs"`
	BlockedASNs    int `json:"blockedASNs"`
	NewASNsToday   int `json:"newASNsToday"`
	TotalTraffic   int64 `json:"totalTraffic"`
}

// ─── Top ASNs by Traffic ─────────────────────────────────────────────────────

type TopASN struct {
	Rank         int           `json:"rank"`
	ASN          string        `json:"asn"`
	ASNumber     int           `json:"asNumber"`
	Organization string        `json:"organization"`
	Country      string        `json:"country"`
	CountryCode  string        `json:"countryCode"`
	Prefixes     int           `json:"prefixes"`
	TotalTraffic int64         `json:"totalTraffic"`
	BytesSent    int64         `json:"bytesSent"`
	BytesReceived int64        `json:"bytesReceived"`
	Connections  int           `json:"connections"`
	Reputation   ASNReputation `json:"reputation"`
	ThreatScore  int           `json:"threatScore"` // 0-100
}

// ─── ASN Traffic (for charts) ────────────────────────────────────────────────

type ASNTraffic struct {
	ASN          string    `json:"asn"`
	Organization string    `json:"organization"`
	Traffic      int64     `json:"traffic"`
	Timestamp    time.Time `json:"timestamp"`
}

// ─── ASN Distribution (for pie chart) ────────────────────────────────────────

type ASNDistribution struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

// ─── Suspicious ASN Activity ─────────────────────────────────────────────────

type SuspiciousASN struct {
	ASN          string        `json:"asn"`
	ASNumber     int           `json:"asNumber"`
	Organization string        `json:"organization"`
	AlertType    AlertType     `json:"alertType"`
	Severity     AlertSeverity `json:"severity"`
	Connections  int           `json:"connections"`
	DetectedAt   time.Time     `json:"detectedAt"`
	Description  string        `json:"description"`
	SourceIPs    []string      `json:"sourceIps"`
	TargetPorts  []int         `json:"targetPorts"`
}

// ─── Country Distribution ────────────────────────────────────────────────────

type CountryDistribution struct {
	Country     string `json:"country"`
	CountryCode string `json:"countryCode"`
	ASNCount    int    `json:"asnCount"`
	Traffic     int64  `json:"traffic"`
}

// ─── Recent Connections ──────────────────────────────────────────────────────

type RecentConnection struct {
	Timestamp    time.Time `json:"timestamp"`
	SourceIP     string    `json:"sourceIp"`
	DestIP       string    `json:"destIp"`
	ASN          string    `json:"asn"`
	Organization string    `json:"organization"`
	Country      string    `json:"country"`
	Protocol     string    `json:"protocol"`
	Port         int       `json:"port"`
	Bytes        int64     `json:"bytes"`
}

// ─── Query filters ───────────────────────────────────────────────────────────

type ASNFilters struct {
	Reputation string // "all" | "good" | "neutral" | "bad"
	Country    string // country code or "all"
	MinTraffic int64  // minimum traffic in bytes
	Search     string // search ASN or organization
}

// ─── ASN Enrichment Data (from GeoIP or external sources) ───────────────────

type ASNEnrichment struct {
	ASN          string `json:"asn"`
	ASNumber     int    `json:"asNumber"`
	Organization string `json:"organization"`
	Country      string `json:"country"`
	CountryCode  string `json:"countryCode"`
	Registry     string `json:"registry"` // ARIN, RIPE, APNIC, etc.
	AllocatedDate string `json:"allocatedDate"`
}

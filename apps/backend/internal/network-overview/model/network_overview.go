package model

import "time"

// ─── Top-level response ──────────────────────────────────────────────────────

type NetworkOverviewData struct {
	Stats            NetworkStats           `json:"stats"`
	TopologyHealth   TopologyHealth         `json:"topologyHealth"`
	TrafficTimeline  []TrafficTimelinePoint `json:"trafficTimeline"`
	ProtocolDist     []ProtocolDistribution `json:"protocolDist"`
	TopTalkers       []TopTalker            `json:"topTalkers"`
	NetworkSegments  []NetworkSegment       `json:"networkSegments"`
	HealthIndicators []HealthIndicator      `json:"healthIndicators"`
	LastUpdate       time.Time              `json:"lastUpdate"`
}

// ─── Network Stats ───────────────────────────────────────────────────────────

type NetworkStats struct {
	TotalDevices      int     `json:"totalDevices"`
	DevicesDelta      int     `json:"devicesDelta"`      // new devices today
	BandwidthGbps     float64 `json:"bandwidthGbps"`
	BandwidthPercent  int     `json:"bandwidthPercent"`  // utilization percentage
	ActiveConnections int     `json:"activeConnections"`
	ConnectionsDelta  int     `json:"connectionsDelta"`  // increase/decrease
	NetworkIssues     int     `json:"networkIssues"`
	IssuesResolved    int     `json:"issuesResolved"`    // issues resolved today
	ActiveThreats     int     `json:"activeThreats"`     // for compatibility
	CriticalThreats   int     `json:"criticalThreats"`   // for compatibility
}

// ─── Network Topology Health ─────────────────────────────────────────────────

type TopologyHealth struct {
	Gateway      []TopologyNode `json:"gateway"`
	Core         []TopologyNode `json:"core"`
	Distribution []TopologyNode `json:"distribution"`
	Access       []TopologyNode `json:"access"`
}

type NodeStatus string

const (
	NodeStatusOnline   NodeStatus = "online"
	NodeStatusDegraded NodeStatus = "degraded"
	NodeStatusOffline  NodeStatus = "offline"
)

type TopologyNode struct {
	Name     string     `json:"name"`
	Status   NodeStatus `json:"status"`
	Icon     string     `json:"icon"`
	Devices  int        `json:"devices,omitempty"` // for access layer
	Ports    int        `json:"ports,omitempty"`   // for access layer
	Clients  int        `json:"clients,omitempty"` // for wireless APs
}

// ─── Traffic Timeline ────────────────────────────────────────────────────────

type TrafficTimelinePoint struct {
	Timestamp time.Time `json:"timestamp"`
	Inbound   float64   `json:"inbound"`  // Mbps
	Outbound  float64   `json:"outbound"` // Mbps
	Total     float64   `json:"total"`    // Mbps
}

// ─── Protocol Distribution ───────────────────────────────────────────────────

type ProtocolDistribution struct {
	Protocol   string  `json:"protocol"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
	Bytes      int64   `json:"bytes"`
}

// ─── Top Talkers ─────────────────────────────────────────────────────────────

type TopTalker struct {
	Rank        int     `json:"rank"`
	IPAddress   string  `json:"ipAddress"`
	Hostname    string  `json:"hostname"`
	Bandwidth   float64 `json:"bandwidth"`   // Mbps
	Connections int     `json:"connections"`
	Location    string  `json:"location"`
}

// ─── Network Segments ────────────────────────────────────────────────────────

type NetworkSegment struct {
	Name         string  `json:"name"`
	Icon         string  `json:"icon"`
	Subnet       string  `json:"subnet"`
	Devices      int     `json:"devices"`
	UsagePercent int     `json:"usagePercent"`
	Status       string  `json:"status"`
}

// ─── Health Indicators ───────────────────────────────────────────────────────

type HealthStatus string

const (
	HealthStatusExcellent HealthStatus = "excellent"
	HealthStatusGood      HealthStatus = "good"
	HealthStatusWarning   HealthStatus = "warning"
	HealthStatusCritical  HealthStatus = "critical"
)

type HealthIndicator struct {
	Metric    string       `json:"metric"`
	Current   string       `json:"current"`
	Threshold string       `json:"threshold"`
	Status    HealthStatus `json:"status"`
	Trend     string       `json:"trend"` // e.g., "+5%", "-3ms", "Stable"
}

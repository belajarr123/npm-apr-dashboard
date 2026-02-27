package model

import "time"

// ─── Device Type & Status enums ──────────────────────────────────────────────

type DeviceType string

const (
	DeviceTypeRouter     DeviceType = "router"
	DeviceTypeSwitch     DeviceType = "switch"
	DeviceTypeFirewall   DeviceType = "firewall"
	DeviceTypeServer     DeviceType = "server"
	DeviceTypeWorkstation DeviceType = "workstation"
	DeviceTypeIoT        DeviceType = "iot"
	DeviceTypeUnknown    DeviceType = "unknown"
)

type DeviceStatus string

const (
	DeviceStatusOnline  DeviceStatus = "online"
	DeviceStatusOffline DeviceStatus = "offline"
	DeviceStatusWarning DeviceStatus = "warning"
)

// ─── Top-level response ──────────────────────────────────────────────────────

type NetworkMappingData struct {
	Stats          MappingStats              `json:"stats"`
	Devices        []Device                  `json:"devices"`
	NetworkGraph   NetworkGraph              `json:"networkGraph"`
	DevicesByType  []DeviceTypeDistribution  `json:"devicesByType"`
	DevicesBySegment []DeviceSegmentDistribution `json:"devicesBySegment"`
	DiscoveryScans []DiscoveryScan           `json:"discoveryScans"`
	LastUpdate     time.Time                 `json:"lastUpdate"`
}

// ─── Stats ───────────────────────────────────────────────────────────────────

type MappingStats struct {
	DiscoveredDevices int `json:"discoveredDevices"`
	NetworkSegments   int `json:"networkSegments"`
	ActiveScans       int `json:"activeScans"`
	UnmappedDevices   int `json:"unmappedDevices"`
}

// ─── Device ──────────────────────────────────────────────────────────────────

type Device struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Type        DeviceType   `json:"type"`
	IPAddress   string       `json:"ipAddress"`
	MACAddress  string       `json:"macAddress"`
	Connections int          `json:"connections"`
	Uptime      string       `json:"uptime"`
	Status      DeviceStatus `json:"status"`
	FirstSeen   time.Time    `json:"firstSeen"`
	LastSeen    time.Time    `json:"lastSeen"`
	VLANID      int          `json:"vlanId,omitempty"`
	Subnet      string       `json:"subnet"`
}

// ─── Network Graph ───────────────────────────────────────────────────────────

type NetworkGraph struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

type GraphNode struct {
	ID       string     `json:"id"`
	Label    string     `json:"label"`
	Type     DeviceType `json:"type"`
	Status   DeviceStatus `json:"status"`
	IP       string     `json:"ip"`
	Layer    string     `json:"layer"` // "core", "distribution", "access"
}

type GraphEdge struct {
	Source    string `json:"source"`
	Target    string `json:"target"`
	Protocol  string `json:"protocol,omitempty"`
	Bandwidth int64  `json:"bandwidth,omitempty"` // bytes per second
}

// ─── Device Distribution ─────────────────────────────────────────────────────

type DeviceTypeDistribution struct {
	Type  DeviceType `json:"type"`
	Count int        `json:"count"`
}

type DeviceSegmentDistribution struct {
	Segment string `json:"segment"`
	Count   int    `json:"count"`
}

// ─── Discovery Scans ─────────────────────────────────────────────────────────

type DiscoveryScan struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	TargetRange   string    `json:"targetRange"`
	Status        string    `json:"status"` // "complete", "running", "failed"
	DiscoveredCount int     `json:"discoveredCount"`
	Duration      string    `json:"duration"`
	LastRun       time.Time `json:"lastRun"`
}

// ─── Query filters ───────────────────────────────────────────────────────────

type NetworkFilters struct {
	DeviceType string // "all" | "router" | "switch" | "firewall" | etc
	Status     string // "all" | "online" | "offline" | "warning"
	Subnet     string // empty for all, or specific subnet like "192.168.1.0/24"
}

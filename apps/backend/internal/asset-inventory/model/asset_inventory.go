package model

import "time"

// ─── Asset Type & Criticality enums ──────────────────────────────────────────

type AssetType string

const (
	AssetTypeServer      AssetType = "server"
	AssetTypeWorkstation AssetType = "workstation"
	AssetTypeRouter      AssetType = "router"
	AssetTypeSwitch      AssetType = "switch"
	AssetTypeFirewall    AssetType = "firewall"
	AssetTypeIoT         AssetType = "iot"
	AssetTypePrinter     AssetType = "printer"
	AssetTypeMobile      AssetType = "mobile"
	AssetTypeOther       AssetType = "other"
)

type AssetCriticality string

const (
	AssetCriticalityHigh   AssetCriticality = "high"
	AssetCriticalityMedium AssetCriticality = "medium"
	AssetCriticalityLow    AssetCriticality = "low"
)

type AssetStatus string

const (
	AssetStatusOnline  AssetStatus = "online"
	AssetStatusOffline AssetStatus = "offline"
	AssetStatusUnknown AssetStatus = "unknown"
)

// ─── Top-level response ──────────────────────────────────────────────────────

type AssetInventoryData struct {
	Stats              AssetStats              `json:"stats"`
	Assets             []Asset                 `json:"assets"`
	AssetsByType       []AssetTypeDistribution `json:"assetsByType"`
	AssetsByCriticality []CriticalityDistribution `json:"assetsByCriticality"`
	TopCommunicators   []TopCommunicator       `json:"topCommunicators"`
	RecentActivity     []RecentActivity        `json:"recentActivity"`
	LastUpdate         time.Time               `json:"lastUpdate"`
}

// ─── Stats ───────────────────────────────────────────────────────────────────

type AssetStats struct {
	TotalAssets       int `json:"totalAssets"`
	CriticalAssets    int `json:"criticalAssets"`
	OnlineAssets      int `json:"onlineAssets"`
	OfflineAssets     int `json:"offlineAssets"`
	UnclassifiedAssets int `json:"unclassifiedAssets"`
	NewAssetsToday    int `json:"newAssetsToday"`
}

// ─── Asset (main table) ──────────────────────────────────────────────────────

type Asset struct {
	ID              string           `json:"id"`
	IPAddress       string           `json:"ipAddress"`
	MACAddress      string           `json:"macAddress"`
	Hostname        string           `json:"hostname"`
	AssetType       AssetType        `json:"assetType"`
	Criticality     AssetCriticality `json:"criticality"`
	Status          AssetStatus      `json:"status"`
	FirstSeen       time.Time        `json:"firstSeen"`
	LastSeen        time.Time        `json:"lastSeen"`
	BytesSent       int64            `json:"bytesSent"`
	BytesReceived   int64            `json:"bytesReceived"`
	ConnectionCount int              `json:"connectionCount"`
	OpenPorts       []int            `json:"openPorts"`
	Services        []string         `json:"services"`
	GeoLocation     *GeoLocation     `json:"geoLocation,omitempty"`
}

type GeoLocation struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"countryCode"`
	City        string  `json:"city"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}

// ─── Charts ──────────────────────────────────────────────────────────────────

type AssetTypeDistribution struct {
	Type  AssetType `json:"type"`
	Count int       `json:"count"`
}

type CriticalityDistribution struct {
	Criticality AssetCriticality `json:"criticality"`
	Count       int              `json:"count"`
}

type TopCommunicator struct {
	IPAddress       string  `json:"ipAddress"`
	Hostname        string  `json:"hostname"`
	TotalBytes      int64   `json:"totalBytes"`
	ConnectionCount int     `json:"connectionCount"`
	AssetType       AssetType `json:"assetType"`
}

type RecentActivity struct {
	Timestamp       time.Time `json:"timestamp"`
	IPAddress       string    `json:"ipAddress"`
	Hostname        string    `json:"hostname"`
	ActivityType    string    `json:"activityType"`
	Description     string    `json:"description"`
}

// ─── Query filters ───────────────────────────────────────────────────────────

type AssetFilters struct {
	AssetType   string // "all" | "server" | "workstation" | etc.
	Criticality string // "all" | "high" | "medium" | "low"
	Status      string // "all" | "online" | "offline"
	Search      string // search by IP, hostname, or MAC
}

package model

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type ProtocolStats struct {
	DominantProtocol     string  `json:"dominantProtocol"`
	DominantPercent      float64 `json:"dominantPercent"`
	ActiveProtocols      int     `json:"activeProtocols"`
	ApplicationPercent   float64 `json:"applicationPercent"`
	EncryptedPercent     float64 `json:"encryptedPercent"`
	EncryptedChange      float64 `json:"encryptedChange"`
}

type ProtocolDistribution struct {
	Protocol       string  `json:"protocol"`
	Bytes          int64   `json:"bytes"`
	Packets        int64   `json:"packets"`
	TrafficPercent float64 `json:"trafficPercent"`
}

type ProtocolTrend struct {
	Timestamp string                 `json:"timestamp"`
	Protocols map[string]int64       `json:"protocols"`
}

type ProtocolDetail struct {
	Protocol       string  `json:"protocol"`
	Layer          string  `json:"layer"`
	TrafficVolume  int64   `json:"trafficVolume"`
	Packets        int64   `json:"packets"`
	Connections    int64   `json:"connections"`
	TrafficPercent float64 `json:"trafficPercent"`
	AvgPacketSize  int64   `json:"avgPacketSize"`
	Status         string  `json:"status"`
	Trend          string  `json:"trend"`
}

type LayerDistribution struct {
	Layer          string  `json:"layer"`
	LayerNumber    string  `json:"layerNumber"`
	LayerName      string  `json:"layerName"`
	Protocols      string  `json:"protocols"`
	TrafficVolume  int64   `json:"trafficVolume"`
	TrafficPercent float64 `json:"trafficPercent"`
}

type ApplicationProtocol struct {
	Name           string  `json:"name"`
	Port           string  `json:"port"`
	TrafficVolume  int64   `json:"trafficVolume"`
	TrafficPercent float64 `json:"trafficPercent"`
	Encrypted      bool    `json:"encrypted"`
	Icon           string  `json:"icon"`
}

type EncryptionStatus struct {
	Status         string  `json:"status"`
	TrafficVolume  int64   `json:"trafficVolume"`
	TrafficPercent float64 `json:"trafficPercent"`
}

type SecurityRecommendation struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
}

type ProtocolDistributionData struct {
	Stats                  ProtocolStats              `json:"stats"`
	ProtocolDistribution   []ProtocolDistribution     `json:"protocolDistribution"`
	ProtocolTrends         []ProtocolTrend            `json:"protocolTrends"`
	ProtocolDetails        []ProtocolDetail           `json:"protocolDetails"`
	LayerDistribution      []LayerDistribution        `json:"layerDistribution"`
	ApplicationProtocols   []ApplicationProtocol      `json:"applicationProtocols"`
	EncryptionStatus       []EncryptionStatus         `json:"encryptionStatus"`
	SecurityRecommendations []SecurityRecommendation  `json:"securityRecommendations"`
	LastUpdate             string                     `json:"lastUpdate"`
}

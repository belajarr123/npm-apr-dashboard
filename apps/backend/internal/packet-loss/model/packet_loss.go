package model

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type PacketLossStats struct {
	PacketLossRate       float64 `json:"packetLossRate"`
	PacketsSent          int64   `json:"packetsSent"`
	PacketsLost          int64   `json:"packetsLost"`
	NetworkReliability   float64 `json:"networkReliability"`
	LossRateChange       float64 `json:"lossRateChange"`
	PacketsSentChange    int64   `json:"packetsSentChange"`
	PacketsLostChange    int64   `json:"packetsLostChange"`
	ReliabilityChange    float64 `json:"reliabilityChange"`
	PacketsRetransmitted int64   `json:"packetsRetransmitted"`
	PacketsOutOfOrder    int64   `json:"packetsOutOfOrder"`
}

type PacketLossTimelinePoint struct {
	Timestamp   string  `json:"timestamp"`
	LossRate    float64 `json:"lossRate"`
	PacketsLost int64   `json:"packetsLost"`
	PacketsSent int64   `json:"packetsSent"`
}

type InterfacePacketLoss struct {
	Interface     string  `json:"interface"`
	Label         string  `json:"label"`
	PacketsSent   int64   `json:"packetsSent"`
	PacketsLost   int64   `json:"packetsLost"`
	LossRate      float64 `json:"lossRate"`
	Retransmits   int64   `json:"retransmits"`
	OutOfOrder    int64   `json:"outOfOrder"`
	Status        string  `json:"status"`
}

type LossEvent struct {
	Timestamp    string  `json:"timestamp"`
	Interface    string  `json:"interface"`
	Duration     int     `json:"duration"`
	PacketsLost  int64   `json:"packetsLost"`
	LossRate     float64 `json:"lossRate"`
	Impact       string  `json:"impact"`
	Status       string  `json:"status"`
}

type DestinationLoss struct {
	Destination string  `json:"destination"`
	Type        string  `json:"type"`
	PacketsSent int64   `json:"packetsSent"`
	PacketsLost int64   `json:"packetsLost"`
	LossRate    float64 `json:"lossRate"`
}

type HourlyLoss struct {
	Hour        int     `json:"hour"`
	LossRate    float64 `json:"lossRate"`
	PacketsLost int64   `json:"packetsLost"`
}

type QualityMetrics struct {
	PacketDelivery       float64 `json:"packetDelivery"`
	RetransmissionRate   float64 `json:"retransmissionRate"`
	InOrderDelivery      float64 `json:"inOrderDelivery"`
	OverallReliability   float64 `json:"overallReliability"`
}

type LossDistribution struct {
	Category string  `json:"category"`
	Count    int64   `json:"count"`
	Percent  float64 `json:"percent"`
}

type PacketLossData struct {
	Stats            PacketLossStats            `json:"stats"`
	Timeline         []PacketLossTimelinePoint  `json:"timeline"`
	Interfaces       []InterfacePacketLoss      `json:"interfaces"`
	RecentEvents     []LossEvent                `json:"recentEvents"`
	TopDestinations  []DestinationLoss          `json:"topDestinations"`
	HourlyPattern    []HourlyLoss               `json:"hourlyPattern"`
	QualityMetrics   QualityMetrics             `json:"qualityMetrics"`
	LossDistribution []LossDistribution         `json:"lossDistribution"`
	LastUpdate       string                     `json:"lastUpdate"`
}

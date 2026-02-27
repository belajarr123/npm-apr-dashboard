package model

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type TopTalkerStats struct {
	TotalHosts         int64   `json:"totalHosts"`
	TotalConversations int64   `json:"totalConversations"`
	TotalTrafficBytes  int64   `json:"totalTrafficBytes"`
	AvgBytesPerHost    int64   `json:"avgBytesPerHost"`
	TotalHostsChange   int64   `json:"totalHostsChange"`
	ConversationsChange int64  `json:"conversationsChange"`
	TrafficChange      int64   `json:"trafficChange"`
	AvgBytesChange     int64   `json:"avgBytesChange"`
}

type TopHost struct {
	Rank           int     `json:"rank"`
	IPAddress      string  `json:"ipAddress"`
	Hostname       string  `json:"hostname"`
	TotalBytes     int64   `json:"totalBytes"`
	BytesSent      int64   `json:"bytesSent"`
	BytesReceived  int64   `json:"bytesReceived"`
	Connections    int64   `json:"connections"`
	TrafficPercent float64 `json:"trafficPercent"`
	HostType       string  `json:"hostType"`
}

type Conversation struct {
	Rank           int     `json:"rank"`
	SourceIP       string  `json:"sourceIp"`
	SourceHostname string  `json:"sourceHostname"`
	DestIP         string  `json:"destIp"`
	DestHostname   string  `json:"destHostname"`
	TotalBytes     int64   `json:"totalBytes"`
	Packets        int64   `json:"packets"`
	Duration       float64 `json:"duration"`
	Protocol       string  `json:"protocol"`
	TrafficPercent float64 `json:"trafficPercent"`
}

type TopTalkerTimeline struct {
	Timestamp string `json:"timestamp"`
	TopHost   string `json:"topHost"`
	Bytes     int64  `json:"bytes"`
}

type ProtocolBreakdown struct {
	Protocol       string  `json:"protocol"`
	Bytes          int64   `json:"bytes"`
	Packets        int64   `json:"packets"`
	Connections    int64   `json:"connections"`
	TrafficPercent float64 `json:"trafficPercent"`
}

type HostCategory struct {
	Category       string  `json:"category"`
	HostCount      int64   `json:"hostCount"`
	TotalBytes     int64   `json:"totalBytes"`
	TrafficPercent float64 `json:"trafficPercent"`
}

type TrafficDirection struct {
	Host          string  `json:"host"`
	InboundBytes  int64   `json:"inboundBytes"`
	OutboundBytes int64   `json:"outboundBytes"`
	TotalBytes    int64   `json:"totalBytes"`
	InboundPercent  float64 `json:"inboundPercent"`
	OutboundPercent float64 `json:"outboundPercent"`
}

type GeographicDistribution struct {
	Country        string  `json:"country"`
	HostCount      int64   `json:"hostCount"`
	TotalBytes     int64   `json:"totalBytes"`
	TrafficPercent float64 `json:"trafficPercent"`
}

type TopTalkerData struct {
	Stats                  TopTalkerStats           `json:"stats"`
	TopTalkersByBytes      []TopHost                `json:"topTalkersByBytes"`
	TopTalkersByConnections []TopHost               `json:"topTalkersByConnections"`
	TopConversations       []Conversation           `json:"topConversations"`
	Timeline               []TopTalkerTimeline      `json:"timeline"`
	ProtocolBreakdown      []ProtocolBreakdown      `json:"protocolBreakdown"`
	HostCategories         []HostCategory           `json:"hostCategories"`
	TrafficDirection       []TrafficDirection       `json:"trafficDirection"`
	GeographicDistribution []GeographicDistribution `json:"geographicDistribution"`
	LastUpdate             string                   `json:"lastUpdate"`
}

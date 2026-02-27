package model

import "time"

// ─── Enums ────────────────────────────────────────────────────────────────────

type ProtocolStatus string

const (
	ProtocolStatusNormal     ProtocolStatus = "normal"
	ProtocolStatusSuspicious ProtocolStatus = "suspicious"
	ProtocolStatusMalicious  ProtocolStatus = "malicious"
)

// ─── Filters ─────────────────────────────────────────────────────────────────

type DPIFilters struct {
	TimeRange string // "1h", "6h", "24h"
	Protocol  string // "all", "tcp", "udp", "icmp"
	Status    string // "all", "normal", "suspicious", "malicious"
	SourceIP  string
	DestIP    string
}

// ─── Top-level response ──────────────────────────────────────────────────────

type DPIData struct {
	Stats            DPIStats              `json:"stats"`
	ProtocolAnalysis []ProtocolAnalysis    `json:"protocolAnalysis"`
	PacketCaptures   []PacketCapture       `json:"packetCaptures"`
	Timeline         []DPITimelinePoint    `json:"timeline"`
	PayloadAnalysis  []PayloadAnalysis     `json:"payloadAnalysis"`
	ApplicationProto []ApplicationProtocol `json:"applicationProto"`
	LastUpdate       time.Time             `json:"lastUpdate"`
}

// ─── Stats ────────────────────────────────────────────────────────────────────

type DPIStats struct {
	PacketsAnalyzed    int64   `json:"packetsAnalyzed"`
	PacketsLast24h     int64   `json:"packetsLast24h"`
	TotalBytes         int64   `json:"totalBytes"`
	TotalBytesGB       float64 `json:"totalBytesGB"`
	AvgPacketSize      int64   `json:"avgPacketSize"`
	ProtocolsDetected  int     `json:"protocolsDetected"`
	SuspiciousPatterns int     `json:"suspiciousPatterns"`
	MaliciousPayloads  int     `json:"maliciousPayloads"`
	BlockedPackets     int     `json:"blockedPackets"`
}

// ─── Protocol Analysis ────────────────────────────────────────────────────────

type ProtocolAnalysis struct {
	Protocol       string         `json:"protocol"`
	PacketCount    int64          `json:"packetCount"`
	TotalBytes     int64          `json:"totalBytes"`
	BytesHuman     string         `json:"bytesHuman"`
	TrafficPercent float64        `json:"trafficPercent"`
	AvgPacketSize  int64          `json:"avgPacketSize"`
	Status         ProtocolStatus `json:"status"`
	UniqueFlows    int            `json:"uniqueFlows"`
	FirstSeen      time.Time      `json:"firstSeen"`
	LastSeen       time.Time      `json:"lastSeen"`
}

// ─── Packet Capture ───────────────────────────────────────────────────────────

type PacketFlags struct {
	SYN bool `json:"syn"`
	ACK bool `json:"ack"`
	FIN bool `json:"fin"`
	RST bool `json:"rst"`
	PSH bool `json:"psh"`
	URG bool `json:"urg"`
}

type PacketCapture struct {
	ID          string         `json:"id"`
	Timestamp   time.Time      `json:"timestamp"`
	SourceIP    string         `json:"sourceIp"`
	SourcePort  int            `json:"sourcePort"`
	DestIP      string         `json:"destIp"`
	DestPort    int            `json:"destPort"`
	Protocol    string         `json:"protocol"`
	AppProtocol string         `json:"appProtocol"`
	Size        int64          `json:"size"`
	Flags       PacketFlags    `json:"flags"`
	FlagsString string         `json:"flagsString"`
	HasPayload  bool           `json:"hasPayload"`
	Status      ProtocolStatus `json:"status"`
}

// ─── Timeline ─────────────────────────────────────────────────────────────────

type DPITimelinePoint struct {
	Timestamp   time.Time `json:"timestamp"`
	PacketCount int64     `json:"packetCount"`
	BytesTotal  int64     `json:"bytesTotal"`
	Protocols   int       `json:"protocols"`
	Suspicious  int       `json:"suspicious"`
}

// ─── Payload Analysis ─────────────────────────────────────────────────────────

type PayloadAnalysis struct {
	PayloadType    string  `json:"payloadType"`
	Count          int64   `json:"count"`
	TotalSize      int64   `json:"totalSize"`
	Percentage     float64 `json:"percentage"`
	SuspiciousRate float64 `json:"suspiciousRate"`
}

// ─── Application Protocol ─────────────────────────────────────────────────────

type ApplicationProtocol struct {
	Protocol    string  `json:"protocol"`
	Count       int64   `json:"count"`
	Bytes       int64   `json:"bytes"`
	Percentage  float64 `json:"percentage"`
	Port        int     `json:"port"`
	Description string  `json:"description"`
}
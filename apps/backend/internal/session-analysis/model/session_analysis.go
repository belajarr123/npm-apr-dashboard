package model

import "time"

type SessionState string
const (
	SessionStateEstablished SessionState = "established"
	SessionStateClosed      SessionState = "closed"
	SessionStateSuspicious  SessionState = "suspicious"
	SessionStateFailed      SessionState = "failed"
)

type SessionProtocol string
const (
	ProtocolHTTP  SessionProtocol = "http"
	ProtocolHTTPS SessionProtocol = "https"
	ProtocolSSH   SessionProtocol = "ssh"
	ProtocolDNS   SessionProtocol = "dns"
	ProtocolOther SessionProtocol = "other"
)

type SessionAnalysisData struct {
	Stats              SessionStats      `json:"stats"`
	ActiveSessions     []NetworkSession  `json:"activeSessions"`
	LongSessions       []LongSession     `json:"longSessions"`
	SessionTimeline    []TimelinePoint   `json:"sessionTimeline"`
	ProtocolDist       []ProtocolDist    `json:"protocolDist"`
	LastUpdate         time.Time         `json:"lastUpdate"`
}

type SessionStats struct {
	ActiveSessions   int     `json:"activeSessions"`
	AvgDuration      float64 `json:"avgDuration"`
	LongSessions     int     `json:"longSessions"`
	FailedSessions   int     `json:"failedSessions"`
	TotalBytes       int64   `json:"totalBytes"`
}

type NetworkSession struct {
	SessionID     string          `json:"sessionId"`
	SourceIP      string          `json:"sourceIp"`
	SourcePort    int             `json:"sourcePort"`
	DestIP        string          `json:"destIp"`
	DestPort      int             `json:"destPort"`
	Protocol      SessionProtocol `json:"protocol"`
	State         SessionState    `json:"state"`
	Duration      float64         `json:"duration"`
	BytesSent     int64           `json:"bytesSent"`
	BytesReceived int64           `json:"bytesReceived"`
}

type LongSession struct {
	SessionID       string  `json:"sessionId"`
	SourceHost      string  `json:"sourceHost"`
	DestIP          string  `json:"destIp"`
	DestPort        int     `json:"destPort"`
	Duration        float64 `json:"duration"`
	DataTransferred int64   `json:"dataTransferred"`
}

type TimelinePoint struct {
	Timestamp    time.Time `json:"timestamp"`
	SessionCount int       `json:"sessionCount"`
}

type ProtocolDist struct {
	Protocol SessionProtocol `json:"protocol"`
	Count    int             `json:"count"`
}

type SessionFilters struct {
	Protocol    string
	State       string
	MinDuration float64
	Search      string
}

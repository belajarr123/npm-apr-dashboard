package model

import "time"

// RecordsRequest: parameter query dari client untuk fetch records
type RecordsRequest struct {
	// Filter berbasis field (dari UI filter builder)
	Filters []FilterCondition `json:"filters"`

	// Manual KQL/Lucene query
	ManualQuery string `json:"manual_query,omitempty"`

	// Time range
	TimeRange string `json:"time_range"` // "15m", "1h", "24h", "7d", "30d"
	TimeFrom  string `json:"time_from,omitempty"`
	TimeTo    string `json:"time_to,omitempty"`

	// Pagination
	Page     int `json:"page"`
	PageSize int `json:"page_size"`

	// Sorting
	SortField string `json:"sort_field"`
	SortOrder string `json:"sort_order"` // "asc" | "desc"
}

// FilterCondition: satu baris filter dari UI
type FilterCondition struct {
	Logic    string `json:"logic"`    // "AND" | "OR"
	Field    string `json:"field"`    // field name di OpenSearch, e.g. "alert.signature"
	Operator string `json:"operator"` // "equals", "not_equals", "contains", "starts_with", "regex", "exists", "gt", "lt"
	Value    string `json:"value"`
}

// RecordsResponse: response dari backend ke frontend
type RecordsResponse struct {
	Total    int64    `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
	Records  []Record `json:"records"`
	Took     int      `json:"took"` // waktu query OpenSearch dalam ms
}

// Record: satu baris data dari OpenSearch (Suricata + Zeek enriched)
type Record struct {
	// ── Core ──
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	LogType   string    `json:"log_type"` // "suricata" | "zeek"

	// ── Alert (Suricata) ──
	AlertSignature   string `json:"alert_signature"`
	AlertSignatureID int64  `json:"alert_signature_id"`
	AlertCategory    string `json:"alert_category"`
	AlertAction      string `json:"alert_action"` // "allowed" | "blocked" | "detected"
	AlertSeverity    int    `json:"alert_severity"` // 1=critical, 2=high, 3=medium, 4=low

	// ── Network ──
	SrcIP   string `json:"src_ip"`
	SrcPort int    `json:"src_port"`
	DestIP  string `json:"dest_ip"`
	DestPort int   `json:"dest_port"`
	Proto   string `json:"proto"` // TCP, UDP, ICMP

	// ── Enrichment Zeek ──
	CommunityID      string  `json:"community_id,omitempty"`
	ZeekUID          string  `json:"zeek_uid,omitempty"`
	ZeekLogType      string  `json:"zeek_log_type,omitempty"` // conn, dns, http, ssl
	FlowBytesSent    int64   `json:"flow_bytes_sent,omitempty"`
	FlowBytesReceived int64  `json:"flow_bytes_received,omitempty"`
	FlowPackets      int64   `json:"flow_packets,omitempty"`
	FlowDurationMs   float64 `json:"flow_duration_ms,omitempty"`

	// ── Geo / ASN ──
	SrcCountry string `json:"src_country,omitempty"`
	SrcCity    string `json:"src_city,omitempty"`
	SrcASN     string `json:"src_asn,omitempty"`

	// ── MITRE ATT&CK ──
	TacticID      string `json:"tactic_id,omitempty"`
	TacticName    string `json:"tactic_name,omitempty"`
	TechniqueID   string `json:"technique_id,omitempty"`
	TechniqueName string `json:"technique_name,omitempty"`

	// ── Observer / Sensor ──
	SensorName string `json:"sensor_name,omitempty"`
	SensorIP   string `json:"sensor_ip,omitempty"`
}

// SeverityLabel converts int severity to string label
func SeverityLabel(sev int) string {
	switch sev {
	case 1:
		return "critical"
	case 2:
		return "high"
	case 3:
		return "medium"
	default:
		return "low"
	}
}

// AvailableField: definisi field yang tersedia untuk filter/kolom
type AvailableField struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Category string `json:"category"` // "suricata" | "zeek" | "network" | "system"
	Type     string `json:"type"`     // "keyword" | "ip" | "integer" | "float" | "date"
}

// AllAvailableFields: semua field yang bisa difilter / ditampilkan
var AllAvailableFields = []AvailableField{
	// Suricata
	{Key: "alert.signature", Label: "Alert Signature", Category: "suricata", Type: "keyword"},
	{Key: "alert.signature_id", Label: "Signature ID", Category: "suricata", Type: "integer"},
	{Key: "alert.category", Label: "Alert Category", Category: "suricata", Type: "keyword"},
	{Key: "alert.action", Label: "Action", Category: "suricata", Type: "keyword"},
	{Key: "alert.severity", Label: "Severity", Category: "suricata", Type: "integer"},
	// Network
	{Key: "source.ip", Label: "Source IP", Category: "network", Type: "ip"},
	{Key: "source.port", Label: "Source Port", Category: "network", Type: "integer"},
	{Key: "destination.ip", Label: "Dest IP", Category: "network", Type: "ip"},
	{Key: "destination.port", Label: "Dest Port", Category: "network", Type: "integer"},
	{Key: "network.transport", Label: "Protocol", Category: "network", Type: "keyword"},
	// Zeek
	{Key: "network.community_id", Label: "Community ID", Category: "zeek", Type: "keyword"},
	{Key: "zeek.uid", Label: "Zeek UID", Category: "zeek", Type: "keyword"},
	{Key: "zeek.log_type", Label: "Zeek Log Type", Category: "zeek", Type: "keyword"},
	{Key: "source.bytes", Label: "Bytes Sent", Category: "zeek", Type: "integer"},
	{Key: "destination.bytes", Label: "Bytes Received", Category: "zeek", Type: "integer"},
	// System
	{Key: "observer.name", Label: "Sensor Name", Category: "system", Type: "keyword"},
	{Key: "observer.ip", Label: "Sensor IP", Category: "system", Type: "ip"},
	{Key: "observer.product", Label: "Log Type", Category: "system", Type: "keyword"},
	// Geo
	{Key: "source.geo.country_name", Label: "Src Country", Category: "network", Type: "keyword"},
	{Key: "source.as.organization.name", Label: "Src ASN", Category: "network", Type: "keyword"},
}

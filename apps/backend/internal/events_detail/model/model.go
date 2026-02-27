package model

// EventsDetailRequest — parameter query dari client
type EventsDetailRequest struct {
	TimeRange string `query:"time_range"` // "24h","7d","30d" — default "24h"
	Search    string `query:"search"`     // free-text KQL-style search
	Severity  string `query:"severity"`   // "critical","high","medium","low","" = all
	Source    string `query:"source"`     // "suricata","zeek","" = all
	Page      int    `query:"page"`
	PageSize  int    `query:"page_size"`
}

// EventsDetailResponse — respons ke client
type EventsDetailResponse struct {
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	TotalPages int             `json:"total_pages"`
	TookMs     int64           `json:"took_ms"`
	TimeRange  string          `json:"time_range"`
	Events     []EventDetail   `json:"events"`
}

// EventDetail — satu baris event gabungan Suricata + Zeek
type EventDetail struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`

	// Source engine
	Source string `json:"source"` // "Suricata" | "Zeek"

	// Event type / kategori
	EventType string `json:"event_type"` // rule.category / zeek log type label
	LogType   string `json:"log_type"`   // dns, http, ssl, conn, files, notice, alert

	// Severity: Suricata 1=critical,2=high,3=medium,4=low; Zeek = info
	Severity      int    `json:"severity"`
	SeverityLabel string `json:"severity_label"` // "critical","high","medium","low","info"

	// Network 5-tuple
	SrcIP    string `json:"src_ip"`
	SrcPort  int    `json:"src_port"`
	DestIP   string `json:"dest_ip"`
	DestPort int    `json:"dest_port"`
	Protocol string `json:"protocol"` // "TCP/443", "UDP/53", etc.

	// Alert detail (Suricata)
	AlertSignature string `json:"alert_signature,omitempty"` // rule.name
	AlertAction    string `json:"alert_action,omitempty"`    // blocked,allowed,detected

	// Zeek enrichment fields
	CommunityID string `json:"community_id,omitempty"`
	ZeekUID     string `json:"zeek_uid,omitempty"`

	// Geo
	SrcCountry    string `json:"src_country,omitempty"`
	SrcCountryISO string `json:"src_country_iso,omitempty"`

	// MITRE ATT&CK
	TacticName    string `json:"tactic_name,omitempty"`
	TechniqueName string `json:"technique_name,omitempty"`
}

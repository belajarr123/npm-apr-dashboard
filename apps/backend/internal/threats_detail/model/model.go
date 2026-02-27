package model

// ThreatDetailRequest — parameter query dari client
type ThreatDetailRequest struct {
	TimeRange string `query:"time_range"` // "24h","7d","30d"
	Search    string `query:"search"`     // free-text: signature, IP
	Severity  string `query:"severity"`   // "critical","high","medium","low","" = all
	Category  string `query:"category"`   // "malware","phishing","ransomware","apt","dos","intrusion","exfiltration","recon","" = all
	Action    string `query:"action"`     // "blocked","quarantined","monitored","allowed","" = all
	Page      int    `query:"page"`
	PageSize  int    `query:"page_size"`
}

// ThreatDetailResponse — respons ke client
type ThreatDetailResponse struct {
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
	TookMs     int64          `json:"took_ms"`
	TimeRange  string         `json:"time_range"`
	Threats    []ThreatDetail `json:"threats"`
}

// ThreatDetail — satu baris deteksi dari Suricata (event.kind = alert)
// Semua field berasal dari ndr-s1-engine2-* (Suricata)
// Enrichment tambahan: rule.category → mapped ke threat type label
type ThreatDetail struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`

	// Threat classification
	ThreatType    string `json:"threat_type"`    // "Malware","Phishing","Ransomware","APT","DoS","Intrusion","Exfiltration","Recon"
	ThreatCategory string `json:"threat_category"` // raw rule.category dari Suricata

	// Severity: 1=critical, 2=high, 3=medium, 4=low
	Severity      int    `json:"severity"`
	SeverityLabel string `json:"severity_label"` // "critical","high","medium","low"

	// Network 5-tuple
	SrcIP    string `json:"src_ip"`
	SrcPort  int    `json:"src_port"`
	DestIP   string `json:"dest_ip"`
	DestPort int    `json:"dest_port"`
	Protocol string `json:"protocol"` // "TCP/443"

	// Action yang diambil Suricata
	Action string `json:"action"` // "blocked","quarantined","monitored","allowed","detected"

	// Deskripsi threat (rule.name = alert signature)
	Description    string `json:"description"`     // rule.name — nama singkat
	AlertSignature string `json:"alert_signature"` // rule.name — full

	// Enrichment fields
	CommunityID   string `json:"community_id,omitempty"`
	SrcCountry    string `json:"src_country,omitempty"`
	SrcCountryISO string `json:"src_country_iso,omitempty"`
	SrcASN        string `json:"src_asn,omitempty"`

	// MITRE ATT&CK
	TacticID      string `json:"tactic_id,omitempty"`
	TacticName    string `json:"tactic_name,omitempty"`
	TechniqueID   string `json:"technique_id,omitempty"`
	TechniqueName string `json:"technique_name,omitempty"`

	// Flow enrichment (dari Zeek via community_id, opsional)
	FlowBytesSent     int64 `json:"flow_bytes_sent,omitempty"`
	FlowBytesReceived int64 `json:"flow_bytes_received,omitempty"`
	FlowPackets       int64 `json:"flow_packets,omitempty"`
}

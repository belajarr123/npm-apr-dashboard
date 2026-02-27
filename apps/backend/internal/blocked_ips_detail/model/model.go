package model

// BlockedIPRequest — parameter query dari client
type BlockedIPRequest struct {
	TimeRange   string `query:"time_range"`  // "24h","7d","30d"
	Search      string `query:"search"`      // free-text: IP, reason, country, ASN
	Source      string `query:"source"`      // "suricata","analyst","feed","" = all
	Expires     string `query:"expires"`     // "permanent","active","expired","" = all
	ScoreMin    int    `query:"score_min"`   // minimum threat score 0–100
	Country     string `query:"country"`     // ISO-2 code, "" = all
	Page        int    `query:"page"`
	PageSize    int    `query:"page_size"`
}

// BlockedIPResponse — respons ke client
type BlockedIPResponse struct {
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
	TookMs     int64       `json:"took_ms"`
	TimeRange  string      `json:"time_range"`
	// Summary breakdown
	TotalPermanent int64 `json:"total_permanent"`
	TotalTemporary int64 `json:"total_temporary"`
	TotalExpired   int64 `json:"total_expired"`
	AddedToday     int64 `json:"added_today"`
	BlockedIPs     []BlockedIP `json:"blocked_ips"`
}

// BlockedIP — satu baris IP yang diblokir
// Berasal dari ndr-s1-engine2-* (Suricata block events: event.action = blocked/drop)
// dan ndr-blocklist-* (manual analyst entries + threat feed entries)
type BlockedIP struct {
	ID string `json:"id"` // doc _id OpenSearch

	// IP address
	IPAddress string `json:"ip_address"`

	// Geo & ASN enrichment
	Country     string `json:"country"`      // "Russia"
	CountryISO  string `json:"country_iso"`  // "RU"
	CountryFlag string `json:"country_flag"` // "🇷🇺"
	ASN         string `json:"asn"`          // "AS57043"
	OrgName     string `json:"org_name"`     // "HOSTKEY"
	ASNOrg      string `json:"asn_org"`      // "AS57043 HOSTKEY"

	// Block reason & source
	Reason      string `json:"reason"`       // "SSH Brute Force", "Trojan C2 Beacon"
	Source      string `json:"source"`       // "Suricata IPS", "Analyst", "Threat Feed"
	SourceLabel string `json:"source_label"` // label display

	// Timestamps
	BlockedAt  string `json:"blocked_at"`  // waktu diblok — HH:MM:SS display
	BlockedAtFull string `json:"blocked_at_full"` // ISO8601 full timestamp
	ExpiresAt  string `json:"expires_at,omitempty"` // ISO8601, kosong = permanent
	ExpiresLabel string `json:"expires_label"` // "Permanent", "72h", "24h", "Expired"
	IsExpired  bool   `json:"is_expired"`
	IsPermanent bool  `json:"is_permanent"`

	// Threat score
	ThreatScore      int    `json:"threat_score"`       // 0–100
	ThreatScoreLabel string `json:"threat_score_label"` // "98/100"
	ThreatScoreLevel string `json:"threat_score_level"` // "critical","high","medium","low"

	// Detail tambahan
	RuleID         string `json:"rule_id,omitempty"`          // Suricata rule ID
	RuleName       string `json:"rule_name,omitempty"`        // full Suricata rule name
	ThreatCategory string `json:"threat_category,omitempty"`  // "botnet","scanner","exploit"
	MitreTechnique string `json:"mitre_technique,omitempty"`  // "T1190"
	TotalAttempts  int64  `json:"total_attempts,omitempty"`   // jumlah hit sebelum diblok
	LastAttempt    string `json:"last_attempt,omitempty"`     // timestamp attempt terakhir
	BlockedPort    int    `json:"blocked_port,omitempty"`
	Protocol       string `json:"protocol,omitempty"`
	AnalystNote    string `json:"analyst_note,omitempty"` // manual note dari analyst
}

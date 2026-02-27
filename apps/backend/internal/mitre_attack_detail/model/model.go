package model

// ─────────────────────────────────────────────────────────────
// Request / Response types
// ─────────────────────────────────────────────────────────────

// MitreAttackRequest — filter untuk summary matrix + list alerts
type MitreAttackRequest struct {
	TimeRange string `query:"time_range"` // "24h","7d","30d"
	TacticID  string `query:"tactic_id"`  // filter per tactic, "" = all
	Search    string `query:"search"`     // filter tactic/technique name
	Source    string `query:"source"`     // "suricata","zeek","" = all
}

// MitreAlertsRequest — request untuk tabel alerts per technique
type MitreAlertsRequest struct {
	TimeRange   string `query:"time_range"`
	TechniqueID string `query:"technique_id"` // wajib
	Page        int    `query:"page"`
	PageSize    int    `query:"page_size"`
}

// ─────────────────────────────────────────────────────────────
// MITRE Matrix response — agregasi, bukan per-row
// ─────────────────────────────────────────────────────────────

// MitreAttackResponse — respons matrix view
type MitreAttackResponse struct {
	TimeRange  string        `json:"time_range"`
	TookMs     int64         `json:"took_ms"`
	TotalHits  int64         `json:"total_hits"`   // total event yang punya tactic
	Tactics    []TacticNode  `json:"tactics"`      // kolom-kolom di matrix
	TopSrcIPs  []SrcIPBucket `json:"top_src_ips"`  // top attacker IPs lintas tactic
	Timeline   []MitrePoint  `json:"timeline"`     // event count per jam/hari
}

// TacticNode — satu kolom di matrix (Tactic)
type TacticNode struct {
	TacticID   string          `json:"tactic_id"`
	TacticName string          `json:"tactic_name"`
	TotalCount int64           `json:"total_count"` // total hits tactic ini
	Techniques []TechniqueNode `json:"techniques"`  // baris-baris di kolom
}

// TechniqueNode — satu sel di matrix (Technique dalam Tactic)
type TechniqueNode struct {
	TechniqueID   string       `json:"technique_id"`
	TechniqueName string       `json:"technique_name"`
	Count         int64        `json:"count"`
	SeverityBreak SeverityBreakdown `json:"severity_breakdown"`
	Sources       []string     `json:"sources"`        // ["Suricata","Zeek"]
	TopSrcIPs     []SrcIPBucket `json:"top_src_ips"`   // top 3 src IP per technique
}

// SeverityBreakdown — distribusi severity dalam satu technique
type SeverityBreakdown struct {
	Critical int64 `json:"critical"`
	High     int64 `json:"high"`
	Medium   int64 `json:"medium"`
	Low      int64 `json:"low"`
}

// SrcIPBucket — IP address dengan jumlah hit
type SrcIPBucket struct {
	IP    string `json:"ip"`
	Count int64  `json:"count"`
}

// MitrePoint — satu titik di timeline
type MitrePoint struct {
	Timestamp  string `json:"timestamp"`
	Count      int64  `json:"count"`
	TacticName string `json:"tactic_name,omitempty"` // kosong = all tactics
}

// ─────────────────────────────────────────────────────────────
// Alert detail response — per-technique drill-down
// ─────────────────────────────────────────────────────────────

// MitreAlertsResponse — daftar alert untuk satu technique
type MitreAlertsResponse struct {
	TechniqueID   string        `json:"technique_id"`
	TechniqueName string        `json:"technique_name"`
	TacticID      string        `json:"tactic_id"`
	TacticName    string        `json:"tactic_name"`
	Total         int64         `json:"total"`
	Page          int           `json:"page"`
	PageSize      int           `json:"page_size"`
	TotalPages    int           `json:"total_pages"`
	TookMs        int64         `json:"took_ms"`
	Alerts        []MitreAlert  `json:"alerts"`
}

// MitreAlert — satu baris di drill-down table
type MitreAlert struct {
	ID            string `json:"id"`
	Timestamp     string `json:"timestamp"`
	Source        string `json:"source"`         // "Suricata" | "Zeek"
	SeverityLabel string `json:"severity_label"` // critical,high,medium,low,info
	Severity      int    `json:"severity"`
	SrcIP         string `json:"src_ip"`
	DestIP        string `json:"dest_ip"`
	Protocol      string `json:"protocol"`
	AlertName     string `json:"alert_name"`     // rule.name / threat.technique.name
	RuleCategory  string `json:"rule_category"`
	TacticID      string `json:"tactic_id"`
	TacticName    string `json:"tactic_name"`
	TechniqueID   string `json:"technique_id"`
	TechniqueName string `json:"technique_name"`
	Action        string `json:"action,omitempty"`
	CommunityID   string `json:"community_id,omitempty"`
	SrcCountry    string `json:"src_country,omitempty"`
}

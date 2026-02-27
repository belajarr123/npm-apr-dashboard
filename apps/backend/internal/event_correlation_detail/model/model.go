package model

// ─────────────────────────────────────────────────────────────
// Request / Response wrappers
// ─────────────────────────────────────────────────────────────

// GetCorrelationRequest — ambil satu correlation by ID
type GetCorrelationRequest struct {
	CorrelationID string `param:"id"`
}

// ListCorrelationsRequest — listing / search (untuk navigasi ke detail)
type ListCorrelationsRequest struct {
	TimeRange      string `query:"time_range"`
	Search         string `query:"search"`
	Severity       string `query:"severity"`     // "critical","high","medium","low"
	Status         string `query:"status"`       // "active","investigating","mitigated","resolved"
	ConfidenceMin  int    `query:"confidence_min"` // 0–100
	Page           int    `query:"page"`
	PageSize       int    `query:"page_size"`
}

// CorrelationDetailResponse — respons lengkap satu correlation
type CorrelationDetailResponse struct {
	Correlation CorrelationEvent   `json:"correlation"`
	TookMs      int64              `json:"took_ms"`
}

// ─────────────────────────────────────────────────────────────
// Core models
// ─────────────────────────────────────────────────────────────

// CorrelationEvent — dokumen utama dari index ndr-correlations-*
type CorrelationEvent struct {
	ID            string `json:"id"`
	CorrelationID string `json:"correlation_id"` // "CORR-2026-0042"

	// Identity
	Title       string `json:"title"`
	Description string `json:"description"`
	Severity    string `json:"severity"`      // "critical","high","medium","low"
	Status      string `json:"status"`        // "active","investigating","mitigated","resolved"
	StatusLabel string `json:"status_label"`

	// Confidence
	ConfidenceScore int    `json:"confidence_score"` // 0–100
	ConfidenceLabel string `json:"confidence_label"` // "High","Medium","Low"

	// Timestamps
	FirstSeen   string `json:"first_seen"`    // ISO8601
	LastSeen    string `json:"last_seen"`
	Duration    string `json:"duration"`      // "2h 14m"
	CreatedAt   string `json:"created_at"`

	// Assignment
	AssignedTo   string `json:"assigned_to,omitempty"`
	AssignedTeam string `json:"assigned_team,omitempty"`

	// Summary stats
	TotalEvents     int64 `json:"total_events"`
	AffectedHosts   int   `json:"affected_hosts_count"`
	UniqueIPs       int   `json:"unique_ips_count"`
	BlockedCount    int   `json:"blocked_count"`

	// Attack chain — urutan tahap serangan yang dideteksi
	AttackChain []AttackStep `json:"attack_chain"`

	// Timeline — event penting berurutan waktu
	Timeline []TimelineEvent `json:"timeline"`

	// Affected hosts
	Hosts []AffectedHost `json:"hosts"`

	// Correlated events — sample Suricata/Zeek events yang tergabung
	Events []CorrelatedEvent `json:"events"`

	// MITRE ATT&CK
	MitreTechniques []MitreTechnique `json:"mitre_techniques"`

	// Confidence score breakdown
	ScoreBreakdown []ScoreComponent `json:"score_breakdown"`

	// Network context
	NetworkContext NetworkContext `json:"network_context"`

	// Recommended response actions
	RecommendedActions []RecommendedAction `json:"recommended_actions"`
}

// AttackStep — satu tahap dalam attack chain
type AttackStep struct {
	Step        int    `json:"step"`         // 1, 2, 3, ...
	Tactic      string `json:"tactic"`       // "Reconnaissance", "Initial Access"
	Name        string `json:"name"`         // "Port Scan"
	Description string `json:"description"`  // singkat
	Timestamp   string `json:"timestamp"`    // HH:MM:SS
	ColorClass  string `json:"color_class"`  // "s1","s2","s3" (CSS class)
}

// TimelineEvent — satu event di timeline
type TimelineEvent struct {
	Timestamp string `json:"timestamp"`
	Text      string `json:"text"`
	DotColor  string `json:"dot_color"` // "red","orange","yellow","purple","green"
	Severity  string `json:"severity"`
}

// AffectedHost — host yang terdampak
type AffectedHost struct {
	Host       string `json:"host"`        // hostname atau IP
	IP         string `json:"ip"`
	Role       string `json:"role"`        // "Attacker","Target","Lateral","C2"
	EventCount int64  `json:"event_count"`
	Status     string `json:"status"`      // "blocked","investigating","monitoring"
	StatusLabel string `json:"status_label"`
	Country    string `json:"country,omitempty"`
	CountryFlag string `json:"country_flag,omitempty"`
}

// CorrelatedEvent — satu event spesifik dalam korelasi
type CorrelatedEvent struct {
	Timestamp   string `json:"timestamp"`
	SrcIP       string `json:"src_ip"`
	DestIP      string `json:"dest_ip"`
	Signature   string `json:"signature"`   // rule name / event type
	Source      string `json:"source"`      // "Suricata","Zeek"
	Severity    string `json:"severity"`
	Action      string `json:"action"`      // "blocked","investigating","monitoring"
	ActionLabel string `json:"action_label"`
}

// MitreTechnique — satu teknik MITRE ATT&CK
type MitreTechnique struct {
	TechniqueID   string `json:"technique_id"`   // "T1190"
	TechniqueName string `json:"technique_name"`  // "Exploit Public-Facing Application"
	TacticID      string `json:"tactic_id"`       // "TA0001"
	TacticName    string `json:"tactic_name"`     // "Initial Access"
	URL           string `json:"url"`             // https://attack.mitre.org/techniques/T1190
}

// ScoreComponent — satu komponen dalam confidence score
type ScoreComponent struct {
	Label       string  `json:"label"`        // "Event Frequency"
	Score       int     `json:"score"`        // 0–100
	MaxScore    int     `json:"max_score"`    // biasanya 100
	Percentage  float64 `json:"percentage"`   // score/max*100
	Color       string  `json:"color"`        // hex color
}

// NetworkContext — konteks jaringan dari correlation
type NetworkContext struct {
	SrcCountry      string   `json:"src_country"`
	SrcCountryFlag  string   `json:"src_country_flag"`
	SrcASN          string   `json:"src_asn"`
	SrcOrg          string   `json:"src_org"`
	DestSegment     string   `json:"dest_segment"`
	Protocol        string   `json:"protocol"`
	PortsInvolved   []string `json:"ports_involved"`
	TotalBytesIn    int64    `json:"total_bytes_in"`
	TotalBytesOut   int64    `json:"total_bytes_out"`
	BytesInLabel    string   `json:"bytes_in_label"`
	BytesOutLabel   string   `json:"bytes_out_label"`
	FlowCount       int64    `json:"flow_count"`
	IsTorExit       bool     `json:"is_tor_exit"`
	IsKnownMalicious bool    `json:"is_known_malicious"`
}

// RecommendedAction — satu langkah response yang direkomendasikan
type RecommendedAction struct {
	Priority    int    `json:"priority"`     // 1 = paling tinggi
	Action      string `json:"action"`       // "Block IP 103.142.8.21 at firewall"
	Category    string `json:"category"`     // "block","isolate","investigate","monitor","patch"
	Description string `json:"description"`  // penjelasan lebih panjang
	Automated   bool   `json:"automated"`    // bisa otomatis dieksekusi
}

package model

// CriticalIncidentRequest — parameter query dari client
type CriticalIncidentRequest struct {
	TimeRange string `query:"time_range"` // "24h","7d","30d"
	Search    string `query:"search"`     // free-text: id, title, assignee
	Severity  string `query:"severity"`   // "p1","p2","p3","p4","" = all
	Status    string `query:"status"`     // "new","investigating","contained","mitigated","resolved","" = all
	Assigned  string `query:"assigned"`   // "assigned","unassigned","" = all
	Page      int    `query:"page"`
	PageSize  int    `query:"page_size"`
}

// CriticalIncidentResponse — respons ke client
type CriticalIncidentResponse struct {
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
	TookMs     int64              `json:"took_ms"`
	TimeRange  string             `json:"time_range"`
	Incidents  []CriticalIncident `json:"incidents"`
}

// CriticalIncident — satu baris incident dari SOC incident management
// Semua field berasal dari soc-incidents-* index
type CriticalIncident struct {
	ID string `json:"id"` // doc _id OpenSearch

	// Incident identifier & metadata
	IncidentID string `json:"incident_id"` // INC-2026-XXXX
	Title      string `json:"title"`       // judul singkat incident
	CreatedAt  string `json:"created_at"`  // @timestamp / event.created
	UpdatedAt  string `json:"updated_at,omitempty"`

	// Severity: 1=P1 Critical, 2=P2 High, 3=P3 Medium, 4=P4 Low
	Severity      int    `json:"severity"`
	SeverityLabel string `json:"severity_label"` // "p1","p2","p3","p4"
	SeverityTitle string `json:"severity_title"` // "P1 Critical","P2 High","P3 Medium","P4 Low"

	// Assignment
	AssigneeName string `json:"assignee_name"` // "— Unassigned —" jika kosong
	AssigneeID   string `json:"assignee_id,omitempty"`

	// Duration open (dihitung dari created_at)
	OpenSince string `json:"open_since"` // "2h 14m"

	// MITRE ATT&CK
	MitreTechniqueID   string `json:"mitre_technique_id,omitempty"`   // "T1021.002"
	MitreTechniqueName string `json:"mitre_technique_name,omitempty"` // "SMB/Windows Admin Shares"
	MitreTacticID      string `json:"mitre_tactic_id,omitempty"`
	MitreTacticName    string `json:"mitre_tactic_name,omitempty"`

	// Status incident
	Status      string `json:"status"`       // "new","investigating","contained","mitigated","resolved","closed"
	StatusLabel string `json:"status_label"` // "New","Investigating","Contained","Mitigated","Resolved"

	// Detail tambahan
	Description string `json:"description,omitempty"`
	Source      string `json:"source,omitempty"`      // "SIEM","EDR","IDS","Manual"
	AffectedIPs string `json:"affected_ips,omitempty"` // CSV list affected hosts/IPs
	Tags        string `json:"tags,omitempty"`
	Priority    string `json:"priority,omitempty"` // alias severity untuk UI
}

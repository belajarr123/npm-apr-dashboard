package model

type IncidentStats struct {
	CriticalIncidents   int64   `json:"criticalIncidents"`
	UnderInvestigation  int64   `json:"underInvestigation"`
	AvgResponseTime     float64 `json:"avgResponseTime"`
	ResolvedToday       int64   `json:"resolvedToday"`
	CriticalChange      int64   `json:"criticalChange"`
	InvestigationChange int64   `json:"investigationChange"`
	ResponseTimeChange  float64 `json:"responseTimeChange"`
	SuccessRate         float64 `json:"successRate"`
}

type IncidentTimeline struct {
	Timestamp     string `json:"timestamp"`
	CriticalCount int64  `json:"criticalCount"`
	HighCount     int64  `json:"highCount"`
	MediumCount   int64  `json:"mediumCount"`
	TotalCount    int64  `json:"totalCount"`
}

type ActiveIncident struct {
	IncidentID  string `json:"incidentId"`
	Title       string `json:"title"`
	Severity    string `json:"severity"`
	Category    string `json:"category"`
	AssignedTo  string `json:"assignedTo"`
	Status      string `json:"status"`
	TimeOpen    string `json:"timeOpen"`
	OpenedAt    string `json:"openedAt"`
	Description string `json:"description"`
	EventCount  int64  `json:"eventCount"`
}

type IncidentCategory struct {
	Category   string  `json:"category"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

type TeamMember struct {
	Name            string `json:"name"`
	ActiveCases     int64  `json:"activeCases"`
	Resolved24h     int64  `json:"resolved24h"`
	AvgResponseTime string `json:"avgResponseTime"`
}

type SLAMetric struct {
	Target      string  `json:"target"`
	Compliance  float64 `json:"compliance"`
	AvgResponse string  `json:"avgResponse"`
	WithinSLA   int64   `json:"withinSla"`
	Total       int64   `json:"total"`
}

type SLAComplianceData struct {
	Critical SLAMetric `json:"critical"`
	High     SLAMetric `json:"high"`
	Medium   SLAMetric `json:"medium"`
	Overall  SLAMetric `json:"overall"`
}

type SLACompliance struct {
	SeverityLevel  string  `json:"severityLevel"`
	Target         string  `json:"target"`
	Compliance     float64 `json:"compliance"`
	AvgResponse    string  `json:"avgResponse"`
	WithinSla      int64   `json:"withinSla"`
	TotalIncidents int64   `json:"totalIncidents"`
}

type ActiveIncidentData struct {
	Stats              IncidentStats      `json:"stats"`
	Timeline           []IncidentTimeline `json:"timeline"`
	ActiveIncidents    []ActiveIncident   `json:"activeIncidents"`
	IncidentCategories []IncidentCategory `json:"incidentCategories"`
	TeamPerformance    []TeamMember       `json:"teamPerformance"`
	SLACompliance      []SLACompliance    `json:"slaCompliance"`
	LastUpdate         string             `json:"lastUpdate"`
}

package model

import "time"

// RiskStats represents overall risk statistics
type RiskStats struct {
	CriticalRisks      int64   `json:"criticalRisks"`
	OverallRiskScore   float64 `json:"overallRiskScore"`
	RiskTreatments     int64   `json:"riskTreatments"`
	ComplianceRate     float64 `json:"complianceRate"`
	CriticalChange     int64   `json:"criticalChange"`
	RiskScoreChange    float64 `json:"riskScoreChange"`
	ActiveMitigations  int64   `json:"activeMitigations"`
	ComplianceChange   float64 `json:"complianceChange"`
}

// Risk represents a security risk
type Risk struct {
	RiskID          string    `json:"riskId"`
	Description     string    `json:"description"`
	Category        string    `json:"category"`
	Likelihood      string    `json:"likelihood"`
	Impact          string    `json:"impact"`
	RiskScore       float64   `json:"riskScore"`
	Treatment       string    `json:"treatment"`
	Status          string    `json:"status"`
	Owner           string    `json:"owner"`
	IdentifiedDate  time.Time `json:"identifiedDate"`
	LastReviewed    time.Time `json:"lastReviewed"`
	MitigationPlan  string    `json:"mitigationPlan"`
	ResidualRisk    float64   `json:"residualRisk"`
}

// RiskHeatmapCell represents a cell in the risk heatmap matrix
type RiskHeatmapCell struct {
	Likelihood  string `json:"likelihood"`
	Impact      string `json:"impact"`
	Count       int64  `json:"count"`
	RiskLevel   string `json:"riskLevel"`
	RiskScore   float64 `json:"riskScore"`
}

// RiskCategory represents risk distribution by category
type RiskCategory struct {
	Category       string  `json:"category"`
	Count          int64   `json:"count"`
	CriticalCount  int64   `json:"criticalCount"`
	HighCount      int64   `json:"highCount"`
	MediumCount    int64   `json:"mediumCount"`
	LowCount       int64   `json:"lowCount"`
	AverageScore   float64 `json:"averageScore"`
	Percentage     float64 `json:"percentage"`
}

// RiskTrend represents risk trends over time
type RiskTrend struct {
	Date          string  `json:"date"`
	CriticalCount int64   `json:"criticalCount"`
	HighCount     int64   `json:"highCount"`
	MediumCount   int64   `json:"mediumCount"`
	LowCount      int64   `json:"lowCount"`
	TotalCount    int64   `json:"totalCount"`
	AverageScore  float64 `json:"averageScore"`
}

// RiskTreatmentPlan represents a risk treatment plan
type RiskTreatmentPlan struct {
	Treatment       string  `json:"treatment"`
	RiskCount       int64   `json:"riskCount"`
	CompletedCount  int64   `json:"completedCount"`
	InProgressCount int64   `json:"inProgressCount"`
	PendingCount    int64   `json:"pendingCount"`
	CompletionRate  float64 `json:"completionRate"`
}

// ComplianceMetric represents compliance metrics
type ComplianceMetric struct {
	Framework      string  `json:"framework"`
	TotalControls  int64   `json:"totalControls"`
	ImplementedControls int64 `json:"implementedControls"`
	ComplianceRate float64 `json:"complianceRate"`
	GapCount       int64   `json:"gapCount"`
}

// RiskAssessmentData is the main data structure containing all risk assessment information
type RiskAssessmentData struct {
	Stats              RiskStats             `json:"stats"`
	TopRisks           []Risk                `json:"topRisks"`
	RiskHeatmap        []RiskHeatmapCell     `json:"riskHeatmap"`
	RiskCategories     []RiskCategory        `json:"riskCategories"`
	RiskTrends         []RiskTrend           `json:"riskTrends"`
	TreatmentPlans     []RiskTreatmentPlan   `json:"treatmentPlans"`
	ComplianceMetrics  []ComplianceMetric    `json:"complianceMetrics"`
	LastUpdate         time.Time             `json:"lastUpdate"`
}

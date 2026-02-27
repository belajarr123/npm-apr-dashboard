package model

import "time"

// ─── Anomaly Type enum ───────────────────────────────────────────────────────

type AnomalyType string

const (
	AnomalyTypeTraffic  AnomalyType = "traffic"
	AnomalyTypeBehavior AnomalyType = "behavior"
	AnomalyTypeProtocol AnomalyType = "protocol"
	AnomalyTypeTemporal AnomalyType = "temporal"
	AnomalyTypeVolume   AnomalyType = "volume"
)

// ─── Severity Level enum ─────────────────────────────────────────────────────

type SeverityLevel string

const (
	SeverityCritical SeverityLevel = "critical"
	SeverityHigh     SeverityLevel = "high"
	SeverityMedium   SeverityLevel = "medium"
	SeverityLow      SeverityLevel = "low"
)

// ─── Anomaly Status enum ─────────────────────────────────────────────────────

type AnomalyStatus string

const (
	AnomalyStatusActive        AnomalyStatus = "active"
	AnomalyStatusInvestigating AnomalyStatus = "investigating"
	AnomalyStatusResolved      AnomalyStatus = "resolved"
	AnomalyStatusFalsePositive AnomalyStatus = "false_positive"
)

// ─── Top-level response ──────────────────────────────────────────────────────

type AnomalyData struct {
	Stats           AnomalyStats         `json:"stats"`
	Anomalies       []DetectedAnomaly    `json:"anomalies"`
	Timeline        []AnomalyTimeline    `json:"timeline"`
	TypeDistribution []AnomalyTypeCount  `json:"typeDistribution"`
	MLMetrics       MLModelMetrics       `json:"mlMetrics"`
	HostAnalysis    []HostAnomalyCount   `json:"hostAnalysis"`
	LastUpdate      time.Time            `json:"lastUpdate"`
}

// ─── Stats ───────────────────────────────────────────────────────────────────

type AnomalyStats struct {
	ActiveAnomalies    int     `json:"activeAnomalies"`
	NewAnomalies       int     `json:"newAnomalies"`
	UnderInvestigation int     `json:"underInvestigation"`
	Resolved24h        int     `json:"resolved24h"`
	FalsePositives24h  int     `json:"falsePositives24h"`
	DetectionRate      float64 `json:"detectionRate"`
	TotalDetected      int64   `json:"totalDetected"`
	CriticalCount      int     `json:"criticalCount"`
	HighCount          int     `json:"highCount"`
}

// ─── Detected Anomaly ────────────────────────────────────────────────────────

type DetectedAnomaly struct {
	ID              string        `json:"id"`
	Timestamp       time.Time     `json:"timestamp"`
	Type            AnomalyType   `json:"type"`
	Severity        SeverityLevel `json:"severity"`
	Description     string        `json:"description"`
	AffectedHost    string        `json:"affectedHost"`
	AffectedPort    int           `json:"affectedPort,omitempty"`
	Confidence      float64       `json:"confidence"`
	Status          AnomalyStatus `json:"status"`
	Score           float64       `json:"score"`
	Baseline        float64       `json:"baseline,omitempty"`
	Observed        float64       `json:"observed,omitempty"`
	DeviationFactor float64       `json:"deviationFactor,omitempty"`
	SourceIP        string        `json:"sourceIp,omitempty"`
	DestIP          string        `json:"destIp,omitempty"`
	Protocol        string        `json:"protocol,omitempty"`
	EventCount      int           `json:"eventCount"`
}

// ─── Timeline ────────────────────────────────────────────────────────────────

type AnomalyTimeline struct {
	Timestamp time.Time `json:"timestamp"`
	Critical  int       `json:"critical"`
	High      int       `json:"high"`
	Medium    int       `json:"medium"`
	Low       int       `json:"low"`
	Total     int       `json:"total"`
}

// ─── Type Distribution ───────────────────────────────────────────────────────

type AnomalyTypeCount struct {
	Type       AnomalyType `json:"type"`
	Count      int         `json:"count"`
	Percentage float64     `json:"percentage"`
	Critical   int         `json:"critical"`
	High       int         `json:"high"`
}

// ─── ML Model Metrics ────────────────────────────────────────────────────────

type MLModelMetrics struct {
	DetectionAccuracy  float64 `json:"detectionAccuracy"`
	TruePositiveRate   float64 `json:"truePositiveRate"`
	FalsePositiveRate  float64 `json:"falsePositiveRate"`
	Precision          float64 `json:"precision"`
	Recall             float64 `json:"recall"`
	F1Score            float64 `json:"f1Score"`
	TotalPredictions   int     `json:"totalPredictions"`
	TruePositives      int     `json:"truePositives"`
	FalsePositives     int     `json:"falsePositives"`
	TrueNegatives      int     `json:"trueNegatives"`
	FalseNegatives     int     `json:"falseNegatives"`
	LastModelUpdate    time.Time `json:"lastModelUpdate"`
}

// ─── Host Anomaly Analysis ───────────────────────────────────────────────────

type HostAnomalyCount struct {
	Host            string  `json:"host"`
	AnomalyCount    int     `json:"anomalyCount"`
	CriticalCount   int     `json:"criticalCount"`
	LastAnomaly     time.Time `json:"lastAnomaly"`
	AnomalyTypes    []string  `json:"anomalyTypes"`
	RiskScore       float64   `json:"riskScore"`
}

// ─── Query filters ───────────────────────────────────────────────────────────

type AnomalyFilters struct {
	TimeRange    string // "1h", "24h", "7d"
	Type         string // "all", "traffic", "behavior", "protocol"
	Severity     string // "all", "critical", "high", "medium", "low"
	Status       string // "all", "active", "investigating", "resolved"
	Host         string
	MinConfidence float64
}

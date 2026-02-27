package model

import "time"

type CorrelationSeverity string

const (
	CorrelationSeverityCritical CorrelationSeverity = "critical"
	CorrelationSeverityHigh     CorrelationSeverity = "high"
	CorrelationSeverityMedium   CorrelationSeverity = "medium"
	CorrelationSeverityLow      CorrelationSeverity = "low"
)

type CorrelationStatus string

const (
	CorrelationStatusActive        CorrelationStatus = "active"
	CorrelationStatusInvestigating CorrelationStatus = "investigating"
	CorrelationStatusResolved      CorrelationStatus = "resolved"
	CorrelationStatusFalsePositive CorrelationStatus = "false_positive"
)

type ConfidenceLevel string

const (
	ConfidenceLevelHigh   ConfidenceLevel = "high"
	ConfidenceLevelMedium ConfidenceLevel = "medium"
	ConfidenceLevelLow    ConfidenceLevel = "low"
)

type RuleStatus string

const (
	RuleStatusActive   RuleStatus = "active"
	RuleStatusDisabled RuleStatus = "disabled"
	RuleStatusTesting  RuleStatus = "testing"
)

type CorrelationStats struct {
	CorrelatedIncidents       int       `json:"correlatedIncidents"`
	CorrelatedIncidentsChange int       `json:"correlatedIncidentsChange"`
	ActiveRules               int       `json:"activeRules"`
	RulesTriggered            int       `json:"rulesTriggered"`
	EventsCorrelated          int       `json:"eventsCorrelated"`
	CorrelationPercentage     float64   `json:"correlationPercentage"`
	AccuracyRate              float64   `json:"accuracyRate"`
	AccuracyImprovement       float64   `json:"accuracyImprovement"`
	LastUpdate                time.Time `json:"lastUpdate"`
}

type CorrelationTimelinePoint struct {
	Timestamp time.Time `json:"timestamp"`
	Critical  int       `json:"critical"`
	High      int       `json:"high"`
	Medium    int       `json:"medium"`
	Low       int       `json:"low"`
}

type AttackChainStep struct {
	StepNumber   int       `json:"stepNumber"`
	Technique    string    `json:"technique"`
	Description  string    `json:"description"`
	Timestamp    time.Time `json:"timestamp"`
	RelativeTime string    `json:"relativeTime"`
	MitreID      string    `json:"mitreId,omitempty"`
	EventsCount  int       `json:"eventsCount"`
}

type CorrelatedIncident struct {
	CorrelationID  string              `json:"correlationId"`
	Pattern        string              `json:"pattern"`
	Severity       CorrelationSeverity `json:"severity"`
	EventsCount    int                 `json:"eventsCount"`
	TimeSpan       string              `json:"timeSpan"`
	Confidence     float64             `json:"confidence"`
	ConfidenceLevel ConfidenceLevel    `json:"confidenceLevel"`
	Status         CorrelationStatus   `json:"status"`
	FirstSeen      time.Time           `json:"firstSeen"`
	LastSeen       time.Time           `json:"lastSeen"`
	AttackChain    []AttackChainStep   `json:"attackChain,omitempty"`
}

type CorrelationRule struct {
	RuleName    string     `json:"ruleName"`
	Triggers24h int        `json:"triggers24h"`
	SuccessRate float64    `json:"successRate"`
	Status      RuleStatus `json:"status"`
	RuleID      string     `json:"ruleId"`
	Description string     `json:"description,omitempty"`
}

type AttackPattern struct {
	Pattern    string              `json:"pattern"`
	Count      int                 `json:"count"`
	Percentage float64             `json:"percentage"`
	Severity   CorrelationSeverity `json:"severity"`
}

type SeverityBreakdown struct {
	Severity   CorrelationSeverity `json:"severity"`
	Count      int                 `json:"count"`
	Percentage float64             `json:"percentage"`
}

type ConfidenceDistribution struct {
	Range      string  `json:"range"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

type EventCorrelationData struct {
	Stats                  CorrelationStats             `json:"stats"`
	Timeline               []CorrelationTimelinePoint   `json:"timeline"`
	Incidents              []CorrelatedIncident         `json:"incidents"`
	TopRules               []CorrelationRule            `json:"topRules"`
	AttackPatterns         []AttackPattern              `json:"attackPatterns"`
	SeverityBreakdown      []SeverityBreakdown          `json:"severityBreakdown"`
	ConfidenceDistribution []ConfidenceDistribution     `json:"confidenceDistribution"`
}

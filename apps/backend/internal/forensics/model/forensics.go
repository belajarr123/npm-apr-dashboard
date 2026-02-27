package model

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type ForensicsStats struct {
	ActiveInvestigations int64 `json:"activeInvestigations"`
	EvidenceCollected    int64 `json:"evidenceCollected"` // in bytes
	ChainOfCustody       int64 `json:"chainOfCustody"`    // percentage
	PendingAnalysis      int64 `json:"pendingAnalysis"`
	InvestigationsChange int64 `json:"investigationsChange"`
	EvidenceChange       int64 `json:"evidenceChange"`
	CustodyChange        int64 `json:"custodyChange"`
	PendingChange        int64 `json:"pendingChange"`
}

type Investigation struct {
	Rank            int    `json:"rank"`
	CaseID          string `json:"caseId"`
	RelatedIncident string `json:"relatedIncident"`
	Type            string `json:"type"`
	Investigator    string `json:"investigator"`
	EvidenceItems   int64  `json:"evidenceItems"`
	EvidenceSize    int64  `json:"evidenceSize"` // in bytes
	Status          string `json:"status"`
	Started         string `json:"started"`
}

type Evidence struct {
	Rank        int    `json:"rank"`
	EvidenceID  string `json:"evidenceId"`
	Type        string `json:"type"`
	Size        int64  `json:"size"` // in bytes
	Hash        string `json:"hash"`
	CaseID      string `json:"caseId"`
	Collected   string `json:"collected"`
	Investigator string `json:"investigator"`
}

type EvidenceTypeDistribution struct {
	Type           string  `json:"type"`
	Count          int64   `json:"count"`
	TotalSize      int64   `json:"totalSize"`
	Percentage     float64 `json:"percentage"`
}

type ForensicTool struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	ActiveTasks int64  `json:"activeTasks"`
	Status      string `json:"status"` // active, idle
}

type TimelineEntry struct {
	Timestamp    string `json:"timestamp"`
	EventType    string `json:"eventType"` // artifact, network, file, registry
	Event        string `json:"event"`
	Detail       string `json:"detail"`
	EvidenceID   string `json:"evidenceId"`
	EvidenceType string `json:"evidenceType"`
}

type ChainOfCustody struct {
	Rank         int    `json:"rank"`
	Action       string `json:"action"`
	PerformedBy  string `json:"performedBy"`
	Timestamp    string `json:"timestamp"`
	Location     string `json:"location"`
	Verified     bool   `json:"verified"`
	EvidenceID   string `json:"evidenceId"`
}

type AnalysisProgress struct {
	Stage      string  `json:"stage"`
	Progress   float64 `json:"progress"` // percentage
	Status     string  `json:"status"`
	StartTime  string  `json:"startTime"`
	EstimatedCompletion string `json:"estimatedCompletion"`
}

type ForensicsData struct {
	Stats                    ForensicsStats             `json:"stats"`
	ActiveInvestigations     []Investigation            `json:"activeInvestigations"`
	EvidenceRepository       []Evidence                 `json:"evidenceRepository"`
	EvidenceTypes            []EvidenceTypeDistribution `json:"evidenceTypes"`
	ForensicTools            []ForensicTool             `json:"forensicTools"`
	Timeline                 []TimelineEntry            `json:"timeline"`
	ChainOfCustody           []ChainOfCustody           `json:"chainOfCustody"`
	AnalysisProgress         []AnalysisProgress         `json:"analysisProgress"`
	LastUpdate               string                     `json:"lastUpdate"`
}

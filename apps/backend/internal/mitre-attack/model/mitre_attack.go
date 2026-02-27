package model

import "time"

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type MitreStats struct {
	DetectedTechniques   int     `json:"detectedTechniques"`
	ActiveTactics        int     `json:"activeTactics"`
	MappedAlerts         int64   `json:"mappedAlerts"`
	MitigationsApplied   int     `json:"mitigationsApplied"`
	CoveragePercent      float64 `json:"coveragePercent"`
	EffectivenessPercent float64 `json:"effectivenessPercent"`
	NewThisWeek          int     `json:"newThisWeek"`
}

type TacticColumn struct {
	TacticID   string      `json:"tacticId"`
	TacticName string      `json:"tacticName"`
	Techniques []Technique `json:"techniques"`
}

type Technique struct {
	TechniqueID    string `json:"techniqueId"`
	TechniqueName  string `json:"techniqueName"`
	DetectionCount int64  `json:"detectionCount"`
	Severity       string `json:"severity"`
	HeatLevel      string `json:"heatLevel"`
}

type TechniqueDetail struct {
	TechniqueID      string `json:"techniqueId"`
	TechniqueName    string `json:"techniqueName"`
	Tactic           string `json:"tactic"`
	Detections       int64  `json:"detections"`
	Severity         string `json:"severity"`
	MitigationStatus string `json:"mitigationStatus"`
	LastSeen         string `json:"lastSeen"`
}

type TrendPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Count     int64     `json:"count"`
}

type TechniqueTrend struct {
	TechniqueID   string       `json:"techniqueId"`
	TechniqueName string       `json:"techniqueName"`
	Points        []TrendPoint `json:"points"`
}

type Mitigation struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	Coverage    float64  `json:"coverage"`
	Techniques  []string `json:"techniques"`
	Icon        string   `json:"icon"`
}

type MitreAttackData struct {
	Stats            MitreStats         `json:"stats"`
	TacticsMatrix    []TacticColumn     `json:"tacticsMatrix"`
	TopTechniques    []Technique        `json:"topTechniques"`
	TechniqueTrends  []TechniqueTrend   `json:"techniqueTrends"`
	TechniqueDetails []TechniqueDetail  `json:"techniqueDetails"`
	Mitigations      []Mitigation       `json:"mitigations"`
	LastUpdate       string             `json:"lastUpdate"`
}

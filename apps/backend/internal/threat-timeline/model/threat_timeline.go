package model

import "time"

// ─── TimeRange filter ────────────────────────────────────────────────────────

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

func ParseTimeRange(s string) TimeRange {
	switch s {
	case "1h":
		return TimeRange1H
	case "6h":
		return TimeRange6H
	case "24h":
		return TimeRange24H
	case "30d":
		return TimeRange30D
	default:
		return TimeRange7D
	}
}

func (tr TimeRange) String() string {
	return string(tr)
}

// ─── Top-level response ──────────────────────────────────────────────────────

type ThreatTimelineData struct {
	Stats            TimelineStats      `json:"stats"`
	MainTimeline     []TimelinePoint    `json:"mainTimeline"`
	CriticalTimeline []TimelinePoint    `json:"criticalTimeline"`
	HighTimeline     []TimelinePoint    `json:"highTimeline"`
	Heatmap          []HeatmapRow       `json:"heatmap"`
	ThreatTypeTrends []ThreatTypeTrend  `json:"threatTypeTrends"`
	GeoTrends        []GeoTrend         `json:"geoTrends"`
	KeyEvents        []KeyEvent         `json:"keyEvents"`
	LastUpdate       time.Time          `json:"lastUpdate"`
}

// ─── Stats ───────────────────────────────────────────────────────────────────

type TimelineStats struct {
	TotalThreats         int     `json:"totalThreats"`
	TotalChangePercent   float64 `json:"totalChangePercent"`
	PeakHour             string  `json:"peakHour"`
	PeakHourCount        int     `json:"peakHourCount"`
	AveragePerHour       int     `json:"averagePerHour"`
	AverageChangePercent float64 `json:"averageChangePercent"`
	DetectionRate        float64 `json:"detectionRate"`
	DetectionRateChange  float64 `json:"detectionRateChange"`
}

// ─── Timeline point (shared by main / critical / high timelines) ─────────────

type TimelinePoint struct {
	Timestamp time.Time `json:"timestamp"`
	Count     int       `json:"count"`
}

// ─── Heatmap: one row per day, 12 two-hour buckets (00,02…22) ────────────────

type HeatmapRow struct {
	DayLabel     string `json:"dayLabel"`     // e.g. "Mon 17"
	HourlyValues []int  `json:"hourlyValues"` // len == 12
}

// ─── Threat-type trend (multi-line chart: one series per type) ───────────────

type ThreatTypeTrend struct {
	Label  string          `json:"label"`
	Points []TimelinePoint `json:"points"`
}

// ─── Geographic trend (multi-line chart: one series per country) ─────────────

type GeoTrend struct {
	Country string          `json:"country"`
	Points  []TimelinePoint `json:"points"`
}

// ─── Key security events (vertical timeline) ────────────────────────────────

type KeyEventSeverity string

const (
	KeyEventCritical KeyEventSeverity = "critical"
	KeyEventHigh     KeyEventSeverity = "high"
	KeyEventMedium   KeyEventSeverity = "medium"
)

type KeyEvent struct {
	Timestamp   time.Time        `json:"timestamp"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Severity    KeyEventSeverity `json:"severity"`
}
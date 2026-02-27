package model

import "time"

type TimeRange string

const (
	TimeRange15M TimeRange = "15m"
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
)

type TraceStatus string

const (
	TraceStatusSuccess TraceStatus = "success"
	TraceStatusError   TraceStatus = "error"
	TraceStatusAll     TraceStatus = "all"
)

type TraceSearchRequest struct {
	Service     string      `json:"service"`
	Operation   string      `json:"operation"`
	MinDuration int         `json:"min_duration"`
	MaxDuration int         `json:"max_duration"`
	Status      TraceStatus `json:"status"`
	TraceID     string      `json:"trace_id"`
	TimeRange   TimeRange   `json:"time_range"`
}

type TraceStats struct {
	ActiveTraces      int     `json:"active_traces"`
	AvgDuration       float64 `json:"avg_duration"`
	SlowTraces        int     `json:"slow_traces"`
	SlowTracesPercent float64 `json:"slow_traces_percent"`
	FailedTraces      int     `json:"failed_traces"`
	FailedPercent     float64 `json:"failed_percent"`
}

type Trace struct {
	TraceID   string      `json:"trace_id"`
	Service   string      `json:"service"`
	Operation string      `json:"operation"`
	Duration  float64     `json:"duration"`
	SpanCount int         `json:"span_count"`
	Status    TraceStatus `json:"status"`
	Timestamp time.Time   `json:"timestamp"`
}

type Span struct {
	SpanID      string            `json:"span_id"`
	ParentID    string            `json:"parent_id"`
	Service     string            `json:"service"`
	Operation   string            `json:"operation"`
	Duration    float64           `json:"duration"`
	StartTime   time.Time         `json:"start_time"`
	Status      TraceStatus       `json:"status"`
	Tags        map[string]string `json:"tags"`
	Error       string            `json:"error,omitempty"`
	StartOffset float64           `json:"start_offset"`
}

type TraceDetails struct {
	TraceID          string      `json:"trace_id"`
	TotalDuration    float64     `json:"total_duration"`
	TotalSpans       int         `json:"total_spans"`
	ServicesInvolved int         `json:"services_involved"`
	Status           TraceStatus `json:"status"`
	StartedAt        time.Time   `json:"started_at"`
	Spans            []Span      `json:"spans"`
}

type ServiceDependency struct {
	Service      string  `json:"service"`
	RequestCount int     `json:"request_count"`
	AvgDuration  float64 `json:"avg_duration"`
}

type DurationBucket struct {
	Range string `json:"range"`
	Count int    `json:"count"`
}

type TracingDashboard struct {
	Stats                 TraceStats          `json:"stats"`
	RecentTraces          []Trace             `json:"recent_traces"`
	ServiceDependencies   []ServiceDependency `json:"service_dependencies"`
	DurationDistribution  []DurationBucket    `json:"duration_distribution"`
}
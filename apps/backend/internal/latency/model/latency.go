package model

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type LatencyStats struct {
	AvgLatency    float64 `json:"avgLatency"`
	P95Latency    float64 `json:"p95Latency"`
	MaxLatency    float64 `json:"maxLatency"`
	Jitter        float64 `json:"jitter"`
	AvgChange     float64 `json:"avgChange"`
	P95Change     float64 `json:"p95Change"`
}

type LatencyPoint struct {
	Timestamp string  `json:"timestamp"`
	Latency   float64 `json:"latency"`
	Jitter    float64 `json:"jitter"`
}

type LatencyDistribution struct {
	Range   string  `json:"range"`
	Count   int64   `json:"count"`
	Percent float64 `json:"percent"`
}

type LatencyPercentile struct {
	Percentile string  `json:"percentile"`
	Latency    float64 `json:"latency"`
	Status     string  `json:"status"`
}

type EndpointLatency struct {
	Endpoint   string  `json:"endpoint"`
	Type       string  `json:"type"`
	CurrentRTT float64 `json:"currentRTT"`
	AvgRTT     float64 `json:"avgRTT"`
	MinRTT     float64 `json:"minRTT"`
	MaxRTT     float64 `json:"maxRTT"`
	Jitter     float64 `json:"jitter"`
	Status     string  `json:"status"`
}

type HeatmapRow struct {
	TimeRange string    `json:"timeRange"`
	Cells     []float64 `json:"cells"`
}

type LatencyTrend struct {
	Period string  `json:"period"`
	Value  float64 `json:"value"`
	Change float64 `json:"change"`
}

type LatencyData struct {
	Stats        LatencyStats          `json:"stats"`
	Timeline     []LatencyPoint        `json:"timeline"`
	Distribution []LatencyDistribution `json:"distribution"`
	Percentiles  []LatencyPercentile   `json:"percentiles"`
	Endpoints    []EndpointLatency     `json:"endpoints"`
	Heatmap      []HeatmapRow          `json:"heatmap"`
	Trends       []LatencyTrend        `json:"trends"`
	LastUpdate   string                `json:"lastUpdate"`
}

package model

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type ResponseTimeStats struct {
	TotalRequests   int64   `json:"totalRequests"`
	AvgResponseTime float64 `json:"avgResponseTime"`
	P50             float64 `json:"p50"`
	P95             float64 `json:"p95"`
	P99             float64 `json:"p99"`
	SlowRequests    int64   `json:"slowRequests"`
}

type ResponseTimePoint struct {
	Timestamp       string  `json:"timestamp"`
	AvgResponseTime float64 `json:"avgResponseTime"`
	P95ResponseTime float64 `json:"p95ResponseTime"`
}

type ResponseTimePercentiles struct {
	P50 float64 `json:"p50"`
	P75 float64 `json:"p75"`
	P90 float64 `json:"p90"`
	P95 float64 `json:"p95"`
	P99 float64 `json:"p99"`
}

type SlowRequest struct {
	Timestamp    string `json:"timestamp"`
	Method       string `json:"method"`
	Endpoint     string `json:"endpoint"`
	ResponseTime int    `json:"responseTime"`
	StatusCode   int    `json:"statusCode"`
}

type EndpointPerformance struct {
	Endpoint        string  `json:"endpoint"`
	RequestCount    int64   `json:"requestCount"`
	AvgResponseTime float64 `json:"avgResponseTime"`
	P95ResponseTime float64 `json:"p95ResponseTime"`
}

type ResponseTimeData struct {
	Stats               ResponseTimeStats         `json:"stats"`
	Timeline            []ResponseTimePoint       `json:"timeline"`
	Percentiles         ResponseTimePercentiles   `json:"percentiles"`
	SlowRequests        []SlowRequest             `json:"slowRequests"`
	EndpointPerformance []EndpointPerformance     `json:"endpointPerformance"`
}
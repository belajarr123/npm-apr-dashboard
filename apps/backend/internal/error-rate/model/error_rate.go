package model

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type ErrorRateStats struct {
	TotalRequests   int64   `json:"totalRequests"`
	TotalErrors     int64   `json:"totalErrors"`
	ErrorRate       float64 `json:"errorRate"`
	Status4xx       int64   `json:"status4xx"`
	Status5xx       int64   `json:"status5xx"`
	AvgResponseTime float64 `json:"avgResponseTime"`
}

type ErrorRatePoint struct {
	Timestamp    string  `json:"timestamp"`
	ErrorCount   int64   `json:"errorCount"`
	RequestCount int64   `json:"requestCount"`
	ErrorRate    float64 `json:"errorRate"`
}

type ErrorStatusDistribution struct {
	StatusCode int     `json:"statusCode"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

type ErrorTypeDistribution struct {
	ErrorType  string  `json:"errorType"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

type RecentError struct {
	Timestamp   string `json:"timestamp"`
	StatusCode  int    `json:"statusCode"`
	Method      string `json:"method"`
	Endpoint    string `json:"endpoint"`
	Message     string `json:"message"`
	SourceIP    string `json:"sourceIp"`
	UserAgent   string `json:"userAgent"`
}

type EndpointErrorRate struct {
	Endpoint    string  `json:"endpoint"`
	ErrorCount  int64   `json:"errorCount"`
	TotalCount  int64   `json:"totalCount"`
	ErrorRate   float64 `json:"errorRate"`
}

type TopErrorMessage struct {
	Message string `json:"message"`
	Count   int64  `json:"count"`
}

type ErrorAlert struct {
	Timestamp   string `json:"timestamp"`
	Severity    string `json:"severity"`
	Message     string `json:"message"`
	Endpoint    string `json:"endpoint"`
	ErrorRate   float64 `json:"errorRate"`
}

type ErrorRateData struct {
	Stats                   ErrorRateStats            `json:"stats"`
	Timeline                []ErrorRatePoint          `json:"timeline"`
	ErrorsByStatus          []ErrorStatusDistribution `json:"errorsByStatus"`
	ErrorsByType            []ErrorTypeDistribution   `json:"errorsByType"`
	RecentErrors            []RecentError             `json:"recentErrors"`
	EndpointErrorRates      []EndpointErrorRate       `json:"endpointErrorRates"`
	TopErrorMessages        []TopErrorMessage         `json:"topErrorMessages"`
	Alerts                  []ErrorAlert              `json:"alerts"`
}

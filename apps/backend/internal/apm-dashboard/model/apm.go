package model

import "time"

type APMDashboard struct {
	Stats               *APMStats             `json:"stats"`
	ApplicationHealth   []ApplicationHealth   `json:"application_health"`
	TopTransactions     []TopTransaction      `json:"top_transactions"`
	ExternalServices    []ExternalService     `json:"external_services"`
	UXMetrics           []UXMetric            `json:"ux_metrics"`
	ResourceUsage       []ResourceUsage       `json:"resource_usage"`
	ResponseTimeline    []ResponseTimeline    `json:"response_timeline"`
	ErrorDistribution   []ErrorDistribution   `json:"error_distribution"`
	Throughput          []ThroughputData      `json:"throughput"`
	RecentErrors        []ErrorEntry          `json:"recent_errors"`
	DatabasePerformance []DatabasePerf        `json:"database_performance"`
	LastUpdate          time.Time             `json:"last_update"`
}

type APMStats struct {
	OverallHealth    float64 `json:"overall_health"`
	HealthChange     float64 `json:"health_change"`
	AvgResponseTime  int64   `json:"avg_response_time"`
	ResponseChange   int64   `json:"response_change"`
	ErrorRate        float64 `json:"error_rate"`
	ErrorRateChange  float64 `json:"error_rate_change"`
	ActiveUsers      int     `json:"active_users"`
	ActiveUserChange int     `json:"active_user_change"`
}

type ApplicationHealth struct {
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Uptime    float64   `json:"uptime"`
	LastCheck time.Time `json:"last_check"`
}

type TopTransaction struct {
	Name            string  `json:"name"`
	RequestsPerMin  int     `json:"requests_per_min"`
	AvgResponseTime int64   `json:"avg_response_time"`
	AvgResponse     int64   `json:"avg_response"`
	P95ResponseTime int64   `json:"p95_response_time"`
	P95Latency      int64   `json:"p95_latency"`
	ErrorRate       float64 `json:"error_rate"`
	Apdex           float64 `json:"apdex"`
	ApdexScore      float64 `json:"apdex_score"`
	Status          string  `json:"status"`
}

type ExternalService struct {
	Service        string  `json:"service"`
	RequestsPerMin int     `json:"requests_per_min"`
	AvgLatency     int64   `json:"avg_latency"`
	SuccessRate    float64 `json:"success_rate"`
	Status         string  `json:"status"`
}

type UXMetric struct {
	Name        string `json:"name"`
	Value       int64  `json:"value"`
	Percentage  int    `json:"percentage"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type ResourceUsage struct {
	Name       string  `json:"name"`
	Percentage int     `json:"percentage"`
	Detail     string  `json:"detail"`
	Value      float64 `json:"value"`
	Total      float64 `json:"total"`
}

type ResponseTimeline struct {
	Timestamp   time.Time `json:"timestamp"`
	AvgResponse int64     `json:"avg_response"`
	P95Response int64     `json:"p95_response"`
	P99Response int64     `json:"p99_response"`
}

type ErrorDistribution struct {
	ErrorType string `json:"error_type"`
	Count     int    `json:"count"`
}

type ThroughputData struct {
	Timestamp      time.Time `json:"timestamp"`
	RequestsPerSec int       `json:"requests_per_sec"`
}

type ErrorEntry struct {
	Timestamp  time.Time `json:"timestamp"`
	ErrorType  string    `json:"error_type"`
	Category   string    `json:"category"`
	Endpoint   string    `json:"endpoint"`
	Message    string    `json:"message"`
	Count      int       `json:"count"`
	UserImpact string    `json:"user_impact"`
}

type DatabasePerf struct {
	Database       string  `json:"database"`
	QueriesPerSec  float64 `json:"queries_per_sec"`
	AvgQueryTime   float64 `json:"avg_query_time"`
	SlowQueries    int     `json:"slow_queries"`
	Status         string  `json:"status"`
}
package model

type TimeRange string

const (
	TimeRange1h  TimeRange = "1h"
	TimeRange6h  TimeRange = "6h"
	TimeRange24h TimeRange = "24h"
	TimeRange7d  TimeRange = "7d"
	TimeRange30d TimeRange = "30d"
)

type DatabasePerformanceData struct {
	Stats         DatabaseStats      `json:"stats"`
	Instances     []DatabaseInstance `json:"instances"`
	SlowQueries   []SlowQuery        `json:"slowQueries"`
	TopQueries    []TopQuery         `json:"topQueries"`
	RecentQueries []QueryDetail      `json:"recentQueries"`
	CacheMetrics  CacheMetrics       `json:"cacheMetrics"`
	LockMetrics   LockMetrics        `json:"lockMetrics"`
	LastUpdate    string             `json:"lastUpdate"`
}

type DatabaseStats struct {
	AvgQueryTime             float64 `json:"avgQueryTime"`
	AvgQueryTimeChange       float64 `json:"avgQueryTimeChange"`
	QueriesPerSecond         int64   `json:"queriesPerSecond"`
	QueriesPerSecondChange   int64   `json:"queriesPerSecondChange"`
	ActiveConnections        int64   `json:"activeConnections"`
	ActiveConnectionsPercent float64 `json:"activeConnectionsPercent"`
	SlowQueries              int64   `json:"slowQueries"`
	SlowQueriesChange        int64   `json:"slowQueriesChange"`
}

type DatabaseInstance struct {
	Instance       string  `json:"instance"`
	Type           string  `json:"type"`
	Status         string  `json:"status"`
	QueriesPerSec  int64   `json:"queriesPerSec"`
	AvgQueryTime   float64 `json:"avgQueryTime"`
	Connections    int     `json:"connections"`
	MaxConnections int     `json:"maxConnections"`
	CPU            int     `json:"cpu"`
	Memory         int     `json:"memory"`
}

type SlowQuery struct {
	Query         string  `json:"query"`
	Database      string  `json:"database"`
	ExecutionTime float64 `json:"executionTime"`
	RowsExamined  int64   `json:"rowsExamined"`
	RowsReturned  int64   `json:"rowsReturned"`
	Timestamp     string  `json:"timestamp"`
}

type TopQuery struct {
	Rank         int     `json:"rank"`
	QueryPattern string  `json:"queryPattern"`
	Count        int64   `json:"count"`
	AvgTime      float64 `json:"avgTime"`
	TotalTime    float64 `json:"totalTime"`
}

// UPDATED: Added Query field for actual query text
type QueryDetail struct {
	Timestamp     string  `json:"timestamp"`
	SourceIP      string  `json:"sourceIp"`
	SourcePort    int     `json:"sourcePort"`
	DestIP        string  `json:"destIp"`
	DestPort      int     `json:"destPort"`
	DatabaseType  string  `json:"databaseType"`
	Duration      float64 `json:"duration"`
	Status        string  `json:"status"`
	BytesSent     int64   `json:"bytesSent"`
	BytesReceived int64   `json:"bytesReceived"`
	Query         string  `json:"query,omitempty"` // Optional: SQL/NoSQL query or connection description
}

type CacheMetrics struct {
	HitRate      float64 `json:"hitRate"`
	MissRate     float64 `json:"missRate"`
	EvictionRate float64 `json:"evictionRate"`
}

type LockMetrics struct {
	ActiveLocks        int64   `json:"activeLocks"`
	LockWaitTime       float64 `json:"lockWaitTime"`
	Deadlocks24h       int64   `json:"deadlocks24h"`
	TransactionsPerSec int64   `json:"transactionsPerSec"`
}
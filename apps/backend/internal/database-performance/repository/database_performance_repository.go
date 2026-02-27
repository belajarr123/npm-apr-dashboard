package repository

import (
	"context"

	"backend/internal/database-performance/model"
)

// DatabasePerformanceRepository defines the interface for database performance data access
type DatabasePerformanceRepository interface {
	// GetPerformanceData retrieves complete database performance data for the given time range
	GetPerformanceData(ctx context.Context, timeRange model.TimeRange) (*model.DatabasePerformanceData, error)
	
	// GetStats retrieves overall database statistics
	GetStats(ctx context.Context, timeRange model.TimeRange) (*model.DatabaseStats, error)
	
	// GetInstances retrieves database instance information
	GetInstances(ctx context.Context, timeRange model.TimeRange) ([]model.DatabaseInstance, error)
	
	// GetSlowQueries retrieves slow queries with execution time details
	GetSlowQueries(ctx context.Context, timeRange model.TimeRange, limit int) ([]model.SlowQuery, error)
	
	// GetTopQueries retrieves most frequent query patterns
	GetTopQueries(ctx context.Context, timeRange model.TimeRange, limit int) ([]model.TopQuery, error)
	
	// GetRecentQueries retrieves recent query details
	GetRecentQueries(ctx context.Context, timeRange model.TimeRange, limit int) ([]model.QueryDetail, error)
	
	// GetCacheMetrics retrieves cache hit/miss metrics
	GetCacheMetrics(ctx context.Context, timeRange model.TimeRange) (*model.CacheMetrics, error)
	
	// GetLockMetrics retrieves lock and deadlock metrics
	GetLockMetrics(ctx context.Context, timeRange model.TimeRange) (*model.LockMetrics, error)
}
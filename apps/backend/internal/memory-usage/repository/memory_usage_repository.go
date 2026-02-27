package repository

import (
	"context"

	"backend/internal/memory-usage/model"
)

type MemoryUsageRepository interface {
	GetStats(ctx context.Context, tr model.TimeRange) (*model.MemoryStats, error)
	GetOverview(ctx context.Context) (*model.MemoryOverview, error)
	GetTimeline(ctx context.Context, tr model.TimeRange) ([]model.MemoryTimelinePoint, error)
	GetBreakdown(ctx context.Context) ([]model.MemoryBreakdown, error)
	GetTopProcesses(ctx context.Context, limit int) ([]model.TopMemoryProcess, error)
	GetSwapDetails(ctx context.Context) (*model.SwapDetails, error)
	GetPerformance(ctx context.Context) (*model.MemoryPerformance, error)
}

package repository

import (
	"context"

	"backend/internal/cpu-usage/model"
)

type CPUUsageRepository interface {
	GetStats(ctx context.Context, tr model.TimeRange) (*model.CPUStats, error)
	GetTimeline(ctx context.Context, tr model.TimeRange) ([]model.CPUTimelinePoint, error)
	GetCores(ctx context.Context) ([]model.CPUCore, error)
	GetTopProcesses(ctx context.Context, limit int) ([]model.TopProcess, error)
	GetBreakdown(ctx context.Context) (*model.CPUBreakdown, error)
	GetSystemActivity(ctx context.Context) (*model.SystemActivity, error)
}

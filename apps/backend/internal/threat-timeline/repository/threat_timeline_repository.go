package repository

import (
	"context"

	"backend/internal/threat-timeline/model"
)

type ThreatTimelineRepository interface {
	GetTimelineStats(ctx context.Context, tr model.TimeRange) (*model.TimelineStats, error)
	GetMainTimeline(ctx context.Context, tr model.TimeRange) ([]model.TimelinePoint, error)
	GetSeverityTimeline(ctx context.Context, tr model.TimeRange, severity string) ([]model.TimelinePoint, error)
	GetHeatmap(ctx context.Context) ([]model.HeatmapRow, error)
	GetThreatTypeTrends(ctx context.Context, tr model.TimeRange, topN int) ([]model.ThreatTypeTrend, error)
	GetGeoTrends(ctx context.Context, tr model.TimeRange, topN int) ([]model.GeoTrend, error)
	GetKeyEvents(ctx context.Context, tr model.TimeRange) ([]model.KeyEvent, error)
}

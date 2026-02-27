package repository

import (
	"context"
	
	"backend/internal/flow-analysis/model"
)

type FlowAnalysisRepository interface {
	GetStats(ctx context.Context, tr model.TimeRange) (*model.FlowStats, error)
	GetTimeline(ctx context.Context, tr model.TimeRange) ([]model.FlowTimelinePoint, error)
	GetActiveFlows(ctx context.Context, limit int, filter string) ([]model.ActiveFlow, error)
	GetSizeDistribution(ctx context.Context, tr model.TimeRange) ([]model.FlowDistribution, error)
	GetDurationDistribution(ctx context.Context, tr model.TimeRange) ([]model.FlowDistribution, error)
	GetTopSources(ctx context.Context, tr model.TimeRange, topN int) ([]model.TopSource, error)
	GetTopDestPorts(ctx context.Context, tr model.TimeRange, topN int) ([]model.TopDestPort, error)
	GetFlowPatterns(ctx context.Context, tr model.TimeRange) ([]model.FlowPattern, error)
	GetDirectionDistribution(ctx context.Context, tr model.TimeRange) ([]model.FlowDirection, error)
	GetStatsSummary(ctx context.Context) ([]model.FlowStatsSummary, error)
}

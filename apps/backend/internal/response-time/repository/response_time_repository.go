package repository

import (
	"context"
	"backend/internal/response-time/model"
)

type ResponseTimeRepository interface {
	GetStats(ctx context.Context, timeRange model.TimeRange) (*model.ResponseTimeStats, error)
	GetTimeline(ctx context.Context, timeRange model.TimeRange) ([]model.ResponseTimePoint, error)
	GetPercentiles(ctx context.Context, timeRange model.TimeRange) (*model.ResponseTimePercentiles, error)
	GetSlowRequests(ctx context.Context, timeRange model.TimeRange, threshold int, limit int) ([]model.SlowRequest, error)
	GetEndpointPerformance(ctx context.Context, timeRange model.TimeRange) ([]model.EndpointPerformance, error)
	GetResponseTimeData(ctx context.Context, timeRange model.TimeRange) (*model.ResponseTimeData, error)
}
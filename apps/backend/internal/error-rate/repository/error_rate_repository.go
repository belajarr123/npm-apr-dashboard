package repository

import (
	"context"
	"backend/internal/error-rate/model"
)

type ErrorRateRepository interface {
	GetStats(ctx context.Context, timeRange model.TimeRange) (*model.ErrorRateStats, error)
	GetTimeline(ctx context.Context, timeRange model.TimeRange) ([]model.ErrorRatePoint, error)
	GetErrorsByStatus(ctx context.Context, timeRange model.TimeRange) ([]model.ErrorStatusDistribution, error)
	GetErrorsByType(ctx context.Context, timeRange model.TimeRange) ([]model.ErrorTypeDistribution, error)
	GetRecentErrors(ctx context.Context, timeRange model.TimeRange, limit int) ([]model.RecentError, error)
	GetEndpointErrorRates(ctx context.Context, timeRange model.TimeRange) ([]model.EndpointErrorRate, error)
	GetTopErrorMessages(ctx context.Context, timeRange model.TimeRange) ([]model.TopErrorMessage, error)
	GetAlerts(ctx context.Context, timeRange model.TimeRange) ([]model.ErrorAlert, error)
}

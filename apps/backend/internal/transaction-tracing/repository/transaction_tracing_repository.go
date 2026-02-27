package repository

import (
	"context"
	"backend/internal/transaction-tracing/model"
)

type TransactionTracingRepository interface {
	GetTraceStats(ctx context.Context, timeRange model.TimeRange) (*model.TraceStats, error)
	SearchTraces(ctx context.Context, req model.TraceSearchRequest) ([]model.Trace, error)
	GetTraceDetails(ctx context.Context, traceID string) (*model.TraceDetails, error)
	GetServiceDependencies(ctx context.Context, timeRange model.TimeRange) ([]model.ServiceDependency, error)
	GetDurationDistribution(ctx context.Context, timeRange model.TimeRange) ([]model.DurationBucket, error)
	GetDashboard(ctx context.Context, timeRange model.TimeRange) (*model.TracingDashboard, error)
}
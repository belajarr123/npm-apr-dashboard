package service

import (
	"context"
	"backend/internal/transaction-tracing/model"
	"backend/internal/transaction-tracing/repository"
)

type TransactionTracingService interface {
	GetTraceStats(ctx context.Context, timeRange model.TimeRange) (*model.TraceStats, error)
	SearchTraces(ctx context.Context, req model.TraceSearchRequest) ([]model.Trace, error)
	GetTraceDetails(ctx context.Context, traceID string) (*model.TraceDetails, error)
	GetServiceDependencies(ctx context.Context, timeRange model.TimeRange) ([]model.ServiceDependency, error)
	GetDurationDistribution(ctx context.Context, timeRange model.TimeRange) ([]model.DurationBucket, error)
	GetDashboard(ctx context.Context, timeRange model.TimeRange) (*model.TracingDashboard, error)
}

type TransactionTracingServiceImpl struct {
	repo repository.TransactionTracingRepository
}

func NewTransactionTracingService(repo repository.TransactionTracingRepository) TransactionTracingService {
	return &TransactionTracingServiceImpl{repo: repo}
}

func (s *TransactionTracingServiceImpl) GetTraceStats(ctx context.Context, timeRange model.TimeRange) (*model.TraceStats, error) {
	return s.repo.GetTraceStats(ctx, timeRange)
}

func (s *TransactionTracingServiceImpl) SearchTraces(ctx context.Context, req model.TraceSearchRequest) ([]model.Trace, error) {
	return s.repo.SearchTraces(ctx, req)
}

func (s *TransactionTracingServiceImpl) GetTraceDetails(ctx context.Context, traceID string) (*model.TraceDetails, error) {
	return s.repo.GetTraceDetails(ctx, traceID)
}

func (s *TransactionTracingServiceImpl) GetServiceDependencies(ctx context.Context, timeRange model.TimeRange) ([]model.ServiceDependency, error) {
	return s.repo.GetServiceDependencies(ctx, timeRange)
}

func (s *TransactionTracingServiceImpl) GetDurationDistribution(ctx context.Context, timeRange model.TimeRange) ([]model.DurationBucket, error) {
	return s.repo.GetDurationDistribution(ctx, timeRange)
}

func (s *TransactionTracingServiceImpl) GetDashboard(ctx context.Context, timeRange model.TimeRange) (*model.TracingDashboard, error) {
	return s.repo.GetDashboard(ctx, timeRange)
}
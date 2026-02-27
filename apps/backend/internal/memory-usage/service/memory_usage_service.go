package service

import (
	"context"
	"time"

	"backend/internal/memory-usage/model"
	"backend/internal/memory-usage/repository"
)

type MemoryUsageService interface {
	GetMemoryUsageData(ctx context.Context, timeRange model.TimeRange) (*model.MemoryUsageData, error)
}

type MemoryUsageServiceImpl struct {
	repo repository.MemoryUsageRepository
}

func NewMemoryUsageService(repo repository.MemoryUsageRepository) MemoryUsageService {
	return &MemoryUsageServiceImpl{repo: repo}
}

func (s *MemoryUsageServiceImpl) GetMemoryUsageData(ctx context.Context, timeRange model.TimeRange) (*model.MemoryUsageData, error) {
	stats, err := s.repo.GetStats(ctx, timeRange)
	if err != nil {
		return nil, err
	}

	overview, err := s.repo.GetOverview(ctx)
	if err != nil {
		return nil, err
	}

	timeline, err := s.repo.GetTimeline(ctx, timeRange)
	if err != nil {
		return nil, err
	}

	breakdown, err := s.repo.GetBreakdown(ctx)
	if err != nil {
		return nil, err
	}

	topProcesses, err := s.repo.GetTopProcesses(ctx, 10)
	if err != nil {
		return nil, err
	}

	swapDetails, err := s.repo.GetSwapDetails(ctx)
	if err != nil {
		return nil, err
	}

	performance, err := s.repo.GetPerformance(ctx)
	if err != nil {
		return nil, err
	}

	return &model.MemoryUsageData{
		Stats:        *stats,
		Overview:     *overview,
		Timeline:     timeline,
		Breakdown:    breakdown,
		TopProcesses: topProcesses,
		SwapDetails:  *swapDetails,
		Performance:  *performance,
		LastUpdate:   time.Now().Format("02 Jan 2006, 15:04:05 MST"),
	}, nil
}

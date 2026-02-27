package service

import (
	"context"
	"time"

	"backend/internal/cpu-usage/model"
	"backend/internal/cpu-usage/repository"
)

type CPUUsageService interface {
	GetCPUUsageData(ctx context.Context, timeRange model.TimeRange) (*model.CPUUsageData, error)
}

type CPUUsageServiceImpl struct {
	repo repository.CPUUsageRepository
}

func NewCPUUsageService(repo repository.CPUUsageRepository) CPUUsageService {
	return &CPUUsageServiceImpl{repo: repo}
}

func (s *CPUUsageServiceImpl) GetCPUUsageData(ctx context.Context, timeRange model.TimeRange) (*model.CPUUsageData, error) {
	stats, err := s.repo.GetStats(ctx, timeRange)
	if err != nil {
		return nil, err
	}

	timeline, err := s.repo.GetTimeline(ctx, timeRange)
	if err != nil {
		return nil, err
	}

	cores, err := s.repo.GetCores(ctx)
	if err != nil {
		return nil, err
	}

	topProcesses, err := s.repo.GetTopProcesses(ctx, 10)
	if err != nil {
		return nil, err
	}

	breakdown, err := s.repo.GetBreakdown(ctx)
	if err != nil {
		return nil, err
	}

	systemActivity, err := s.repo.GetSystemActivity(ctx)
	if err != nil {
		return nil, err
	}

	return &model.CPUUsageData{
		Stats:          *stats,
		Timeline:       timeline,
		Cores:          cores,
		TopProcesses:   topProcesses,
		Breakdown:      *breakdown,
		SystemActivity: *systemActivity,
		LastUpdate:     time.Now().Format("02 Jan 2006, 15:04:05 MST"),
	}, nil
}

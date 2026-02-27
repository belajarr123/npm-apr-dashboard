package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"backend/internal/packet-loss/cache"
	"backend/internal/packet-loss/circuitbreaker"
	"backend/internal/packet-loss/model"
	"backend/internal/packet-loss/repository"
)

type PacketLossService interface {
	GetPacketLossData(ctx context.Context, tr model.TimeRange) (*model.PacketLossData, error)
}

type PacketLossServiceImpl struct {
	repo    repository.PacketLossRepository
	cache   *cache.PacketLossCache
	cb      *circuitbreaker.CircuitBreaker
	logger  *zap.Logger
}

func NewPacketLossService(repo repository.PacketLossRepository, cache *cache.PacketLossCache, logger *zap.Logger) PacketLossService {
	// Initialize circuit breaker
	cb := circuitbreaker.NewCircuitBreaker(
		"packet-loss",
		circuitbreaker.Config{
			MaxRequests: 3,
			Interval:    60 * time.Second,
			Timeout:     30 * time.Second,
			ReadyToTrip: func(counts circuitbreaker.Counts) bool {
				failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
				return counts.Requests >= 3 && failureRatio >= 0.6
			},
		},
		logger,
	)

	return &PacketLossServiceImpl{
		repo:   repo,
		cache:  cache,
		cb:     cb,
		logger: logger,
	}
}

func (s *PacketLossServiceImpl) GetPacketLossData(ctx context.Context, tr model.TimeRange) (*model.PacketLossData, error) {
	// Generate cache key
	cacheKey := fmt.Sprintf("packet-loss:%s", tr)

	// Try to get from cache
	if cachedData, found := s.cache.Get(ctx, cacheKey); found {
		s.logger.Info("returning cached packet loss data", zap.String("time_range", string(tr)))
		return cachedData, nil
	}

	// Fetch fresh data with circuit breaker protection
	var data *model.PacketLossData
	var fetchErr error

	err := s.cb.Execute(ctx, func() error {
		data, fetchErr = s.fetchPacketLossData(ctx, tr)
		return fetchErr
	})

	if err != nil {
		if err == circuitbreaker.ErrCircuitOpen {
			s.logger.Warn("circuit breaker is open for packet-loss")
			return nil, fmt.Errorf("service temporarily unavailable")
		}
		s.logger.Error("failed to fetch packet loss data",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		return nil, err
	}

	// Cache the result for 30 seconds
	if err := s.cache.Set(ctx, cacheKey, data, 30*time.Second); err != nil {
		s.logger.Warn("failed to cache packet loss data", zap.Error(err))
	}

	return data, nil
}

func (s *PacketLossServiceImpl) fetchPacketLossData(ctx context.Context, tr model.TimeRange) (*model.PacketLossData, error) {
	stats, err := s.repo.GetStats(ctx, tr)
	if err != nil {
		s.logger.Error("failed to get stats", zap.Error(err))
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	timeline, err := s.repo.GetTimeline(ctx, tr)
	if err != nil {
		s.logger.Error("failed to get timeline", zap.Error(err))
		return nil, fmt.Errorf("failed to get timeline: %w", err)
	}

	interfaces, err := s.repo.GetInterfaceStats(ctx, tr)
	if err != nil {
		s.logger.Error("failed to get interface stats", zap.Error(err))
		return nil, fmt.Errorf("failed to get interface stats: %w", err)
	}

	recentEvents, err := s.repo.GetRecentEvents(ctx, 10)
	if err != nil {
		s.logger.Error("failed to get recent events", zap.Error(err))
		return nil, fmt.Errorf("failed to get recent events: %w", err)
	}

	topDestinations, err := s.repo.GetTopDestinations(ctx, tr, 5)
	if err != nil {
		s.logger.Error("failed to get top destinations", zap.Error(err))
		return nil, fmt.Errorf("failed to get top destinations: %w", err)
	}

	hourlyPattern, err := s.repo.GetHourlyPattern(ctx)
	if err != nil {
		s.logger.Error("failed to get hourly pattern", zap.Error(err))
		return nil, fmt.Errorf("failed to get hourly pattern: %w", err)
	}

	qualityMetrics, err := s.repo.GetQualityMetrics(ctx, tr)
	if err != nil {
		s.logger.Error("failed to get quality metrics", zap.Error(err))
		return nil, fmt.Errorf("failed to get quality metrics: %w", err)
	}

	lossDistribution, err := s.repo.GetLossDistribution(ctx, tr)
	if err != nil {
		s.logger.Error("failed to get loss distribution", zap.Error(err))
		return nil, fmt.Errorf("failed to get loss distribution: %w", err)
	}

	s.logger.Info("successfully fetched all packet loss data", zap.String("time_range", string(tr)))

	return &model.PacketLossData{
		Stats:            *stats,
		Timeline:         timeline,
		Interfaces:       interfaces,
		RecentEvents:     recentEvents,
		TopDestinations:  topDestinations,
		HourlyPattern:    hourlyPattern,
		QualityMetrics:   *qualityMetrics,
		LossDistribution: lossDistribution,
		LastUpdate:       time.Now().Format("02 Jan 2006, 15:04:05 MST"),
	}, nil
}

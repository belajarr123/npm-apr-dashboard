package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"backend/internal/top-talker/cache"
	"backend/internal/top-talker/circuitbreaker"
	"backend/internal/top-talker/model"
	"backend/internal/top-talker/repository"
)

type TopTalkerService interface {
	GetTopTalkerData(ctx context.Context, tr model.TimeRange) (*model.TopTalkerData, error)
}

type TopTalkerServiceImpl struct {
	repo           repository.TopTalkerRepository
	cache          *cache.TopTalkerCache
	circuitBreaker *circuitbreaker.CircuitBreaker
	logger         *zap.Logger
}

func NewTopTalkerService(
	repo repository.TopTalkerRepository,
	cache *cache.TopTalkerCache,
	cb *circuitbreaker.CircuitBreaker,
	logger *zap.Logger,
) TopTalkerService {
	return &TopTalkerServiceImpl{
		repo:           repo,
		cache:          cache,
		circuitBreaker: cb,
		logger:         logger,
	}
}

func (s *TopTalkerServiceImpl) GetTopTalkerData(ctx context.Context, tr model.TimeRange) (*model.TopTalkerData, error) {
	cacheKey := fmt.Sprintf("top-talker:%s", string(tr))
	
	s.logger.Info("top-talker request",
		zap.String("time_range", string(tr)),
		zap.String("cache_key", cacheKey),
	)

	// Try cache first
	if cachedData, found := s.cache.Get(ctx, cacheKey); found {
		s.logger.Info("returning cached top talker data",
			zap.String("time_range", string(tr)),
			zap.String("cache_key", cacheKey),
		)
		return cachedData, nil
	}

	s.logger.Info("cache miss, fetching from opensearch",
		zap.String("time_range", string(tr)),
		zap.String("cache_key", cacheKey),
	)

	// Execute with circuit breaker
	var result *model.TopTalkerData
	var fetchErr error
	
	err := s.circuitBreaker.Execute(ctx, func() error {
		data, err := s.fetchTopTalkerData(ctx, tr)
		if err != nil {
			s.logger.Error("failed to fetch top talker data from opensearch",
				zap.String("time_range", string(tr)),
				zap.Error(err),
			)
			fetchErr = err
			return err
		}
		result = data
		return nil
	})

	if err != nil {
		s.logger.Error("circuit breaker execution failed",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		// Return the actual fetch error for better debugging
		if fetchErr != nil {
			return nil, fetchErr
		}
		return nil, err
	}

	// Cache the result
	cacheTTL := s.getCacheTTL(tr)
	if cacheErr := s.cache.Set(ctx, cacheKey, result, cacheTTL); cacheErr != nil {
		s.logger.Warn("failed to cache top talker data",
			zap.String("cache_key", cacheKey),
			zap.Duration("ttl", cacheTTL),
			zap.Error(cacheErr),
		)
		// Don't fail the request just because caching failed
	} else {
		s.logger.Info("top talker data cached successfully",
			zap.String("cache_key", cacheKey),
			zap.Duration("ttl", cacheTTL),
		)
	}

	s.logger.Info("top talker data fetched successfully",
		zap.String("time_range", string(tr)),
		zap.Int("hosts_count", len(result.TopTalkersByBytes)),
		zap.Int("conversations_count", len(result.TopConversations)),
		zap.Int64("total_traffic", result.Stats.TotalTrafficBytes),
	)

	return result, nil
}

func (s *TopTalkerServiceImpl) fetchTopTalkerData(ctx context.Context, tr model.TimeRange) (*model.TopTalkerData, error) {
	s.logger.Debug("fetching top talker components",
		zap.String("time_range", string(tr)),
	)

	// Stats
	stats, err := s.repo.GetStats(ctx, tr)
	if err != nil {
		s.logger.Error("GetStats failed",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}
	s.logger.Debug("stats fetched",
		zap.Int64("total_hosts", stats.TotalHosts),
		zap.Int64("total_traffic", stats.TotalTrafficBytes),
	)

	// Top Talkers by Bytes
	topTalkersByBytes, err := s.repo.GetTopTalkersByBytes(ctx, tr, 10)
	if err != nil {
		s.logger.Error("GetTopTalkersByBytes failed",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get top talkers by bytes: %w", err)
	}
	s.logger.Debug("top talkers by bytes fetched",
		zap.Int("count", len(topTalkersByBytes)),
	)

	// Top Talkers by Connections
	topTalkersByConnections, err := s.repo.GetTopTalkersByConnections(ctx, tr, 10)
	if err != nil {
		s.logger.Error("GetTopTalkersByConnections failed",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get top talkers by connections: %w", err)
	}
	s.logger.Debug("top talkers by connections fetched",
		zap.Int("count", len(topTalkersByConnections)),
	)

	// Top Conversations
	topConversations, err := s.repo.GetTopConversations(ctx, tr, 10)
	if err != nil {
		s.logger.Error("GetTopConversations failed",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get top conversations: %w", err)
	}
	s.logger.Debug("top conversations fetched",
		zap.Int("count", len(topConversations)),
	)

	// Timeline
	timeline, err := s.repo.GetTimeline(ctx, tr)
	if err != nil {
		s.logger.Error("GetTimeline failed",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get timeline: %w", err)
	}
	s.logger.Debug("timeline fetched",
		zap.Int("count", len(timeline)),
	)

	// Protocol Breakdown
	protocolBreakdown, err := s.repo.GetProtocolBreakdown(ctx, tr)
	if err != nil {
		s.logger.Error("GetProtocolBreakdown failed",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get protocol breakdown: %w", err)
	}
	s.logger.Debug("protocol breakdown fetched",
		zap.Int("count", len(protocolBreakdown)),
	)

	// Host Categories
	hostCategories, err := s.repo.GetHostCategories(ctx, tr)
	if err != nil {
		s.logger.Error("GetHostCategories failed",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get host categories: %w", err)
	}
	s.logger.Debug("host categories fetched",
		zap.Int("count", len(hostCategories)),
	)

	// Traffic Direction
	trafficDirection, err := s.repo.GetTrafficDirection(ctx, tr, 5)
	if err != nil {
		s.logger.Error("GetTrafficDirection failed",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get traffic direction: %w", err)
	}
	s.logger.Debug("traffic direction fetched",
		zap.Int("count", len(trafficDirection)),
	)

	// Geographic Distribution
	geographicDistribution, err := s.repo.GetGeographicDistribution(ctx, tr)
	if err != nil {
		s.logger.Error("GetGeographicDistribution failed",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get geographic distribution: %w", err)
	}
	s.logger.Debug("geographic distribution fetched",
		zap.Int("count", len(geographicDistribution)),
	)

	return &model.TopTalkerData{
		Stats:                   *stats,
		TopTalkersByBytes:       topTalkersByBytes,
		TopTalkersByConnections: topTalkersByConnections,
		TopConversations:        topConversations,
		Timeline:                timeline,
		ProtocolBreakdown:       protocolBreakdown,
		HostCategories:          hostCategories,
		TrafficDirection:        trafficDirection,
		GeographicDistribution:  geographicDistribution,
		LastUpdate:              time.Now().Format("02 Jan 2006, 15:04:05 MST"),
	}, nil
}

func (s *TopTalkerServiceImpl) getCacheTTL(tr model.TimeRange) time.Duration {
	switch tr {
	case model.TimeRange1H:
		return 1 * time.Minute
	case model.TimeRange6H:
		return 5 * time.Minute
	case model.TimeRange24H:
		return 10 * time.Minute
	case model.TimeRange7D:
		return 30 * time.Minute
	case model.TimeRange30D:
		return 1 * time.Hour
	default:
		return 1 * time.Minute
	}
}

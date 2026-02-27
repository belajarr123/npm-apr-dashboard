package service

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"backend/internal/database-performance/cache"
	"backend/internal/database-performance/circuitbreaker"
	"backend/internal/database-performance/model"
	"backend/internal/database-performance/repository"
)

type DatabasePerformanceService struct {
	repo              repository.DatabasePerformanceRepository
	cache             *cache.DatabasePerformanceCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewDatabasePerformanceService(
	repo repository.DatabasePerformanceRepository,
	cache *cache.DatabasePerformanceCache,
	logger *zap.Logger,
) *DatabasePerformanceService {
	opensearchBreaker := circuitbreaker.NewCircuitBreaker(
		"database-performance-opensearch",
		circuitbreaker.Config{
			MaxRequests: 2,
			Interval:    60 * time.Second,
			Timeout:     30 * time.Second,
			ReadyToTrip: func(counts circuitbreaker.Counts) bool {
				failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
				return counts.ConsecutiveFailures >= 5 || (counts.Requests >= 10 && failureRatio >= 0.5)
			},
		},
		logger,
	)

	redisBreaker := circuitbreaker.NewCircuitBreaker(
		"database-performance-redis",
		circuitbreaker.Config{
			MaxRequests: 1,
			Interval:    30 * time.Second,
			Timeout:     10 * time.Second,
			ReadyToTrip: func(counts circuitbreaker.Counts) bool {
				return counts.ConsecutiveFailures >= 10
			},
		},
		logger,
	)

	opensearchBreaker.OnStateChange(func(name string, from, to circuitbreaker.State) {
		logger.Warn("circuit breaker state changed",
			zap.String("breaker", name),
			zap.String("from", from.String()),
			zap.String("to", to.String()),
		)
	})

	redisBreaker.OnStateChange(func(name string, from, to circuitbreaker.State) {
		logger.Warn("circuit breaker state changed",
			zap.String("breaker", name),
			zap.String("from", from.String()),
			zap.String("to", to.String()),
		)
	})

	return &DatabasePerformanceService{
		repo:              repo,
		cache:             cache,
		logger:            logger,
		opensearchBreaker: opensearchBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *DatabasePerformanceService) GetPerformanceData(ctx context.Context, timeRange model.TimeRange) (*model.DatabasePerformanceData, error) {
	key := "database_performance_" + string(timeRange)

	var cached *model.DatabasePerformanceData
	var cacheHit bool

	err := s.redisBreaker.Execute(ctx, func() error {
		var ok bool
		cached, ok = s.cache.Get(ctx, key)
		cacheHit = ok
		if !ok {
			return nil
		}
		return nil
	})

	if err == nil && cacheHit {
		s.logger.Debug("cache hit for database performance data",
			zap.String("time_range", string(timeRange)),
		)
		return cached, nil
	}

	if err != nil && !errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		s.logger.Warn("cache access failed, fetching from repository",
			zap.Error(err),
		)
	} else if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		s.logger.Warn("redis circuit breaker is open, bypassing cache")
	}

	s.logger.Debug("cache miss for database performance data, fetching from repository",
		zap.String("time_range", string(timeRange)),
	)

	var data *model.DatabasePerformanceData
	queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	err = s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.repo.GetPerformanceData(queryCtx, timeRange)
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker is open",
				zap.String("cache_key", key),
			)
			return nil, errors.New("service temporarily unavailable, please try again later")
		}

		s.logger.Error("failed to fetch database performance data from repository",
			zap.Error(err),
			zap.String("cache_key", key),
		)
		return nil, err
	}

	cacheTTL := s.determineCacheTTL(timeRange)
	_ = s.redisBreaker.Execute(ctx, func() error {
		if err := s.cache.Set(ctx, key, data, cacheTTL); err != nil {
			s.logger.Warn("failed to store data in cache",
				zap.Error(err),
			)
			return err
		}
		s.logger.Debug("successfully cached database performance data",
			zap.String("cache_key", key),
			zap.Duration("ttl", cacheTTL),
		)
		return nil
	})

	return data, nil
}

func (s *DatabasePerformanceService) determineCacheTTL(tr model.TimeRange) time.Duration {
	switch tr {
	case model.TimeRange1h:
		return 1 * time.Minute
	case model.TimeRange6h:
		return 3 * time.Minute
	case model.TimeRange24h:
		return 10 * time.Minute
	case model.TimeRange7d:
		return 30 * time.Minute
	case model.TimeRange30d:
		return 1 * time.Hour
	default:
		return 1 * time.Minute
	}
}

func (s *DatabasePerformanceService) InvalidateCache(ctx context.Context, timeRange model.TimeRange) error {
	key := "database_performance_" + string(timeRange)
	s.logger.Info("manually invalidating database performance cache",
		zap.String("cache_key", key),
	)

	err := s.redisBreaker.Execute(ctx, func() error {
		return s.cache.Delete(ctx, key)
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			return errors.New("cache service unavailable")
		}
		return err
	}

	return nil
}

func (s *DatabasePerformanceService) InvalidateAllCache(ctx context.Context) error {
	s.logger.Info("invalidating all database performance cache")

	err := s.redisBreaker.Execute(ctx, func() error {
		return s.cache.DeletePattern(ctx, "database_performance_*")
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			return errors.New("cache service unavailable")
		}
		s.logger.Warn("failed to invalidate all cache", zap.Error(err))
		return err
	}

	return nil
}

func (s *DatabasePerformanceService) GetHealthStatus(ctx context.Context) map[string]interface{} {
	opensearchState := s.opensearchBreaker.GetState()
	opensearchCounts := s.opensearchBreaker.GetCounts()
	redisState := s.redisBreaker.GetState()
	redisCounts := s.redisBreaker.GetCounts()

	cacheHealthy := true
	if err := s.cache.HealthCheck(ctx); err != nil {
		cacheHealthy = false
	}

	return map[string]interface{}{
		"status": s.determineOverallStatus(opensearchState, redisState),
		"components": map[string]interface{}{
			"opensearch": map[string]interface{}{
				"circuit_breaker": map[string]interface{}{
					"state":                opensearchState.String(),
					"requests":             opensearchCounts.Requests,
					"successes":            opensearchCounts.TotalSuccesses,
					"failures":             opensearchCounts.TotalFailures,
					"consecutive_failures": opensearchCounts.ConsecutiveFailures,
				},
			},
			"redis": map[string]interface{}{
				"healthy": cacheHealthy,
				"circuit_breaker": map[string]interface{}{
					"state":                redisState.String(),
					"requests":             redisCounts.Requests,
					"successes":            redisCounts.TotalSuccesses,
					"failures":             redisCounts.TotalFailures,
					"consecutive_failures": redisCounts.ConsecutiveFailures,
				},
			},
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}
}

func (s *DatabasePerformanceService) determineOverallStatus(opensearchState, redisState circuitbreaker.State) string {
	if opensearchState == circuitbreaker.StateOpen {
		return "critical"
	}
	if opensearchState == circuitbreaker.StateHalfOpen || redisState == circuitbreaker.StateOpen {
		return "degraded"
	}
	if redisState == circuitbreaker.StateHalfOpen {
		return "healthy_with_warnings"
	}
	return "healthy"
}
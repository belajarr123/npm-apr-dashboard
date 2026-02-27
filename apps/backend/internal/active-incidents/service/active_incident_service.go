package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"backend/internal/active-incidents/cache"
	"backend/internal/active-incidents/circuitbreaker"
	"backend/internal/active-incidents/model"
	"backend/internal/active-incidents/repository"
)

type ActiveIncidentService interface {
	GetActiveIncidentData(ctx context.Context, filters map[string]string) (*model.ActiveIncidentData, error)
	InvalidateCache(ctx context.Context) error
	GetHealthStatus(ctx context.Context) map[string]interface{}
}

type activeIncidentServiceImpl struct {
	repo              repository.ActiveIncidentRepository
	cache             *cache.ActiveIncidentCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewActiveIncidentService(
	repo repository.ActiveIncidentRepository,
	cache *cache.ActiveIncidentCache,
	logger *zap.Logger,
) ActiveIncidentService {
	opensearchBreaker := circuitbreaker.NewCircuitBreaker(
		"opensearch-active-incidents",
		circuitbreaker.Config{
			MaxRequests: 5,
			Interval:    60 * time.Second,
			Timeout:     60 * time.Second,
			ReadyToTrip: func(counts circuitbreaker.Counts) bool {
				failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
				return counts.ConsecutiveFailures >= 10 || (counts.Requests >= 20 && failureRatio >= 0.7)
			},
		},
		logger,
	)

	redisBreaker := circuitbreaker.NewCircuitBreaker(
		"redis-active-incidents",
		circuitbreaker.Config{
			MaxRequests: 3,
			Interval:    30 * time.Second,
			Timeout:     15 * time.Second,
			ReadyToTrip: func(counts circuitbreaker.Counts) bool {
				return counts.ConsecutiveFailures >= 15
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

	return &activeIncidentServiceImpl{
		repo:              repo,
		cache:             cache,
		logger:            logger,
		opensearchBreaker: opensearchBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *activeIncidentServiceImpl) GetActiveIncidentData(ctx context.Context, filters map[string]string) (*model.ActiveIncidentData, error) {
	key := fmt.Sprintf("active_incidents_%v", filters)

	var cached *model.ActiveIncidentData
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
		s.logger.Debug("cache hit for active incident data")
		return cached, nil
	}

	if err != nil && !errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		s.logger.Warn("cache access failed, fetching from repository",
			zap.Error(err),
		)
	} else if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		s.logger.Warn("redis circuit breaker is open, bypassing cache")
	}

	s.logger.Debug("cache miss for active incident data, fetching from repository")

	var data *model.ActiveIncidentData
	queryCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	err = s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.repo.GetActiveIncidentData(queryCtx, filters)
		if fetchErr != nil {
			s.logger.Error("repository query failed",
				zap.Error(fetchErr),
				zap.String("cache_key", key),
			)
		}
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker is open",
				zap.String("cache_key", key),
			)
			return nil, errors.New("service temporarily unavailable, please try again later")
		}

		s.logger.Error("failed to fetch active incident data from repository",
			zap.Error(err),
			zap.String("cache_key", key),
		)
		return nil, err
	}

	_ = s.redisBreaker.Execute(ctx, func() error {
		if err := s.cache.Set(ctx, key, data, 60*time.Second); err != nil {
			s.logger.Warn("failed to store data in cache",
				zap.Error(err),
			)
			return err
		}
		s.logger.Debug("successfully cached active incident data",
			zap.String("cache_key", key),
			zap.Duration("ttl", 60*time.Second),
		)
		return nil
	})

	return data, nil
}

func (s *activeIncidentServiceImpl) InvalidateCache(ctx context.Context) error {
	key := "active_incidents"
	s.logger.Info("manually invalidating active incident cache", zap.String("cache_key", key))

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

func (s *activeIncidentServiceImpl) GetHealthStatus(ctx context.Context) map[string]interface{} {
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

func (s *activeIncidentServiceImpl) determineOverallStatus(opensearchState, redisState circuitbreaker.State) string {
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
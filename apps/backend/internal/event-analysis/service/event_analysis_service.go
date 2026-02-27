package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"backend/internal/event-analysis/cache"
	"backend/internal/event-analysis/circuitbreaker"
	"backend/internal/event-analysis/model"
	"backend/internal/event-analysis/repository"
)

type EventAnalysisService interface {
	GetEventAnalysis(ctx context.Context, severity string) (*model.EventAnalysisData, error)
	InvalidateCache(ctx context.Context, severity string) error
	GetHealthStatus(ctx context.Context) map[string]interface{}
}

type eventAnalysisService struct {
	repo              repository.EventAnalysisRepository
	cache             *cache.EventAnalysisCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewEventAnalysisService(
	repo repository.EventAnalysisRepository,
	cache *cache.EventAnalysisCache,
	logger *zap.Logger,
) EventAnalysisService {
	// Setup circuit breaker untuk OpenSearch
	opensearchBreaker := circuitbreaker.NewCircuitBreaker(
		"opensearch-event-analysis",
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

	// Setup circuit breaker untuk Redis
	redisBreaker := circuitbreaker.NewCircuitBreaker(
		"redis-event-analysis",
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

	// Log state changes untuk monitoring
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

	return &eventAnalysisService{
		repo:              repo,
		cache:             cache,
		logger:            logger,
		opensearchBreaker: opensearchBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *eventAnalysisService) GetEventAnalysis(ctx context.Context, severity string) (*model.EventAnalysisData, error) {
	key := fmt.Sprintf("event_analysis:%s", severity)

	// Try cache first (dengan circuit breaker protection)
	var cached *model.EventAnalysisData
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

	// Jika ada data di cache, return
	if err == nil && cacheHit {
		s.logger.Debug("cache hit for event analysis data",
			zap.String("severity", severity),
		)
		return cached, nil
	}

	// Log jika circuit breaker terbuka atau ada error lain
	if err != nil && !errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		s.logger.Warn("cache access failed, fetching from repository",
			zap.Error(err),
		)
	} else if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		s.logger.Warn("redis circuit breaker is open, bypassing cache")
	}

	s.logger.Debug("cache miss for event analysis data, fetching from repository",
		zap.String("severity", severity),
	)

	// Fetch from repository dengan circuit breaker protection
	var data *model.EventAnalysisData
	queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	err = s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.repo.GetEventAnalysisData(queryCtx, severity)
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker is open",
				zap.String("cache_key", key),
			)
			return nil, errors.New("service temporarily unavailable, please try again later")
		}

		s.logger.Error("failed to fetch event analysis data from repository",
			zap.Error(err),
			zap.String("cache_key", key),
		)
		return nil, err
	}

	// Try to cache the result (best effort, don't fail if cache is down)
	_ = s.redisBreaker.Execute(ctx, func() error {
		if err := s.cache.Set(ctx, key, data, 30*time.Second); err != nil {
			s.logger.Warn("failed to store data in cache",
				zap.Error(err),
			)
			return err
		}
		s.logger.Debug("successfully cached event analysis data",
			zap.String("cache_key", key),
			zap.Duration("ttl", 30*time.Second),
		)
		return nil
	})

	return data, nil
}

func (s *eventAnalysisService) InvalidateCache(ctx context.Context, severity string) error {
	key := fmt.Sprintf("event_analysis:%s", severity)
	s.logger.Info("manually invalidating event analysis cache",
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

func (s *eventAnalysisService) GetHealthStatus(ctx context.Context) map[string]interface{} {
	opensearchState := s.opensearchBreaker.GetState()
	opensearchCounts := s.opensearchBreaker.GetCounts()
	redisState := s.redisBreaker.GetState()
	redisCounts := s.redisBreaker.GetCounts()

	// Check cache health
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

func (s *eventAnalysisService) determineOverallStatus(opensearchState, redisState circuitbreaker.State) string {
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

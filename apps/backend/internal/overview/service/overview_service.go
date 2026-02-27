package service

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"backend/internal/overview/cache"
	"backend/internal/overview/circuitbreaker"
	"backend/internal/overview/model"
	"backend/internal/overview/repository"
)

type OverviewService struct {
	repo              repository.OverviewRepository
	cache             *cache.OverviewCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewOverviewService(
	repo repository.OverviewRepository,
	cache *cache.OverviewCache,
	logger *zap.Logger,
) *OverviewService {
	// Setup circuit breaker untuk OpenSearch
	opensearchBreaker := circuitbreaker.NewCircuitBreaker(
		"opensearch",
		circuitbreaker.Config{
			MaxRequests: 2, // Allow 2 requests in half-open state
			Interval:    60 * time.Second,
			Timeout:     30 * time.Second,
			ReadyToTrip: func(counts circuitbreaker.Counts) bool {
				// Open circuit jika 5 consecutive failures atau failure rate > 50%
				failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
				return counts.ConsecutiveFailures >= 5 || (counts.Requests >= 10 && failureRatio >= 0.5)
			},
		},
		logger,
	)

	// Setup circuit breaker untuk Redis
	redisBreaker := circuitbreaker.NewCircuitBreaker(
		"redis",
		circuitbreaker.Config{
			MaxRequests: 1,
			Interval:    30 * time.Second,
			Timeout:     10 * time.Second,
			ReadyToTrip: func(counts circuitbreaker.Counts) bool {
				// Redis lebih toleran, open setelah 10 consecutive failures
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

	return &OverviewService{
		repo:              repo,
		cache:             cache,
		logger:            logger,
		opensearchBreaker: opensearchBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *OverviewService) GetOverviewData(ctx context.Context) (*model.Overview, error) {
	key := "overview_data"

	// Try cache first (dengan circuit breaker protection)
	var cached *model.Overview
	var cacheHit bool

	err := s.redisBreaker.Execute(ctx, func() error {
		var ok bool
		cached, ok = s.cache.Get(ctx, key)
		cacheHit = ok
		if !ok {
			// Cache miss bukan error, tapi kita return nil untuk continue
			return nil
		}
		return nil
	})

	// Jika ada data di cache, return
	if err == nil && cacheHit {
		s.logger.Debug("cache hit for overview data")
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

	s.logger.Debug("cache miss for overview data, fetching from repository")

	// Fetch from repository dengan circuit breaker protection
	var data *model.Overview
	queryCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	err = s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.repo.GetOverviewData(queryCtx)
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker is open",
				zap.String("cache_key", key),
			)
			return nil, errors.New("service temporarily unavailable, please try again later")
		}
		
		s.logger.Error("failed to fetch overview data from repository",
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
			// Return error untuk update circuit breaker counts
			return err
		}
		s.logger.Debug("successfully cached overview data",
			zap.String("cache_key", key),
			zap.Duration("ttl", 30*time.Second),
		)
		return nil
	})

	return data, nil
}

// InvalidateCache menghapus cache secara manual
func (s *OverviewService) InvalidateCache(ctx context.Context) error {
	key := "overview_data"
	s.logger.Info("manually invalidating overview cache", zap.String("cache_key", key))
	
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

// GetHealthStatus mengembalikan status kesehatan service termasuk circuit breakers
func (s *OverviewService) GetHealthStatus(ctx context.Context) map[string]interface{} {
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

// determineOverallStatus menentukan overall health status
func (s *OverviewService) determineOverallStatus(opensearchState, redisState circuitbreaker.State) string {
	// Jika OpenSearch circuit open, status critical
	if opensearchState == circuitbreaker.StateOpen {
		return "critical"
	}

	// Jika OpenSearch half-open atau Redis open, status degraded
	if opensearchState == circuitbreaker.StateHalfOpen || redisState == circuitbreaker.StateOpen {
		return "degraded"
	}

	// Jika Redis half-open, masih healthy tapi warning
	if redisState == circuitbreaker.StateHalfOpen {
		return "healthy_with_warnings"
	}

	// Semua normal
	return "healthy"
}

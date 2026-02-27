package service

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"backend/internal/unique_ips_detail/cache"
	"backend/internal/unique_ips_detail/circuitbreaker"
	"backend/internal/unique_ips_detail/model"
	"backend/internal/unique_ips_detail/repository"
)

type UniqueIPsDetailService struct {
	repo              repository.UniqueIPsDetailRepository
	cache             *cache.UniqueIPsDetailCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewUniqueIPsDetailService(
	repo repository.UniqueIPsDetailRepository,
	c *cache.UniqueIPsDetailCache,
	logger *zap.Logger,
) *UniqueIPsDetailService {
	// Timeout lebih panjang karena aggregation berat
	osBreaker := circuitbreaker.NewCircuitBreaker(
		"unique_ips_detail_opensearch",
		circuitbreaker.Config{
			MaxRequests: 2,
			Interval:    60 * time.Second,
			Timeout:     30 * time.Second,
			ReadyToTrip: func(counts circuitbreaker.Counts) bool {
				if counts.Requests == 0 {
					return false
				}
				failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
				return counts.ConsecutiveFailures >= 5 || (counts.Requests >= 10 && failureRatio >= 0.5)
			},
		},
		logger,
	)

	redisBreaker := circuitbreaker.NewCircuitBreaker(
		"unique_ips_detail_redis",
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

	osBreaker.OnStateChange(func(name string, from, to circuitbreaker.State) {
		logger.Warn("circuit breaker state changed",
			zap.String("breaker", name),
			zap.String("from", from.String()),
			zap.String("to", to.String()),
		)
	})

	return &UniqueIPsDetailService{
		repo:              repo,
		cache:             c,
		logger:            logger,
		opensearchBreaker: osBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *UniqueIPsDetailService) GetUniqueIPs(ctx context.Context, req model.UniqueIPRequest) (*model.UniqueIPResponse, error) {
	// 1. Try cache
	var cached *model.UniqueIPResponse
	var cacheHit bool

	_ = s.redisBreaker.Execute(ctx, func() error {
		cached, cacheHit = s.cache.Get(ctx, req)
		return nil
	})

	if cacheHit && cached != nil {
		s.logger.Debug("unique_ips_detail cache hit")
		return cached, nil
	}

	// 2. Query OpenSearch (aggregation berat — timeout 30s)
	var data *model.UniqueIPResponse

	queryCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	err := s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.repo.GetUniqueIPs(queryCtx, req)
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker open for unique_ips_detail")
			return nil, errors.New("service temporarily unavailable, please try again later")
		}
		s.logger.Error("failed to get unique IPs", zap.Error(err))
		return nil, err
	}

	// 3. Cache result (best-effort)
	_ = s.redisBreaker.Execute(ctx, func() error {
		return s.cache.Set(ctx, req, data)
	})

	return data, nil
}

func (s *UniqueIPsDetailService) GetHealthStatus(ctx context.Context) map[string]interface{} {
	osState    := s.opensearchBreaker.GetState()
	osCounts   := s.opensearchBreaker.GetCounts()
	redisState  := s.redisBreaker.GetState()
	redisCounts := s.redisBreaker.GetCounts()

	cacheHealthy := s.cache.HealthCheck(ctx) == nil

	status := "healthy"
	if osState == circuitbreaker.StateOpen {
		status = "critical"
	} else if osState == circuitbreaker.StateHalfOpen || redisState == circuitbreaker.StateOpen {
		status = "degraded"
	}

	return map[string]interface{}{
		"status": status,
		"components": map[string]interface{}{
			"opensearch": map[string]interface{}{
				"circuit_breaker_state": osState.String(),
				"consecutive_failures":  osCounts.ConsecutiveFailures,
				"total_requests":        osCounts.Requests,
			},
			"redis": map[string]interface{}{
				"healthy":               cacheHealthy,
				"circuit_breaker_state": redisState.String(),
				"consecutive_failures":  redisCounts.ConsecutiveFailures,
			},
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}
}

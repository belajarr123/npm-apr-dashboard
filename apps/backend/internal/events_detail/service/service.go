package service

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"backend/internal/events_detail/cache"
	"backend/internal/events_detail/circuitbreaker"
	"backend/internal/events_detail/model"
	"backend/internal/events_detail/repository"
)

type EventsDetailService struct {
	repo              repository.EventsDetailRepository
	cache             *cache.EventsDetailCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewEventsDetailService(
	repo repository.EventsDetailRepository,
	c *cache.EventsDetailCache,
	logger *zap.Logger,
) *EventsDetailService {
	osBreaker := circuitbreaker.NewCircuitBreaker(
		"events_detail_opensearch",
		circuitbreaker.Config{
			MaxRequests: 2,
			Interval:    60 * time.Second,
			Timeout:     30 * time.Second,
			ReadyToTrip: func(counts circuitbreaker.Counts) bool {
				failureRatio := float64(counts.TotalFailures) / float64(max1(counts.Requests, 1))
				return counts.ConsecutiveFailures >= 5 || (counts.Requests >= 10 && failureRatio >= 0.5)
			},
		},
		logger,
	)

	redisBreaker := circuitbreaker.NewCircuitBreaker(
		"events_detail_redis",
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

	return &EventsDetailService{
		repo:              repo,
		cache:             c,
		logger:            logger,
		opensearchBreaker: osBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *EventsDetailService) GetEvents(ctx context.Context, req model.EventsDetailRequest) (*model.EventsDetailResponse, error) {
	// 1. Try cache
	var cached *model.EventsDetailResponse
	var cacheHit bool

	_ = s.redisBreaker.Execute(ctx, func() error {
		var ok bool
		cached, ok = s.cache.Get(ctx, req)
		cacheHit = ok
		return nil
	})

	if cacheHit && cached != nil {
		s.logger.Debug("cache hit for events_detail")
		return cached, nil
	}

	// 2. Query OpenSearch dengan circuit breaker
	var data *model.EventsDetailResponse

	queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	err := s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.repo.GetEvents(queryCtx, req)
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker open")
			return nil, errors.New("service temporarily unavailable, please try again later")
		}
		s.logger.Error("failed to get events", zap.Error(err))
		return nil, err
	}

	// 3. Store to cache (best-effort)
	_ = s.redisBreaker.Execute(ctx, func() error {
		return s.cache.Set(ctx, req, data)
	})

	return data, nil
}

func (s *EventsDetailService) GetHealthStatus(ctx context.Context) map[string]interface{} {
	osState := s.opensearchBreaker.GetState()
	osCounts := s.opensearchBreaker.GetCounts()
	redisState := s.redisBreaker.GetState()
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
				"circuit_breaker_state":    osState.String(),
				"consecutive_failures":     osCounts.ConsecutiveFailures,
				"total_requests":           osCounts.Requests,
			},
			"redis": map[string]interface{}{
				"healthy":                  cacheHealthy,
				"circuit_breaker_state":    redisState.String(),
				"consecutive_failures":     redisCounts.ConsecutiveFailures,
			},
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}
}

func max1(a, b uint32) uint32 {
	if a > b {
		return a
	}
	return b
}

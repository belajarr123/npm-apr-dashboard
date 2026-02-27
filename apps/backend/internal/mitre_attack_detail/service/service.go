package service

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"backend/internal/mitre_attack_detail/cache"
	"backend/internal/mitre_attack_detail/circuitbreaker"
	"backend/internal/mitre_attack_detail/model"
	"backend/internal/mitre_attack_detail/repository"
)

type MitreAttackService struct {
	repo              repository.MitreAttackRepository
	cache             *cache.MitreAttackCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewMitreAttackService(
	repo repository.MitreAttackRepository,
	c *cache.MitreAttackCache,
	logger *zap.Logger,
) *MitreAttackService {
	osBreaker := circuitbreaker.NewCircuitBreaker(
		"mitre_attack_opensearch",
		circuitbreaker.Config{
			MaxRequests: 2,
			Interval:    60 * time.Second,
			Timeout:     30 * time.Second,
			ReadyToTrip: func(counts circuitbreaker.Counts) bool {
				if counts.Requests == 0 {
					return false
				}
				ratio := float64(counts.TotalFailures) / float64(counts.Requests)
				return counts.ConsecutiveFailures >= 5 || (counts.Requests >= 10 && ratio >= 0.5)
			},
		},
		logger,
	)
	redisBreaker := circuitbreaker.NewCircuitBreaker(
		"mitre_attack_redis",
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
	return &MitreAttackService{
		repo: repo, cache: c, logger: logger,
		opensearchBreaker: osBreaker, redisBreaker: redisBreaker,
	}
}

func (s *MitreAttackService) GetMatrix(ctx context.Context, req model.MitreAttackRequest) (*model.MitreAttackResponse, error) {
	var cached *model.MitreAttackResponse
	var hit bool
	_ = s.redisBreaker.Execute(ctx, func() error {
		cached, hit = s.cache.GetMatrix(ctx, req)
		return nil
	})
	if hit && cached != nil {
		return cached, nil
	}

	var data *model.MitreAttackResponse
	qCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	err := s.opensearchBreaker.Execute(qCtx, func() error {
		var e error
		data, e = s.repo.GetMatrix(qCtx, req)
		return e
	})
	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			return nil, errors.New("service temporarily unavailable, please try again later")
		}
		s.logger.Error("GetMatrix failed", zap.Error(err))
		return nil, err
	}

	_ = s.redisBreaker.Execute(ctx, func() error {
		return s.cache.SetMatrix(ctx, req, data)
	})
	return data, nil
}

func (s *MitreAttackService) GetAlerts(ctx context.Context, req model.MitreAlertsRequest) (*model.MitreAlertsResponse, error) {
	var cached *model.MitreAlertsResponse
	var hit bool
	_ = s.redisBreaker.Execute(ctx, func() error {
		cached, hit = s.cache.GetAlerts(ctx, req)
		return nil
	})
	if hit && cached != nil {
		return cached, nil
	}

	var data *model.MitreAlertsResponse
	qCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	err := s.opensearchBreaker.Execute(qCtx, func() error {
		var e error
		data, e = s.repo.GetAlerts(qCtx, req)
		return e
	})
	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			return nil, errors.New("service temporarily unavailable, please try again later")
		}
		s.logger.Error("GetAlerts failed", zap.Error(err))
		return nil, err
	}

	_ = s.redisBreaker.Execute(ctx, func() error {
		return s.cache.SetAlerts(ctx, req, data)
	})
	return data, nil
}

func (s *MitreAttackService) GetHealthStatus(ctx context.Context) map[string]interface{} {
	osState := s.opensearchBreaker.GetState()
	osCounts := s.opensearchBreaker.GetCounts()
	redisState := s.redisBreaker.GetState()
	redisCounts := s.redisBreaker.GetCounts()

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
				"healthy":               s.cache.HealthCheck(ctx) == nil,
				"circuit_breaker_state": redisState.String(),
				"consecutive_failures":  redisCounts.ConsecutiveFailures,
			},
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}
}

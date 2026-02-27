package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"backend/internal/mitre-attack/cache"
	"backend/internal/mitre-attack/circuitbreaker"
	"backend/internal/mitre-attack/model"
	"backend/internal/mitre-attack/repository"
)

type MitreAttackService interface {
	GetMitreAttackData(ctx context.Context, tr model.TimeRange) (*model.MitreAttackData, error)
	InvalidateCache(ctx context.Context, tr model.TimeRange) error
	GetHealthStatus(ctx context.Context) map[string]interface{}
}

type MitreAttackServiceImpl struct {
	repo              repository.MitreAttackRepository
	cache             *cache.MitreAttackCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewMitreAttackService(
	repo repository.MitreAttackRepository,
	cache *cache.MitreAttackCache,
	logger *zap.Logger,
) MitreAttackService {
	opensearchBreaker := circuitbreaker.NewCircuitBreaker(
		"mitre-opensearch",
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
		"mitre-redis",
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

	return &MitreAttackServiceImpl{
		repo:              repo,
		cache:             cache,
		logger:            logger,
		opensearchBreaker: opensearchBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *MitreAttackServiceImpl) GetMitreAttackData(ctx context.Context, tr model.TimeRange) (*model.MitreAttackData, error) {
	key := fmt.Sprintf("mitre_attack_data_%s", tr)

	var cached *model.MitreAttackData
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
		s.logger.Debug("cache hit for mitre attack data", zap.String("time_range", string(tr)))
		return cached, nil
	}

	if err != nil && !errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		s.logger.Warn("cache access failed, fetching from repository",
			zap.Error(err),
		)
	} else if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		s.logger.Warn("redis circuit breaker is open, bypassing cache")
	}

	s.logger.Debug("cache miss for mitre attack data, fetching from repository", zap.String("time_range", string(tr)))

	var data *model.MitreAttackData
	queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	err = s.opensearchBreaker.Execute(queryCtx, func() error {
		stats, statsErr := s.repo.GetStats(queryCtx, tr)
		if statsErr != nil {
			return statsErr
		}

		matrix, matrixErr := s.repo.GetTacticsMatrix(queryCtx, tr)
		if matrixErr != nil {
			return matrixErr
		}

		topTech, topErr := s.repo.GetTopTechniques(queryCtx, tr)
		if topErr != nil {
			return topErr
		}

		trends, trendsErr := s.repo.GetTechniqueTrends(queryCtx, tr)
		if trendsErr != nil {
			return trendsErr
		}

		details, detailsErr := s.repo.GetTechniqueDetails(queryCtx, tr)
		if detailsErr != nil {
			return detailsErr
		}

		mitigations, mitErr := s.repo.GetMitigations(queryCtx, tr)
		if mitErr != nil {
			return mitErr
		}

		data = &model.MitreAttackData{
			Stats:            *stats,
			TacticsMatrix:    matrix,
			TopTechniques:    topTech,
			TechniqueTrends:  trends,
			TechniqueDetails: details,
			Mitigations:      mitigations,
			LastUpdate:       time.Now().Format("02 Jan 2006, 15:04:05 MST"),
		}

		return nil
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker is open",
				zap.String("cache_key", key),
			)
			return nil, errors.New("service temporarily unavailable, please try again later")
		}

		s.logger.Error("failed to fetch mitre attack data from repository",
			zap.Error(err),
			zap.String("cache_key", key),
		)
		return nil, err
	}

	_ = s.redisBreaker.Execute(ctx, func() error {
		if err := s.cache.Set(ctx, key, data, 30*time.Second); err != nil {
			s.logger.Warn("failed to store data in cache",
				zap.Error(err),
			)
			return err
		}
		s.logger.Debug("successfully cached mitre attack data",
			zap.String("cache_key", key),
			zap.Duration("ttl", 30*time.Second),
		)
		return nil
	})

	return data, nil
}

func (s *MitreAttackServiceImpl) InvalidateCache(ctx context.Context, tr model.TimeRange) error {
	key := fmt.Sprintf("mitre_attack_data_%s", tr)
	s.logger.Info("manually invalidating mitre attack cache", zap.String("cache_key", key))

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

func (s *MitreAttackServiceImpl) GetHealthStatus(ctx context.Context) map[string]interface{} {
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

func (s *MitreAttackServiceImpl) determineOverallStatus(opensearchState, redisState circuitbreaker.State) string {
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

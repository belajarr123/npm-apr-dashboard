package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"backend/internal/threat-intelligence/cache"
	"backend/internal/threat-intelligence/circuitbreaker"
	"backend/internal/threat-intelligence/model"
	"backend/internal/threat-intelligence/repository"
)

type ThreatIntelligenceService interface {
	GetThreatIntelligence(ctx context.Context, tr model.TimeRange) (*model.ThreatIntelligenceData, error)
	InvalidateCache(ctx context.Context, tr model.TimeRange) error
	GetHealthStatus(ctx context.Context) map[string]interface{}
}

type threatIntelligenceService struct {
	repo              repository.ThreatIntelligenceRepository
	cache             *cache.ThreatIntelligenceCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewThreatIntelligenceService(
	repo repository.ThreatIntelligenceRepository,
	cache *cache.ThreatIntelligenceCache,
	logger *zap.Logger,
) ThreatIntelligenceService {
	opensearchBreaker := circuitbreaker.NewCircuitBreaker(
		"opensearch-threat-intel",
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
		"redis-threat-intel",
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

	return &threatIntelligenceService{
		repo:              repo,
		cache:             cache,
		logger:            logger,
		opensearchBreaker: opensearchBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *threatIntelligenceService) GetThreatIntelligence(ctx context.Context, tr model.TimeRange) (*model.ThreatIntelligenceData, error) {
	key := fmt.Sprintf("threat_intel_%s", tr)

	var cached *model.ThreatIntelligenceData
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
		s.logger.Debug("cache hit for threat intelligence data",
			zap.String("time_range", string(tr)),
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

	s.logger.Debug("cache miss for threat intelligence data, fetching from repository",
		zap.String("time_range", string(tr)),
	)

	var data *model.ThreatIntelligenceData
	queryCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	err = s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.fetchThreatIntelligence(queryCtx, tr)
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker is open",
				zap.String("cache_key", key),
			)
			return nil, errors.New("service temporarily unavailable, please try again later")
		}

		s.logger.Error("failed to fetch threat intelligence data from repository",
			zap.Error(err),
			zap.String("cache_key", key),
		)
		return nil, err
	}

	_ = s.redisBreaker.Execute(ctx, func() error {
		if err := s.cache.Set(ctx, key, data, 5*time.Minute); err != nil {
			s.logger.Warn("failed to store data in cache",
				zap.Error(err),
			)
			return err
		}
		s.logger.Debug("successfully cached threat intelligence data",
			zap.String("cache_key", key),
			zap.Duration("ttl", 5*time.Minute),
		)
		return nil
	})

	return data, nil
}

func (s *threatIntelligenceService) fetchThreatIntelligence(ctx context.Context, tr model.TimeRange) (*model.ThreatIntelligenceData, error) {
	statsChan := make(chan *model.IntelStats, 1)
	campaignsChan := make(chan []model.ThreatCampaign, 1)
	trendsChan := make(chan []model.CampaignTrend, 1)
	errChan := make(chan error, 3)

	go func() {
		v, err := s.repo.GetIntelStats(ctx, tr)
		if err != nil {
			errChan <- err
			return
		}
		statsChan <- v
	}()

	go func() {
		v, err := s.repo.GetCampaigns(ctx, tr)
		if err != nil {
			errChan <- err
			return
		}
		campaignsChan <- v
	}()

	go func() {
		v, err := s.repo.GetCampaignTrends(ctx, tr, 5)
		if err != nil {
			errChan <- err
			return
		}
		trendsChan <- v
	}()

	data := &model.ThreatIntelligenceData{LastUpdate: time.Now()}

	for i := 0; i < 3; i++ {
		select {
		case v := <-statsChan:
			data.Stats = *v
		case v := <-campaignsChan:
			data.Campaigns = v
		case v := <-trendsChan:
			data.CampaignTrends = v
		case err := <-errChan:
			return nil, err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	return data, nil
}

func (s *threatIntelligenceService) InvalidateCache(ctx context.Context, tr model.TimeRange) error {
	key := fmt.Sprintf("threat_intel_%s", tr)
	s.logger.Info("manually invalidating threat intelligence cache",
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

func (s *threatIntelligenceService) GetHealthStatus(ctx context.Context) map[string]interface{} {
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

func (s *threatIntelligenceService) determineOverallStatus(opensearchState, redisState circuitbreaker.State) string {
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

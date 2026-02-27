package service

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"backend/internal/event-correlation/cache"
	"backend/internal/event-correlation/circuitbreaker"
	"backend/internal/event-correlation/model"
	"backend/internal/event-correlation/repository"
)

type EventCorrelationService interface {
	GetEventCorrelation(ctx context.Context, severity, status string) (*model.EventCorrelationData, error)
	InvalidateCache(ctx context.Context) error
	GetHealthStatus(ctx context.Context) map[string]interface{}
}

type eventCorrelationService struct {
	repo              repository.EventCorrelationRepository
	cache             *cache.EventCorrelationCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewEventCorrelationService(
	repo repository.EventCorrelationRepository,
	cache *cache.EventCorrelationCache,
	logger *zap.Logger,
) EventCorrelationService {
	opensearchBreaker := circuitbreaker.NewCircuitBreaker(
		"opensearch-event-correlation",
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
		"redis-event-correlation",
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

	return &eventCorrelationService{
		repo:              repo,
		cache:             cache,
		logger:            logger,
		opensearchBreaker: opensearchBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *eventCorrelationService) GetEventCorrelation(ctx context.Context, severity, status string) (*model.EventCorrelationData, error) {
	cacheKey := s.generateCacheKey(severity, status)

	var cached *model.EventCorrelationData
	var cacheHit bool

	err := s.redisBreaker.Execute(ctx, func() error {
		var ok bool
		cached, ok = s.cache.Get(ctx, cacheKey)
		cacheHit = ok
		if !ok {
			return nil
		}
		return nil
	})

	if err == nil && cacheHit {
		s.logger.Debug("cache hit for event correlation data",
			zap.String("cache_key", cacheKey),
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

	s.logger.Debug("cache miss for event correlation data, fetching from repository",
		zap.String("cache_key", cacheKey),
	)

	var data *model.EventCorrelationData
	queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	err = s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.fetchEventCorrelationData(queryCtx, severity, status)
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker is open",
				zap.String("cache_key", cacheKey),
			)
			return nil, errors.New("service temporarily unavailable, please try again later")
		}

		s.logger.Error("failed to fetch event correlation data from repository",
			zap.Error(err),
			zap.String("cache_key", cacheKey),
		)
		return nil, err
	}

	_ = s.redisBreaker.Execute(ctx, func() error {
		if err := s.cache.Set(ctx, cacheKey, data, 30*time.Second); err != nil {
			s.logger.Warn("failed to store data in cache",
				zap.Error(err),
			)
			return err
		}
		s.logger.Debug("successfully cached event correlation data",
			zap.String("cache_key", cacheKey),
			zap.Duration("ttl", 30*time.Second),
		)
		return nil
	})

	return data, nil
}

func (s *eventCorrelationService) fetchEventCorrelationData(ctx context.Context, severity, status string) (*model.EventCorrelationData, error) {
	statsChan := make(chan *model.CorrelationStats, 1)
	timelineChan := make(chan []model.CorrelationTimelinePoint, 1)
	incidentsChan := make(chan []model.CorrelatedIncident, 1)
	rulesChan := make(chan []model.CorrelationRule, 1)
	patternsChan := make(chan []model.AttackPattern, 1)
	severityChan := make(chan []model.SeverityBreakdown, 1)
	confidenceChan := make(chan []model.ConfidenceDistribution, 1)
	errChan := make(chan error, 7)

	go func() {
		stats, err := s.repo.GetCorrelationStats(ctx)
		if err != nil {
			errChan <- err
			return
		}
		statsChan <- stats
	}()

	go func() {
		timeline, err := s.repo.GetCorrelationTimeline(ctx, 7)
		if err != nil {
			errChan <- err
			return
		}
		timelineChan <- timeline
	}()

	go func() {
		incidents, err := s.repo.GetCorrelatedIncidents(ctx, 20, severity, status)
		if err != nil {
			errChan <- err
			return
		}
		incidentsChan <- incidents
	}()

	go func() {
		rules, err := s.repo.GetTopCorrelationRules(ctx, 5)
		if err != nil {
			errChan <- err
			return
		}
		rulesChan <- rules
	}()

	go func() {
		patterns, err := s.repo.GetAttackPatterns(ctx, 8)
		if err != nil {
			errChan <- err
			return
		}
		patternsChan <- patterns
	}()

	go func() {
		severity, err := s.repo.GetSeverityBreakdown(ctx)
		if err != nil {
			errChan <- err
			return
		}
		severityChan <- severity
	}()

	go func() {
		confidence, err := s.repo.GetConfidenceDistribution(ctx)
		if err != nil {
			errChan <- err
			return
		}
		confidenceChan <- confidence
	}()

	data := &model.EventCorrelationData{}
	for i := 0; i < 7; i++ {
		select {
		case stats := <-statsChan:
			data.Stats = *stats
		case timeline := <-timelineChan:
			data.Timeline = timeline
		case incidents := <-incidentsChan:
			data.Incidents = incidents
		case rules := <-rulesChan:
			data.TopRules = rules
		case patterns := <-patternsChan:
			data.AttackPatterns = patterns
		case severity := <-severityChan:
			data.SeverityBreakdown = severity
		case confidence := <-confidenceChan:
			data.ConfidenceDistribution = confidence
		case err := <-errChan:
			s.logger.Error("failed to fetch component data",
				zap.Error(err),
			)
			return nil, err
		}
	}

	return data, nil
}

func (s *eventCorrelationService) generateCacheKey(severity, status string) string {
	return "event_correlation:" + severity + ":" + status
}

func (s *eventCorrelationService) InvalidateCache(ctx context.Context) error {
	s.logger.Info("manually invalidating event correlation cache")

	err := s.redisBreaker.Execute(ctx, func() error {
		keys := []string{
			"event_correlation:all:all",
			"event_correlation:critical:all",
			"event_correlation:high:all",
			"event_correlation:medium:all",
			"event_correlation:all:active",
			"event_correlation:all:investigating",
			"event_correlation:all:resolved",
		}

		for _, key := range keys {
			if err := s.cache.Delete(ctx, key); err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			return errors.New("cache service unavailable")
		}
		return err
	}

	return nil
}

func (s *eventCorrelationService) GetHealthStatus(ctx context.Context) map[string]interface{} {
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

func (s *eventCorrelationService) determineOverallStatus(opensearchState, redisState circuitbreaker.State) string {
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

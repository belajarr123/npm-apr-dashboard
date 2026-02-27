package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"backend/internal/threat-timeline/cache"
	"backend/internal/threat-timeline/circuitbreaker"
	"backend/internal/threat-timeline/model"
	"backend/internal/threat-timeline/repository"
)

type ThreatTimelineService interface {
	GetThreatTimeline(ctx context.Context, tr model.TimeRange) (*model.ThreatTimelineData, error)
	InvalidateCache(ctx context.Context, tr model.TimeRange) error
	GetHealthStatus(ctx context.Context) map[string]interface{}
}

type threatTimelineService struct {
	repo              repository.ThreatTimelineRepository
	cache             *cache.ThreatTimelineCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewThreatTimelineService(
	repo repository.ThreatTimelineRepository,
	cache *cache.ThreatTimelineCache,
	logger *zap.Logger,
) ThreatTimelineService {
	opensearchBreaker := circuitbreaker.NewCircuitBreaker(
		"opensearch",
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
		"redis",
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

	return &threatTimelineService{
		repo:              repo,
		cache:             cache,
		logger:            logger,
		opensearchBreaker: opensearchBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *threatTimelineService) GetThreatTimeline(ctx context.Context, tr model.TimeRange) (*model.ThreatTimelineData, error) {
	key := fmt.Sprintf("threat_timeline_%s", tr.String())

	var cached *model.ThreatTimelineData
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
		s.logger.Debug("cache hit for threat timeline data")
		return cached, nil
	}

	if err != nil && !errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		s.logger.Warn("cache access failed, fetching from repository",
			zap.Error(err),
		)
	} else if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		s.logger.Warn("redis circuit breaker is open, bypassing cache")
	}

	s.logger.Debug("cache miss for threat timeline data, fetching from repository")

	var data *model.ThreatTimelineData
	queryCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	err = s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.fetchFromRepository(queryCtx, tr)
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker is open",
				zap.String("cache_key", key),
			)
			return nil, errors.New("service temporarily unavailable, please try again later")
		}

		s.logger.Error("failed to fetch threat timeline data from repository",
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
		s.logger.Debug("successfully cached threat timeline data",
			zap.String("cache_key", key),
			zap.Duration("ttl", 30*time.Second),
		)
		return nil
	})

	return data, nil
}

func (s *threatTimelineService) fetchFromRepository(ctx context.Context, tr model.TimeRange) (*model.ThreatTimelineData, error) {
	statsChan := make(chan *model.TimelineStats, 1)
	mainChan := make(chan []model.TimelinePoint, 1)
	criticalChan := make(chan []model.TimelinePoint, 1)
	highChan := make(chan []model.TimelinePoint, 1)
	heatmapChan := make(chan []model.HeatmapRow, 1)
	trendsChan := make(chan []model.ThreatTypeTrend, 1)
	geoChan := make(chan []model.GeoTrend, 1)
	keyEventsChan := make(chan []model.KeyEvent, 1)
	errChan := make(chan error, 8)

	go func() {
		v, err := s.repo.GetTimelineStats(ctx, tr)
		if err != nil {
			errChan <- err
			return
		}
		statsChan <- v
	}()

	go func() {
		v, err := s.repo.GetMainTimeline(ctx, tr)
		if err != nil {
			errChan <- err
			return
		}
		mainChan <- v
	}()

	go func() {
		v, err := s.repo.GetSeverityTimeline(ctx, tr, "critical")
		if err != nil {
			errChan <- err
			return
		}
		criticalChan <- v
	}()

	go func() {
		v, err := s.repo.GetSeverityTimeline(ctx, tr, "high")
		if err != nil {
			errChan <- err
			return
		}
		highChan <- v
	}()

	go func() {
		v, err := s.repo.GetHeatmap(ctx)
		if err != nil {
			errChan <- err
			return
		}
		heatmapChan <- v
	}()

	go func() {
		v, err := s.repo.GetThreatTypeTrends(ctx, tr, 5)
		if err != nil {
			errChan <- err
			return
		}
		trendsChan <- v
	}()

	go func() {
		v, err := s.repo.GetGeoTrends(ctx, tr, 4)
		if err != nil {
			errChan <- err
			return
		}
		geoChan <- v
	}()

	go func() {
		v, err := s.repo.GetKeyEvents(ctx, tr)
		if err != nil {
			errChan <- err
			return
		}
		keyEventsChan <- v
	}()

	data := &model.ThreatTimelineData{LastUpdate: time.Now()}

	for i := 0; i < 8; i++ {
		select {
		case v := <-statsChan:
			data.Stats = *v
		case v := <-mainChan:
			data.MainTimeline = v
		case v := <-criticalChan:
			data.CriticalTimeline = v
		case v := <-highChan:
			data.HighTimeline = v
		case v := <-heatmapChan:
			data.Heatmap = v
		case v := <-trendsChan:
			data.ThreatTypeTrends = v
		case v := <-geoChan:
			data.GeoTrends = v
		case v := <-keyEventsChan:
			data.KeyEvents = v
		case err := <-errChan:
			return nil, err
		}
	}

	return data, nil
}

func (s *threatTimelineService) InvalidateCache(ctx context.Context, tr model.TimeRange) error {
	key := fmt.Sprintf("threat_timeline_%s", tr.String())
	s.logger.Info("manually invalidating threat timeline cache", zap.String("cache_key", key))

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

func (s *threatTimelineService) GetHealthStatus(ctx context.Context) map[string]interface{} {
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

func (s *threatTimelineService) determineOverallStatus(opensearchState, redisState circuitbreaker.State) string {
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
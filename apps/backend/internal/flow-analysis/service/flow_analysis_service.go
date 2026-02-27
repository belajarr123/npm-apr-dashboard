package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
	"backend/internal/flow-analysis/cache"
	"backend/internal/flow-analysis/circuitbreaker"
	"backend/internal/flow-analysis/model"
	"backend/internal/flow-analysis/repository"
)

type FlowAnalysisService struct {
	repo               repository.FlowAnalysisRepository
	cache              *cache.FlowAnalysisCache
	opensearchCB       *circuitbreaker.CircuitBreaker
	redisCB            *circuitbreaker.CircuitBreaker
	logger             *zap.Logger
}

func NewFlowAnalysisService(
	repo repository.FlowAnalysisRepository,
	cache *cache.FlowAnalysisCache,
	logger *zap.Logger,
) *FlowAnalysisService {
	opensearchConfig := circuitbreaker.Config{
		MaxRequests: 1,
		Interval:    60 * time.Second,
		Timeout:     60 * time.Second,
		ReadyToTrip: func(counts circuitbreaker.Counts) bool {
			return counts.ConsecutiveFailures > 5
		},
	}

	redisConfig := circuitbreaker.Config{
		MaxRequests: 1,
		Interval:    30 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts circuitbreaker.Counts) bool {
			return counts.ConsecutiveFailures > 3
		},
	}

	return &FlowAnalysisService{
		repo:         repo,
		cache:        cache,
		opensearchCB: circuitbreaker.NewCircuitBreaker("opensearch-flow", opensearchConfig, logger),
		redisCB:      circuitbreaker.NewCircuitBreaker("redis-flow", redisConfig, logger),
		logger:       logger,
	}
}

func (s *FlowAnalysisService) GetFlowAnalysis(ctx context.Context, timeRange model.TimeRange) (*model.FlowAnalysisData, error) {
	// Try cache first with circuit breaker
	var cachedData *model.FlowAnalysisData
	err := s.redisCB.Execute(ctx, func() error {
		var cacheErr error
		cachedData, cacheErr = s.cache.Get(ctx, timeRange)
		return cacheErr
	})

	if err == nil && cachedData != nil {
		s.logger.Info("Flow analysis data retrieved from cache", zap.String("timeRange", string(timeRange)))
		return cachedData, nil
	}

	if err != nil && err != circuitbreaker.ErrCircuitOpen {
		s.logger.Warn("Cache error (non-fatal)", zap.Error(err))
	}

	// Fetch from OpenSearch with circuit breaker
	var data *model.FlowAnalysisData
	err = s.opensearchCB.Execute(ctx, func() error {
		var fetchErr error
		data, fetchErr = s.fetchFlowAnalysisData(ctx, timeRange)
		return fetchErr
	})

	if err != nil {
		if err == circuitbreaker.ErrCircuitOpen {
			s.logger.Error("OpenSearch circuit breaker is open", zap.String("timeRange", string(timeRange)))
			return nil, fmt.Errorf("service temporarily unavailable")
		}
		s.logger.Error("Failed to fetch flow analysis data", zap.Error(err), zap.String("timeRange", string(timeRange)))
		return nil, err
	}

	// Cache the result (best effort)
	_ = s.redisCB.Execute(ctx, func() error {
		return s.cache.Set(ctx, timeRange, data)
	})

	return data, nil
}

func (s *FlowAnalysisService) fetchFlowAnalysisData(ctx context.Context, timeRange model.TimeRange) (*model.FlowAnalysisData, error) {
	// Create channels for concurrent queries
	type result struct {
		stats                *model.FlowStats
		timeline             []model.FlowTimelinePoint
		activeFlows          []model.ActiveFlow
		sizeDistribution     []model.FlowDistribution
		durationDistribution []model.FlowDistribution
		topSources           []model.TopSource
		topDestPorts         []model.TopDestPort
		patterns             []model.FlowPattern
		directionDistribution []model.FlowDirection
		statsSummary         []model.FlowStatsSummary
		err                  error
	}

	resChan := make(chan result, 10)
	var wg sync.WaitGroup

	// Stats
	wg.Add(1)
	go func() {
		defer wg.Done()
		stats, err := s.repo.GetStats(ctx, timeRange)
		resChan <- result{stats: stats, err: err}
	}()

	// Timeline
	wg.Add(1)
	go func() {
		defer wg.Done()
		timeline, err := s.repo.GetTimeline(ctx, timeRange)
		resChan <- result{timeline: timeline, err: err}
	}()

	// Active Flows
	wg.Add(1)
	go func() {
		defer wg.Done()
		activeFlows, err := s.repo.GetActiveFlows(ctx, 10, "")
		resChan <- result{activeFlows: activeFlows, err: err}
	}()

	// Size Distribution
	wg.Add(1)
	go func() {
		defer wg.Done()
		sizeDist, err := s.repo.GetSizeDistribution(ctx, timeRange)
		resChan <- result{sizeDistribution: sizeDist, err: err}
	}()

	// Duration Distribution
	wg.Add(1)
	go func() {
		defer wg.Done()
		durationDist, err := s.repo.GetDurationDistribution(ctx, timeRange)
		resChan <- result{durationDistribution: durationDist, err: err}
	}()

	// Top Sources
	wg.Add(1)
	go func() {
		defer wg.Done()
		topSources, err := s.repo.GetTopSources(ctx, timeRange, 10)
		resChan <- result{topSources: topSources, err: err}
	}()

	// Top Dest Ports
	wg.Add(1)
	go func() {
		defer wg.Done()
		topPorts, err := s.repo.GetTopDestPorts(ctx, timeRange, 10)
		resChan <- result{topDestPorts: topPorts, err: err}
	}()

	// Patterns
	wg.Add(1)
	go func() {
		defer wg.Done()
		patterns, err := s.repo.GetFlowPatterns(ctx, timeRange)
		resChan <- result{patterns: patterns, err: err}
	}()

	// Direction Distribution
	wg.Add(1)
	go func() {
		defer wg.Done()
		directions, err := s.repo.GetDirectionDistribution(ctx, timeRange)
		resChan <- result{directionDistribution: directions, err: err}
	}()

	// Stats Summary
	wg.Add(1)
	go func() {
		defer wg.Done()
		summary, err := s.repo.GetStatsSummary(ctx)
		resChan <- result{statsSummary: summary, err: err}
	}()

	// Wait for all goroutines
	go func() {
		wg.Wait()
		close(resChan)
	}()

	// Collect results
	data := &model.FlowAnalysisData{}
	for res := range resChan {
		if res.err != nil {
			s.logger.Error("Error fetching flow analysis component", zap.Error(res.err))
			// Continue collecting other results
		}
		if res.stats != nil {
			data.Stats = *res.stats
		}
		if res.timeline != nil {
			data.Timeline = res.timeline
		}
		if res.activeFlows != nil {
			data.ActiveFlows = res.activeFlows
		}
		if res.sizeDistribution != nil {
			data.SizeDistribution = res.sizeDistribution
		}
		if res.durationDistribution != nil {
			data.DurationDistribution = res.durationDistribution
		}
		if res.topSources != nil {
			data.TopSources = res.topSources
		}
		if res.topDestPorts != nil {
			data.TopDestPorts = res.topDestPorts
		}
		if res.patterns != nil {
			data.Patterns = res.patterns
		}
		if res.directionDistribution != nil {
			data.DirectionDistribution = res.directionDistribution
		}
		if res.statsSummary != nil {
			data.StatsSummary = res.statsSummary
		}
	}

	data.LastUpdate = time.Now().Format(time.RFC3339)

	return data, nil
}

func (s *FlowAnalysisService) InvalidateCache(ctx context.Context, timeRange model.TimeRange) error {
	return s.cache.Invalidate(ctx, timeRange)
}

func (s *FlowAnalysisService) InvalidateAllCache(ctx context.Context) error {
	return s.cache.InvalidateAll(ctx)
}

func (s *FlowAnalysisService) GetHealthStatus() map[string]interface{} {
	return map[string]interface{}{
		"opensearch_circuit": map[string]interface{}{
			"state": s.opensearchCB.GetState().String(),
		},
		"redis_circuit": map[string]interface{}{
			"state": s.redisCB.GetState().String(),
		},
	}
}
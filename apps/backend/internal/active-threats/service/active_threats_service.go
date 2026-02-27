package service

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"backend/internal/active-threats/cache"
	"backend/internal/active-threats/circuitbreaker"
	"backend/internal/active-threats/model"
	"backend/internal/active-threats/repository"
)

type ActiveThreatsService interface {
	GetActiveThreats(ctx context.Context, filters model.ThreatFilters) (*model.ActiveThreatsData, error)
	InvalidateCache(ctx context.Context) error
	GetHealthStatus(ctx context.Context) map[string]interface{}
}

type activeThreatsService struct {
	repo              repository.ActiveThreatsRepository
	cache             *cache.ActiveThreatsCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewActiveThreatsService(
	repo repository.ActiveThreatsRepository,
	cache *cache.ActiveThreatsCache,
	logger *zap.Logger,
) ActiveThreatsService {
	// Setup circuit breaker untuk OpenSearch
	opensearchBreaker := circuitbreaker.NewCircuitBreaker(
		"opensearch-active-threats",
		circuitbreaker.Config{
			MaxRequests: 2,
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
		"redis-active-threats",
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

	return &activeThreatsService{
		repo:              repo,
		cache:             cache,
		logger:            logger,
		opensearchBreaker: opensearchBreaker,
		redisBreaker:      redisBreaker,
	}
}

func (s *activeThreatsService) GetActiveThreats(ctx context.Context, filters model.ThreatFilters) (*model.ActiveThreatsData, error) {
	// Generate cache key berdasarkan filter
	cacheKey := s.generateCacheKey(filters)

	// Try cache first (dengan circuit breaker protection)
	var cached *model.ActiveThreatsData
	var cacheHit bool

	err := s.redisBreaker.Execute(ctx, func() error {
		var ok bool
		cached, ok = s.cache.Get(ctx, cacheKey)
		cacheHit = ok
		if !ok {
			// Cache miss bukan error
			return nil
		}
		return nil
	})

	// Jika ada data di cache, return
	if err == nil && cacheHit {
		s.logger.Debug("cache hit for active threats data",
			zap.String("cache_key", cacheKey),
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

	s.logger.Debug("cache miss for active threats data, fetching from repository",
		zap.String("cache_key", cacheKey),
	)

	// Fetch from repository dengan circuit breaker protection
	var data *model.ActiveThreatsData
	queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second) // Longer timeout karena multiple queries
	defer cancel()

	err = s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.fetchActiveThreatsData(queryCtx, filters)
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker is open",
				zap.String("cache_key", cacheKey),
			)
			return nil, errors.New("service temporarily unavailable, please try again later")
		}
		
		s.logger.Error("failed to fetch active threats data from repository",
			zap.Error(err),
			zap.String("cache_key", cacheKey),
		)
		return nil, err
	}

	// Try to cache the result (best effort, don't fail if cache is down)
	_ = s.redisBreaker.Execute(ctx, func() error {
		if err := s.cache.Set(ctx, cacheKey, data, 30*time.Second); err != nil {
			s.logger.Warn("failed to store data in cache",
				zap.Error(err),
			)
			return err
		}
		s.logger.Debug("successfully cached active threats data",
			zap.String("cache_key", cacheKey),
			zap.Duration("ttl", 30*time.Second),
		)
		return nil
	})

	return data, nil
}

// fetchActiveThreatsData mengambil data dari repository menggunakan concurrent queries
func (s *activeThreatsService) fetchActiveThreatsData(ctx context.Context, filters model.ThreatFilters) (*model.ActiveThreatsData, error) {
	type result struct {
		stats          *model.ThreatStats
		feed           []model.ThreatFeedEntry
		actors         []model.ThreatActor
		vectors        []model.AttackVector
		threatTypes    []model.ThreatTypeDistribution
		sourceTimeline []model.SourceTimelinePoint
		severityDist   []model.SeverityDistribution
		err            error
		tag            string
	}

	ch := make(chan result, 7)

	// 1. Stats
	go func() {
		v, err := s.repo.GetThreatStats(ctx)
		ch <- result{stats: v, err: err, tag: "stats"}
	}()

	// 2. Threat feed (limited to 50 rows; frontend paginates client-side)
	go func() {
		v, err := s.repo.GetThreatFeed(ctx, filters, 50)
		ch <- result{feed: v, err: err, tag: "feed"}
	}()

	// 3. Threat actors
	go func() {
		v, err := s.repo.GetTopThreatActors(ctx, 5)
		ch <- result{actors: v, err: err, tag: "actors"}
	}()

	// 4. Attack vectors
	go func() {
		v, err := s.repo.GetAttackVectors(ctx)
		ch <- result{vectors: v, err: err, tag: "vectors"}
	}()

	// 5. Threat-type distribution (doughnut chart)
	go func() {
		v, err := s.repo.GetThreatTypeDistribution(ctx)
		ch <- result{threatTypes: v, err: err, tag: "threatTypes"}
	}()

	// 6. Source timeline (Zeek vs Suricata, last 24 h)
	go func() {
		v, err := s.repo.GetSourceTimeline(ctx, 24)
		ch <- result{sourceTimeline: v, err: err, tag: "sourceTimeline"}
	}()

	// 7. Severity distribution (doughnut chart)
	go func() {
		v, err := s.repo.GetSeverityDistribution(ctx)
		ch <- result{severityDist: v, err: err, tag: "severityDist"}
	}()

	// Collect results
	data := &model.ActiveThreatsData{LastUpdate: time.Now()}
	for i := 0; i < 7; i++ {
		r := <-ch
		if r.err != nil {
			s.logger.Error("failed to fetch component data",
				zap.String("component", r.tag),
				zap.Error(r.err),
			)
			return nil, r.err
		}
		switch r.tag {
		case "stats":
			data.Stats = *r.stats
		case "feed":
			data.ThreatFeed = r.feed
		case "actors":
			data.ThreatActors = r.actors
		case "vectors":
			data.AttackVectors = r.vectors
		case "threatTypes":
			data.ThreatTypes = r.threatTypes
		case "sourceTimeline":
			data.SourceTimeline = r.sourceTimeline
		case "severityDist":
			data.SeverityDist = r.severityDist
		}
	}

	return data, nil
}

// generateCacheKey membuat cache key berdasarkan filters
func (s *activeThreatsService) generateCacheKey(filters model.ThreatFilters) string {
	return "active_threats:" + filters.Severity
}

// InvalidateCache menghapus cache secara manual
func (s *activeThreatsService) InvalidateCache(ctx context.Context) error {
	s.logger.Info("manually invalidating active threats cache")
	
	err := s.redisBreaker.Execute(ctx, func() error {
		// Invalidate all active threats cache keys
		return s.cache.InvalidatePattern(ctx, "active_threats:*")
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
func (s *activeThreatsService) GetHealthStatus(ctx context.Context) map[string]interface{} {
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
func (s *activeThreatsService) determineOverallStatus(opensearchState, redisState circuitbreaker.State) string {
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

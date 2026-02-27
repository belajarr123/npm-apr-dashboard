package service

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"backend/internal/overview/circuitbreaker"
	"backend/internal/records/cache"
	"backend/internal/records/model"
	"backend/internal/records/repository"
)

type RecordsService struct {
	repo              repository.RecordsRepository
	cache             *cache.RecordsCache
	logger            *zap.Logger
	opensearchBreaker *circuitbreaker.CircuitBreaker
	redisBreaker      *circuitbreaker.CircuitBreaker
}

func NewRecordsService(
	repo repository.RecordsRepository,
	cache *cache.RecordsCache,
	logger *zap.Logger,
) *RecordsService {
	opensearchBreaker := circuitbreaker.NewCircuitBreaker(
		"opensearch-records",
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
		"redis-records",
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
		logger.Warn("records circuit breaker state changed",
			zap.String("breaker", name),
			zap.String("from", from.String()),
			zap.String("to", to.String()),
		)
	})

	return &RecordsService{
		repo:              repo,
		cache:             cache,
		logger:            logger,
		opensearchBreaker: opensearchBreaker,
		redisBreaker:      redisBreaker,
	}
}

// GetRecords fetches records dengan cache-aside pattern + circuit breaker
func (s *RecordsService) GetRecords(ctx context.Context, req model.RecordsRequest) (*model.RecordsResponse, error) {
	// Try cache first
	var cached *model.RecordsResponse
	var cacheHit bool

	_ = s.redisBreaker.Execute(ctx, func() error {
		var ok bool
		cached, ok = s.cache.Get(ctx, req)
		cacheHit = ok
		return nil
	})

	if cacheHit && cached != nil {
		s.logger.Debug("records cache hit",
			zap.Int("page", req.Page),
			zap.Int64("cached_total", cached.Total),
		)
		return cached, nil
	}

	// Fetch from OpenSearch
	queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	var data *model.RecordsResponse
	err := s.opensearchBreaker.Execute(queryCtx, func() error {
		var fetchErr error
		data, fetchErr = s.repo.GetRecords(queryCtx, req)
		return fetchErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			s.logger.Error("opensearch circuit breaker open for records")
			return nil, errors.New("service temporarily unavailable, please try again later")
		}
		s.logger.Error("failed to fetch records", zap.Error(err))
		return nil, err
	}

	// Cache result (best effort)
	_ = s.redisBreaker.Execute(ctx, func() error {
		return s.cache.Set(ctx, req, data)
	})

	s.logger.Info("records fetched",
		zap.Int64("total", data.Total),
		zap.Int("page", data.Page),
		zap.Int("took_ms", data.Took),
	)

	return data, nil
}

// GetAvailableFields mengembalikan semua field yang bisa digunakan di filter / kolom
func (s *RecordsService) GetAvailableFields() []model.AvailableField {
	return model.AllAvailableFields
}

// GetHealthStatus mengecek status service
func (s *RecordsService) GetHealthStatus(ctx context.Context) map[string]interface{} {
	osState := s.opensearchBreaker.GetState()
	osCounts := s.opensearchBreaker.GetCounts()
	redisState := s.redisBreaker.GetState()
	redisCounts := s.redisBreaker.GetCounts()

	overall := "healthy"
	if osState == circuitbreaker.StateOpen {
		overall = "critical"
	} else if osState == circuitbreaker.StateHalfOpen || redisState == circuitbreaker.StateOpen {
		overall = "degraded"
	}

	return map[string]interface{}{
		"status": overall,
		"components": map[string]interface{}{
			"opensearch": map[string]interface{}{
				"state":    osState.String(),
				"requests": osCounts.Requests,
				"failures": osCounts.TotalFailures,
			},
			"redis": map[string]interface{}{
				"state":    redisState.String(),
				"requests": redisCounts.Requests,
				"failures": redisCounts.TotalFailures,
			},
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}
}

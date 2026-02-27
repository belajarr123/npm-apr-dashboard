package service

import (
	"context"
	"fmt"

	"backend/internal/error-rate/cache"
	"backend/internal/error-rate/circuitbreaker"
	"backend/internal/error-rate/model"
	"backend/internal/error-rate/repository"

	"go.uber.org/zap"
)

type ErrorRateService interface {
	GetErrorRate(ctx context.Context, timeRange model.TimeRange) (*model.ErrorRateData, error)
}

type errorRateServiceImpl struct {
	repo           repository.ErrorRateRepository
	cache          cache.ErrorRateCache
	circuitBreaker *circuitbreaker.CircuitBreaker
	logger         *zap.Logger
}

func NewErrorRateService(
	repo repository.ErrorRateRepository,
	cache cache.ErrorRateCache,
	circuitBreaker *circuitbreaker.CircuitBreaker,
	logger *zap.Logger,
) ErrorRateService {
	return &errorRateServiceImpl{
		repo:           repo,
		cache:          cache,
		circuitBreaker: circuitBreaker,
		logger:         logger,
	}
}

func (s *errorRateServiceImpl) GetErrorRate(ctx context.Context, timeRange model.TimeRange) (*model.ErrorRateData, error) {
	// Try to get from cache first
	cachedData, err := s.cache.GetErrorRateData(ctx, timeRange)
	if err != nil {
		s.logger.Warn("cache get error", zap.Error(err))
	}
	if cachedData != nil {
		s.logger.Debug("returning cached error rate data", zap.String("timeRange", string(timeRange)))
		return cachedData, nil
	}

	// Fetch from repository with circuit breaker
	result, err := s.circuitBreaker.Execute(func() (interface{}, error) {
		return s.fetchErrorRateData(ctx, timeRange)
	})

	if err != nil {
		s.logger.Error("failed to fetch error rate data",
			zap.Error(err),
			zap.String("timeRange", string(timeRange)),
			zap.String("circuit_state", s.circuitBreaker.State().String()))
		
		// Return error with circuit breaker info
		if err == circuitbreaker.ErrCircuitOpen {
			return nil, fmt.Errorf("service temporarily unavailable: %w", err)
		}
		return nil, err
	}

	data := result.(*model.ErrorRateData)

	// Cache the result
	if err := s.cache.SetErrorRateData(ctx, timeRange, data); err != nil {
		s.logger.Warn("failed to cache error rate data", zap.Error(err))
	}

	return data, nil
}

func (s *errorRateServiceImpl) fetchErrorRateData(ctx context.Context, timeRange model.TimeRange) (*model.ErrorRateData, error) {
	s.logger.Info("fetching error rate data from repository", zap.String("timeRange", string(timeRange)))

	// Fetch all data in parallel using goroutines
	type result struct {
		stats              *model.ErrorRateStats
		timeline           []model.ErrorRatePoint
		errorsByStatus     []model.ErrorStatusDistribution
		errorsByType       []model.ErrorTypeDistribution
		recentErrors       []model.RecentError
		endpointErrorRates []model.EndpointErrorRate
		topErrorMessages   []model.TopErrorMessage
		alerts             []model.ErrorAlert
		err                error
	}

	resultChan := make(chan result, 1)

	go func() {
		var r result

		// Fetch stats
		stats, err := s.repo.GetStats(ctx, timeRange)
		if err != nil {
			r.err = fmt.Errorf("failed to get stats: %w", err)
			resultChan <- r
			return
		}
		r.stats = stats

		// Fetch timeline
		timeline, err := s.repo.GetTimeline(ctx, timeRange)
		if err != nil {
			r.err = fmt.Errorf("failed to get timeline: %w", err)
			resultChan <- r
			return
		}
		r.timeline = timeline

		// Fetch errors by status
		errorsByStatus, err := s.repo.GetErrorsByStatus(ctx, timeRange)
		if err != nil {
			r.err = fmt.Errorf("failed to get errors by status: %w", err)
			resultChan <- r
			return
		}
		r.errorsByStatus = errorsByStatus

		// Fetch errors by type
		errorsByType, err := s.repo.GetErrorsByType(ctx, timeRange)
		if err != nil {
			r.err = fmt.Errorf("failed to get errors by type: %w", err)
			resultChan <- r
			return
		}
		r.errorsByType = errorsByType

		// Fetch recent errors
		recentErrors, err := s.repo.GetRecentErrors(ctx, timeRange, 10)
		if err != nil {
			r.err = fmt.Errorf("failed to get recent errors: %w", err)
			resultChan <- r
			return
		}
		r.recentErrors = recentErrors

		// Fetch endpoint error rates
		endpointErrorRates, err := s.repo.GetEndpointErrorRates(ctx, timeRange)
		if err != nil {
			r.err = fmt.Errorf("failed to get endpoint error rates: %w", err)
			resultChan <- r
			return
		}
		r.endpointErrorRates = endpointErrorRates

		// Fetch top error messages
		topErrorMessages, err := s.repo.GetTopErrorMessages(ctx, timeRange)
		if err != nil {
			r.err = fmt.Errorf("failed to get top error messages: %w", err)
			resultChan <- r
			return
		}
		r.topErrorMessages = topErrorMessages

		// Fetch alerts
		alerts, err := s.repo.GetAlerts(ctx, timeRange)
		if err != nil {
			r.err = fmt.Errorf("failed to get alerts: %w", err)
			resultChan <- r
			return
		}
		r.alerts = alerts

		resultChan <- r
	}()

	r := <-resultChan
	if r.err != nil {
		return nil, r.err
	}

	// Ensure all arrays are initialized (never nil)
	if r.timeline == nil {
		r.timeline = []model.ErrorRatePoint{}
	}
	if r.errorsByStatus == nil {
		r.errorsByStatus = []model.ErrorStatusDistribution{}
	}
	if r.errorsByType == nil {
		r.errorsByType = []model.ErrorTypeDistribution{}
	}
	if r.recentErrors == nil {
		r.recentErrors = []model.RecentError{}
	}
	if r.endpointErrorRates == nil {
		r.endpointErrorRates = []model.EndpointErrorRate{}
	}
	if r.topErrorMessages == nil {
		r.topErrorMessages = []model.TopErrorMessage{}
	}
	if r.alerts == nil {
		r.alerts = []model.ErrorAlert{}
	}

	return &model.ErrorRateData{
		Stats:              *r.stats,
		Timeline:           r.timeline,
		ErrorsByStatus:     r.errorsByStatus,
		ErrorsByType:       r.errorsByType,
		RecentErrors:       r.recentErrors,
		EndpointErrorRates: r.endpointErrorRates,
		TopErrorMessages:   r.topErrorMessages,
		Alerts:             r.alerts,
	}, nil
}
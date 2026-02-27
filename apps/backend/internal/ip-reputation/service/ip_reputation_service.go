package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	"backend/internal/ip-reputation/cache"
	"backend/internal/ip-reputation/circuitbreaker"
	"backend/internal/ip-reputation/model"
	"backend/internal/ip-reputation/repository"
)

type IPReputationService interface {
	GetIPReputation(ctx context.Context, filters model.IPReputationFilters) (*model.IPReputationData, error)
	GetHealthStatus(ctx context.Context) map[string]interface{}
	InvalidateCache(ctx context.Context) error
}

type ipReputationService struct {
	repo   repository.IPReputationRepository
	cache  cache.IPReputationCache
	cb     *circuitbreaker.CircuitBreaker
	logger *zap.Logger
}

func NewIPReputationService(
	repo repository.IPReputationRepository,
	cache cache.IPReputationCache,
	cb *circuitbreaker.CircuitBreaker,
	logger *zap.Logger,
) IPReputationService {
	return &ipReputationService{
		repo:   repo,
		cache:  cache,
		cb:     cb,
		logger: logger,
	}
}

func (s *ipReputationService) GetIPReputation(ctx context.Context, filters model.IPReputationFilters) (*model.IPReputationData, error) {
	if cachedData, err := s.cache.Get(ctx, filters); err == nil && cachedData != nil {
		s.logger.Debug("cache hit for IP reputation data")
		return cachedData, nil
	}

	result, err := s.cb.Execute(func() (interface{}, error) {
		return s.fetchIPReputationData(ctx, filters)
	})

	if err != nil {
		s.logger.Error("failed to get IP reputation data", zap.Error(err))
		return nil, err
	}

	data := result.(*model.IPReputationData)

	if err := s.cache.Set(ctx, filters, data); err != nil {
		s.logger.Warn("failed to cache IP reputation data", zap.Error(err))
	}

	return data, nil
}

func (s *ipReputationService) fetchIPReputationData(ctx context.Context, filters model.IPReputationFilters) (*model.IPReputationData, error) {
	type result struct {
		stats            *model.ReputationStats
		topMaliciousIPs  []model.IPReputation
		recentActivity   []model.ActivityEntry
		threatsByCategory []model.ThreatDistribution
		geoDistribution  []model.GeoLocation
		reputationTrend  []model.TrendPoint
		blocklists       []model.BlocklistEntry
		err              error
	}

	resultChan := make(chan result, 1)

	go func() {
		var r result

		stats, err := s.repo.GetReputationStats(ctx)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.stats = stats

		topIPs, err := s.repo.GetTopMaliciousIPs(ctx, filters, 10)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.topMaliciousIPs = topIPs

		activity, err := s.repo.GetRecentActivity(ctx, 20)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.recentActivity = activity

		threats, err := s.repo.GetThreatsByCategory(ctx)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.threatsByCategory = threats

		geoData, err := s.repo.GetGeoDistribution(ctx)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.geoDistribution = geoData

		trend, err := s.repo.GetReputationTrend(ctx, 24)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.reputationTrend = trend

		blocklists, err := s.repo.GetBlocklists(ctx, 10)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.blocklists = blocklists

		resultChan <- r
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-resultChan:
		if r.err != nil {
			return nil, r.err
		}

		data := &model.IPReputationData{
			Stats:            *r.stats,
			TopMaliciousIPs:  r.topMaliciousIPs,
			RecentActivity:   r.recentActivity,
			ThreatsByCategory: r.threatsByCategory,
			GeoDistribution:  r.geoDistribution,
			ReputationTrend:  r.reputationTrend,
			Blocklists:       r.blocklists,
			LastUpdate:       time.Now(),
		}

		return data, nil
	}
}

func (s *ipReputationService) GetHealthStatus(ctx context.Context) map[string]interface{} {
	status := map[string]interface{}{
		"service":   "ip-reputation",
		"status":    "healthy",
		"timestamp": time.Now(),
	}

	cbStatus := s.cb.GetStatus()
	status["circuit_breaker"] = cbStatus

	overallStatus := "healthy"
	if cbStatus["state"] == "open" {
		overallStatus = "critical"
	} else if cbStatus["state"] == "half-open" {
		overallStatus = "degraded"
	}

	status["status"] = overallStatus

	return status
}

func (s *ipReputationService) InvalidateCache(ctx context.Context) error {
	return s.cache.Clear(ctx)
}

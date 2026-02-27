package service

import (
	"context"
	"time"

	"backend/internal/asn-tracking/cache"
	"backend/internal/asn-tracking/circuitbreaker"
	"backend/internal/asn-tracking/model"
	"backend/internal/asn-tracking/repository"
)

type ASNTrackingService struct {
	repo           repository.ASNTrackingRepository
	cache          *cache.ASNTrackingCache
	circuitBreaker *circuitbreaker.CircuitBreaker
}

func NewASNTrackingService(repo repository.ASNTrackingRepository) *ASNTrackingService {
	return &ASNTrackingService{
		repo:           repo,
		cache:          cache.NewASNTrackingCache(5 * time.Minute),
		circuitBreaker: circuitbreaker.NewCircuitBreaker(5, 30*time.Second),
	}
}

// ─── GetASNTrackingData ──────────────────────────────────────────────────────

func (s *ASNTrackingService) GetASNTrackingData(ctx context.Context, filters model.ASNFilters) (*model.ASNTrackingData, error) {
	// Check cache first
	if cached := s.cache.Get(); cached != nil {
		return s.applyFilters(cached, filters), nil
	}

	// Check circuit breaker
	if !s.circuitBreaker.AllowRequest() {
		return nil, circuitbreaker.ErrCircuitOpen
	}

	// Fetch data from repository
	data, err := s.fetchASNTrackingData(ctx, filters)
	if err != nil {
		s.circuitBreaker.RecordFailure()
		return nil, err
	}

	s.circuitBreaker.RecordSuccess()

	// Cache the result
	s.cache.Set(data)

	return data, nil
}

// ─── fetchASNTrackingData ────────────────────────────────────────────────────

func (s *ASNTrackingService) fetchASNTrackingData(ctx context.Context, filters model.ASNFilters) (*model.ASNTrackingData, error) {
	type result struct {
		stats              *model.ASNStats
		topASNs            []model.TopASN
		trafficByASN       []model.ASNTraffic
		asnDistribution    []model.ASNDistribution
		suspiciousActivity []model.SuspiciousASN
		countryDistribution []model.CountryDistribution
		recentConnections  []model.RecentConnection
		err                error
	}

	resultChan := make(chan result, 1)

	go func() {
		res := result{}

		// Get stats
		stats, err := s.repo.GetASNStats(ctx)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.stats = stats

		// Get top ASNs
		topASNs, err := s.repo.GetTopASNs(ctx, filters, 20)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.topASNs = topASNs

		// Get traffic timeseries
		trafficByASN, err := s.repo.GetASNTrafficTimeseries(ctx, 10)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.trafficByASN = trafficByASN

		// Get ASN distribution
		asnDistribution, err := s.repo.GetASNDistribution(ctx)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.asnDistribution = asnDistribution

		// Get suspicious activity
		suspiciousActivity, err := s.repo.GetSuspiciousActivity(ctx, 10)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.suspiciousActivity = suspiciousActivity

		// Get country distribution
		countryDistribution, err := s.repo.GetCountryDistribution(ctx, 10)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.countryDistribution = countryDistribution

		// Get recent connections
		recentConnections, err := s.repo.GetRecentConnections(ctx, 20)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.recentConnections = recentConnections

		resultChan <- res
	}()

	res := <-resultChan
	if res.err != nil {
		return nil, res.err
	}

	return &model.ASNTrackingData{
		Stats:              *res.stats,
		TopASNs:            res.topASNs,
		TrafficByASN:       res.trafficByASN,
		ASNDistribution:    res.asnDistribution,
		SuspiciousActivity: res.suspiciousActivity,
		CountryDistribution: res.countryDistribution,
		RecentConnections:  res.recentConnections,
		LastUpdate:         time.Now(),
	}, nil
}

// ─── applyFilters ────────────────────────────────────────────────────────────

func (s *ASNTrackingService) applyFilters(data *model.ASNTrackingData, filters model.ASNFilters) *model.ASNTrackingData {
	// If no filters, return as is
	if filters.Reputation == "" && filters.Country == "" && filters.MinTraffic == 0 && filters.Search == "" {
		return data
	}

	// Filter top ASNs
	filteredASNs := []model.TopASN{}
	for _, asn := range data.TopASNs {
		if filters.Reputation != "" && filters.Reputation != "all" && string(asn.Reputation) != filters.Reputation {
			continue
		}
		if filters.Country != "" && filters.Country != "all" && asn.CountryCode != filters.Country {
			continue
		}
		if filters.MinTraffic > 0 && asn.TotalTraffic < filters.MinTraffic {
			continue
		}
		if filters.Search != "" {
			// Simple contains search
			if !contains(asn.ASN, filters.Search) &&
				!contains(asn.Organization, filters.Search) {
				continue
			}
		}
		filteredASNs = append(filteredASNs, asn)
	}

	return &model.ASNTrackingData{
		Stats:              data.Stats,
		TopASNs:            filteredASNs,
		TrafficByASN:       data.TrafficByASN,
		ASNDistribution:    data.ASNDistribution,
		SuspiciousActivity: data.SuspiciousActivity,
		CountryDistribution: data.CountryDistribution,
		RecentConnections:  data.RecentConnections,
		LastUpdate:         data.LastUpdate,
	}
}

// ─── Helper functions ────────────────────────────────────────────────────────

func contains(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	return len(s) >= len(substr) && containsHelper(s, substr)
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

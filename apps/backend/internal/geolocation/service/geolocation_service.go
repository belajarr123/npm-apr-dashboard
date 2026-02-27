package service

import (
	"context"
	"time"

	"backend/internal/geolocation/cache"
	"backend/internal/geolocation/circuitbreaker"
	"backend/internal/geolocation/model"
	"backend/internal/geolocation/repository"
)

type GeolocationService struct {
	repo    repository.GeolocationRepository
	cache   *cache.GeolocationCache
	cb      *circuitbreaker.CircuitBreaker
}

func NewGeolocationService(
	repo repository.GeolocationRepository,
	cache *cache.GeolocationCache,
	cb *circuitbreaker.CircuitBreaker,
) *GeolocationService {
	return &GeolocationService{
		repo:  repo,
		cache: cache,
		cb:    cb,
	}
}

func (s *GeolocationService) GetGeolocationData(ctx context.Context) (*model.GeolocationData, error) {
	// Try cache first
	if data := s.cache.Get(); data != nil {
		return data, nil
	}

	// Execute with circuit breaker
	result, err := s.cb.Execute(func() (interface{}, error) {
		return s.fetchGeolocationData(ctx)
	})

	if err != nil {
		return nil, err
	}

	data := result.(*model.GeolocationData)
	
	// Cache the result
	s.cache.Set(data)

	return data, nil
}

func (s *GeolocationService) fetchGeolocationData(ctx context.Context) (*model.GeolocationData, error) {
	// Fetch all data concurrently using channels
	type result struct {
		stats        *model.GeoStats
		countries    []model.CountryTraffic
		regions      []model.RegionDistribution
		timeline     []model.GeoTimelinePoint
		riskCountries []model.RiskCountry
		connTypes    []model.ConnectionType
		err          error
	}

	resultChan := make(chan result, 1)

	go func() {
		var r result

		// Get stats
		r.stats, r.err = s.repo.GetGeoStats(ctx)
		if r.err != nil {
			resultChan <- r
			return
		}

		// Get country traffic
		r.countries, r.err = s.repo.GetCountryTraffic(ctx, 50)
		if r.err != nil {
			resultChan <- r
			return
		}

		// Get region distribution
		r.regions, r.err = s.repo.GetRegionDistribution(ctx)
		if r.err != nil {
			resultChan <- r
			return
		}

		// Get timeline (24 hours)
		r.timeline, r.err = s.repo.GetTimeline(ctx, 24)
		if r.err != nil {
			resultChan <- r
			return
		}

		// Get risk countries
		r.riskCountries, r.err = s.repo.GetRiskCountries(ctx, 20)
		if r.err != nil {
			resultChan <- r
			return
		}

		// Get connection types
		r.connTypes, r.err = s.repo.GetConnectionTypes(ctx)
		if r.err != nil {
			resultChan <- r
			return
		}

		resultChan <- r
	}()

	r := <-resultChan
	if r.err != nil {
		return nil, r.err
	}

	return &model.GeolocationData{
		Stats:           *r.stats,
		CountryTraffic:  r.countries,
		RegionDist:      r.regions,
		Timeline:        r.timeline,
		RiskCountries:   r.riskCountries,
		ConnectionTypes: r.connTypes,
		LastUpdate:      time.Now(),
	}, nil
}

func (s *GeolocationService) InvalidateCache() {
	s.cache.Invalidate()
}

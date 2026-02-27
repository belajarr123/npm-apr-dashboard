package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	"backend/internal/network-mapping/cache"
	"backend/internal/network-mapping/circuitbreaker"
	"backend/internal/network-mapping/model"
	"backend/internal/network-mapping/repository"
)

type NetworkMappingService interface {
	GetNetworkMapping(ctx context.Context, filters model.NetworkFilters) (*model.NetworkMappingData, error)
	GetHealthStatus(ctx context.Context) map[string]interface{}
	InvalidateCache(ctx context.Context) error
}

type networkMappingService struct {
	repo   repository.NetworkMappingRepository
	cache  cache.NetworkMappingCache
	cb     *circuitbreaker.CircuitBreaker
	logger *zap.Logger
}

func NewNetworkMappingService(
	repo repository.NetworkMappingRepository,
	cache cache.NetworkMappingCache,
	cb *circuitbreaker.CircuitBreaker,
	logger *zap.Logger,
) NetworkMappingService {
	return &networkMappingService{
		repo:   repo,
		cache:  cache,
		cb:     cb,
		logger: logger,
	}
}

func (s *networkMappingService) GetNetworkMapping(ctx context.Context, filters model.NetworkFilters) (*model.NetworkMappingData, error) {
	// Try to get from cache first
	if cachedData, err := s.cache.Get(ctx, filters); err == nil && cachedData != nil {
		s.logger.Debug("cache hit for network mapping data")
		return cachedData, nil
	}

	// Use circuit breaker for repository calls
	result, err := s.cb.Execute(func() (interface{}, error) {
		return s.fetchNetworkMappingData(ctx, filters)
	})

	if err != nil {
		s.logger.Error("failed to get network mapping data", zap.Error(err))
		return nil, err
	}

	data := result.(*model.NetworkMappingData)

	// Cache the result
	if err := s.cache.Set(ctx, filters, data); err != nil {
		s.logger.Warn("failed to cache network mapping data", zap.Error(err))
	}

	return data, nil
}

func (s *networkMappingService) fetchNetworkMappingData(ctx context.Context, filters model.NetworkFilters) (*model.NetworkMappingData, error) {
	// Execute all queries in parallel using goroutines
	type result struct {
		stats          *model.MappingStats
		devices        []model.Device
		networkGraph   *model.NetworkGraph
		devicesByType  []model.DeviceTypeDistribution
		devicesBySegment []model.DeviceSegmentDistribution
		discoveryScans []model.DiscoveryScan
		err            error
	}

	resultChan := make(chan result, 1)

	go func() {
		var r result

		// Get stats
		stats, err := s.repo.GetMappingStats(ctx)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.stats = stats

		// Get devices
		devices, err := s.repo.GetDevices(ctx, filters, 100)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.devices = devices

		// Get network graph
		graph, err := s.repo.GetNetworkGraph(ctx)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.networkGraph = graph

		// Get device type distribution
		devicesByType, err := s.repo.GetDevicesByType(ctx)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.devicesByType = devicesByType

		// Get device segment distribution
		devicesBySegment, err := s.repo.GetDevicesBySegment(ctx)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.devicesBySegment = devicesBySegment

		// Get discovery scans
		scans, err := s.repo.GetDiscoveryScans(ctx)
		if err != nil {
			r.err = err
			resultChan <- r
			return
		}
		r.discoveryScans = scans

		resultChan <- r
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-resultChan:
		if r.err != nil {
			return nil, r.err
		}

		data := &model.NetworkMappingData{
			Stats:          *r.stats,
			Devices:        r.devices,
			NetworkGraph:   *r.networkGraph,
			DevicesByType:  r.devicesByType,
			DevicesBySegment: r.devicesBySegment,
			DiscoveryScans: r.discoveryScans,
			LastUpdate:     time.Now(),
		}

		return data, nil
	}
}

func (s *networkMappingService) GetHealthStatus(ctx context.Context) map[string]interface{} {
	status := map[string]interface{}{
		"service":  "network-mapping",
		"status":   "healthy",
		"timestamp": time.Now(),
	}

	// Check circuit breaker status
	cbStatus := s.cb.GetStatus()
	status["circuit_breaker"] = cbStatus

	// Determine overall status
	overallStatus := "healthy"
	if cbStatus["state"] == "open" {
		overallStatus = "critical"
	} else if cbStatus["state"] == "half-open" {
		overallStatus = "degraded"
	}

	status["status"] = overallStatus

	return status
}

func (s *networkMappingService) InvalidateCache(ctx context.Context) error {
	return s.cache.Clear(ctx)
}

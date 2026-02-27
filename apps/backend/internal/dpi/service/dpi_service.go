package service

import (
	"context"
	"time"

	"backend/internal/dpi/cache"
	"backend/internal/dpi/circuitbreaker"
	"backend/internal/dpi/model"
	"backend/internal/dpi/repository"
)

type DPIService struct {
	repo  repository.DPIRepository
	cache *cache.DPICache
	cb    *circuitbreaker.CircuitBreaker
}

func NewDPIService(
	repo repository.DPIRepository,
	cache *cache.DPICache,
	cb *circuitbreaker.CircuitBreaker,
) *DPIService {
	return &DPIService{
		repo:  repo,
		cache: cache,
		cb:    cb,
	}
}

func (s *DPIService) GetDPIData(ctx context.Context, filters model.DPIFilters) (*model.DPIData, error) {
	// Try cache first
	if data := s.cache.Get(); data != nil {
		return data, nil
	}

	// Execute with circuit breaker
	result, err := s.cb.Execute(func() (interface{}, error) {
		return s.fetchDPIData(ctx, filters)
	})

	if err != nil {
		return nil, err
	}

	data := result.(*model.DPIData)
	
	// Cache the result
	s.cache.Set(data)

	return data, nil
}

func (s *DPIService) fetchDPIData(ctx context.Context, filters model.DPIFilters) (*model.DPIData, error) {
	type result struct {
		stats       *model.DPIStats
		protocols   []model.ProtocolAnalysis
		captures    []model.PacketCapture
		timeline    []model.DPITimelinePoint
		payloads    []model.PayloadAnalysis
		appProtos   []model.ApplicationProtocol
		err         error
	}

	resultChan := make(chan result, 1)

	go func() {
		var r result

		// Get stats
		r.stats, r.err = s.repo.GetDPIStats(ctx)
		if r.err != nil {
			resultChan <- r
			return
		}

		// Get protocol analysis
		r.protocols, r.err = s.repo.GetProtocolAnalysis(ctx, 20)
		if r.err != nil {
			resultChan <- r
			return
		}

		// Get packet captures
		r.captures, r.err = s.repo.GetPacketCaptures(ctx, filters, 50)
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

		// Get payload analysis
		r.payloads, r.err = s.repo.GetPayloadAnalysis(ctx)
		if r.err != nil {
			resultChan <- r
			return
		}

		// Get application protocols
		r.appProtos, r.err = s.repo.GetApplicationProtocols(ctx, 15)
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

	return &model.DPIData{
		Stats:            *r.stats,
		ProtocolAnalysis: r.protocols,
		PacketCaptures:   r.captures,
		Timeline:         r.timeline,
		PayloadAnalysis:  r.payloads,
		ApplicationProto: r.appProtos,
		LastUpdate:       time.Now(),
	}, nil
}

func (s *DPIService) InvalidateCache() {
	s.cache.Invalidate()
}

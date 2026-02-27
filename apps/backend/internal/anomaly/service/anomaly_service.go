package service

import (
	"context"
	"time"

	"backend/internal/anomaly/cache"
	"backend/internal/anomaly/circuitbreaker"
	"backend/internal/anomaly/model"
	"backend/internal/anomaly/repository"
)

type AnomalyService struct {
	repo  repository.AnomalyRepository
	cache *cache.AnomalyCache
	cb    *circuitbreaker.CircuitBreaker
}

func NewAnomalyService(
	repo repository.AnomalyRepository,
	cache *cache.AnomalyCache,
	cb *circuitbreaker.CircuitBreaker,
) *AnomalyService {
	return &AnomalyService{
		repo:  repo,
		cache: cache,
		cb:    cb,
	}
}

func (s *AnomalyService) GetAnomalyData(ctx context.Context, filters model.AnomalyFilters) (*model.AnomalyData, error) {
	if data := s.cache.Get(); data != nil {
		return data, nil
	}

	result, err := s.cb.Execute(func() (interface{}, error) {
		return s.fetchAnomalyData(ctx, filters)
	})

	if err != nil {
		return nil, err
	}

	data := result.(*model.AnomalyData)
	s.cache.Set(data)

	return data, nil
}

func (s *AnomalyService) fetchAnomalyData(ctx context.Context, filters model.AnomalyFilters) (*model.AnomalyData, error) {
	type result struct {
		stats     *model.AnomalyStats
		anomalies []model.DetectedAnomaly
		timeline  []model.AnomalyTimeline
		types     []model.AnomalyTypeCount
		ml        *model.MLModelMetrics
		hosts     []model.HostAnomalyCount
		err       error
	}

	resultChan := make(chan result, 1)

	go func() {
		var r result

		r.stats, r.err = s.repo.GetAnomalyStats(ctx)
		if r.err != nil {
			resultChan <- r
			return
		}

		r.anomalies, r.err = s.repo.GetDetectedAnomalies(ctx, filters, 50)
		if r.err != nil {
			resultChan <- r
			return
		}

		r.timeline, r.err = s.repo.GetAnomalyTimeline(ctx, 24)
		if r.err != nil {
			resultChan <- r
			return
		}

		r.types, r.err = s.repo.GetTypeDistribution(ctx)
		if r.err != nil {
			resultChan <- r
			return
		}

		r.ml, r.err = s.repo.GetMLMetrics(ctx)
		if r.err != nil {
			resultChan <- r
			return
		}

		r.hosts, r.err = s.repo.GetHostAnalysis(ctx, 10)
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

	return &model.AnomalyData{
		Stats:            *r.stats,
		Anomalies:        r.anomalies,
		Timeline:         r.timeline,
		TypeDistribution: r.types,
		MLMetrics:        *r.ml,
		HostAnalysis:     r.hosts,
		LastUpdate:       time.Now(),
	}, nil
}

func (s *AnomalyService) InvalidateCache() {
	s.cache.Invalidate()
}

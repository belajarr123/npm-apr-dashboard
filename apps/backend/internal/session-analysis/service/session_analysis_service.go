package service

import (
	"context"
	"time"
	"backend/internal/session-analysis/cache"
	"backend/internal/session-analysis/circuitbreaker"
	"backend/internal/session-analysis/model"
	"backend/internal/session-analysis/repository"
)

type SessionAnalysisService struct {
	repo           repository.SessionAnalysisRepository
	cache          *cache.SessionAnalysisCache
	circuitBreaker *circuitbreaker.CircuitBreaker
}

func NewSessionAnalysisService(repo repository.SessionAnalysisRepository) *SessionAnalysisService {
	return &SessionAnalysisService{
		repo:           repo,
		cache:          cache.NewSessionAnalysisCache(5 * time.Minute),
		circuitBreaker: circuitbreaker.NewCircuitBreaker(5, 30*time.Second),
	}
}

func (s *SessionAnalysisService) GetSessionAnalysisData(ctx context.Context, filters model.SessionFilters) (*model.SessionAnalysisData, error) {
	if cached := s.cache.Get(); cached != nil {
		return cached, nil
	}
	
	if !s.circuitBreaker.AllowRequest() {
		return nil, circuitbreaker.ErrCircuitOpen
	}
	
	data, err := s.fetchSessionAnalysisData(ctx, filters)
	if err != nil {
		s.circuitBreaker.RecordFailure()
		return nil, err
	}
	
	s.circuitBreaker.RecordSuccess()
	s.cache.Set(data)
	
	return data, nil
}

func (s *SessionAnalysisService) fetchSessionAnalysisData(ctx context.Context, filters model.SessionFilters) (*model.SessionAnalysisData, error) {
	stats, _ := s.repo.GetSessionStats(ctx)
	sessions, _ := s.repo.GetActiveSessions(ctx, filters, 50)
	longSessions, _ := s.repo.GetLongSessions(ctx, 10)
	timeline, _ := s.repo.GetSessionTimeline(ctx)
	protocolDist, _ := s.repo.GetProtocolDistribution(ctx)
	
	return &model.SessionAnalysisData{
		Stats:           *stats,
		ActiveSessions:  sessions,
		LongSessions:    longSessions,
		SessionTimeline: timeline,
		ProtocolDist:    protocolDist,
		LastUpdate:      time.Now(),
	}, nil
}

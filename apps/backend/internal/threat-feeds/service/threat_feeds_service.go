package service

import (
	"context"
	"backend/internal/threat-feeds/model"
	"backend/internal/threat-feeds/repository"
)

type ThreatFeedsService interface {
	GetThreatFeeds(ctx context.Context, threatType string) (*model.ThreatFeedsData, error)
}

type threatFeedsService struct {
	repo repository.ThreatFeedsRepository
}

func NewThreatFeedsService(repo repository.ThreatFeedsRepository) ThreatFeedsService {
	return &threatFeedsService{
		repo: repo,
	}
}

func (s *threatFeedsService) GetThreatFeeds(ctx context.Context, threatType string) (*model.ThreatFeedsData, error) {
	// Use goroutines to fetch data concurrently
	statsChan := make(chan *model.FeedStats, 1)
	feedsChan := make(chan []model.ThreatFeed, 1)
	distChan := make(chan []model.FeedDistribution, 1)
	timelineChan := make(chan []model.FeedTimelinePoint, 1)
	threatsChan := make(chan []model.RecentThreat, 1)
	healthChan := make(chan []model.FeedHealth, 1)
	confidenceChan := make(chan []model.ConfidenceDistribution, 1)
	errChan := make(chan error, 7)

	go func() {
		stats, err := s.repo.GetFeedStats(ctx)
		if err != nil {
			errChan <- err
			return
		}
		statsChan <- stats
	}()

	go func() {
		feeds, err := s.repo.GetActiveFeeds(ctx, 20)
		if err != nil {
			errChan <- err
			return
		}
		feedsChan <- feeds
	}()

	go func() {
		dist, err := s.repo.GetFeedDistribution(ctx)
		if err != nil {
			errChan <- err
			return
		}
		distChan <- dist
	}()

	go func() {
		timeline, err := s.repo.GetFeedTimeline(ctx, 24)
		if err != nil {
			errChan <- err
			return
		}
		timelineChan <- timeline
	}()

	go func() {
		threats, err := s.repo.GetRecentThreats(ctx, 20, threatType)
		if err != nil {
			errChan <- err
			return
		}
		threatsChan <- threats
	}()

	go func() {
		health, err := s.repo.GetFeedHealth(ctx)
		if err != nil {
			errChan <- err
			return
		}
		healthChan <- health
	}()

	go func() {
		confidence, err := s.repo.GetConfidenceDistribution(ctx)
		if err != nil {
			errChan <- err
			return
		}
		confidenceChan <- confidence
	}()

	// Collect results
	data := &model.ThreatFeedsData{}
	for i := 0; i < 7; i++ {
		select {
		case stats := <-statsChan:
			data.Stats = *stats
		case feeds := <-feedsChan:
			data.ActiveFeeds = feeds
		case dist := <-distChan:
			data.FeedDistribution = dist
		case timeline := <-timelineChan:
			data.FeedTimeline = timeline
		case threats := <-threatsChan:
			data.RecentThreats = threats
		case health := <-healthChan:
			data.FeedHealth = health
		case confidence := <-confidenceChan:
			data.ConfidenceDistribution = confidence
		case err := <-errChan:
			return nil, err
		}
	}

	return data, nil
}

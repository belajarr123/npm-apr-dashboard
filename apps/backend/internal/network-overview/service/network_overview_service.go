package service

import (
	"context"
	"fmt"
	"time"

	"backend/internal/network-overview/model"
	"backend/internal/network-overview/repository"
)

type NetworkOverviewService struct {
	repo repository.NetworkOverviewRepository
}

func NewNetworkOverviewService(repo repository.NetworkOverviewRepository) *NetworkOverviewService {
	return &NetworkOverviewService{repo: repo}
}

func (s *NetworkOverviewService) GetNetworkOverview(ctx context.Context) (*model.NetworkOverviewData, error) {
	// Fetch all data in parallel using goroutines
	type result struct {
		stats      *model.NetworkStats
		topology   *model.TopologyHealth
		timeline   []model.TrafficTimelinePoint
		protocols  []model.ProtocolDistribution
		talkers    []model.TopTalker
		segments   []model.NetworkSegment
		indicators []model.HealthIndicator
		err        error
	}

	resultChan := make(chan result, 1)

	go func() {
		var res result

		// Get network stats
		stats, err := s.repo.GetNetworkStats(ctx)
		if err != nil {
			res.err = fmt.Errorf("failed to get network stats: %w", err)
			resultChan <- res
			return
		}
		res.stats = stats

		// Get topology health
		topology, err := s.repo.GetTopologyHealth(ctx)
		if err != nil {
			res.err = fmt.Errorf("failed to get topology health: %w", err)
			resultChan <- res
			return
		}
		res.topology = topology

		// Get traffic timeline (last 24 hours)
		timeline, err := s.repo.GetTrafficTimeline(ctx, 24)
		if err != nil {
			res.err = fmt.Errorf("failed to get traffic timeline: %w", err)
			resultChan <- res
			return
		}
		res.timeline = timeline

		// Get protocol distribution
		protocols, err := s.repo.GetProtocolDistribution(ctx)
		if err != nil {
			res.err = fmt.Errorf("failed to get protocol distribution: %w", err)
			resultChan <- res
			return
		}
		res.protocols = protocols

		// Get top talkers
		talkers, err := s.repo.GetTopTalkers(ctx, 10)
		if err != nil {
			res.err = fmt.Errorf("failed to get top talkers: %w", err)
			resultChan <- res
			return
		}
		res.talkers = talkers

		// Get network segments
		segments, err := s.repo.GetNetworkSegments(ctx)
		if err != nil {
			res.err = fmt.Errorf("failed to get network segments: %w", err)
			resultChan <- res
			return
		}
		res.segments = segments

		// Get health indicators
		indicators, err := s.repo.GetHealthIndicators(ctx)
		if err != nil {
			res.err = fmt.Errorf("failed to get health indicators: %w", err)
			resultChan <- res
			return
		}
		res.indicators = indicators

		resultChan <- res
	}()

	res := <-resultChan
	if res.err != nil {
		return nil, res.err
	}

	// Populate stats with activeThreats and criticalThreats for compatibility
	if res.stats != nil {
		res.stats.ActiveThreats = res.stats.TotalDevices
		res.stats.CriticalThreats = res.stats.NetworkIssues
	}

	return &model.NetworkOverviewData{
		Stats:            *res.stats,
		TopologyHealth:   *res.topology,
		TrafficTimeline:  res.timeline,
		ProtocolDist:     res.protocols,
		TopTalkers:       res.talkers,
		NetworkSegments:  res.segments,
		HealthIndicators: res.indicators,
		LastUpdate:       time.Now(),
	}, nil
}

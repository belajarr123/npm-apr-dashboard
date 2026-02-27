package repository

import (
	"context"

	"backend/internal/network-overview/model"
)

type NetworkOverviewRepository interface {
	GetNetworkStats(ctx context.Context) (*model.NetworkStats, error)
	GetTopologyHealth(ctx context.Context) (*model.TopologyHealth, error)
	GetTrafficTimeline(ctx context.Context, hours int) ([]model.TrafficTimelinePoint, error)
	GetProtocolDistribution(ctx context.Context) ([]model.ProtocolDistribution, error)
	GetTopTalkers(ctx context.Context, limit int) ([]model.TopTalker, error)
	GetNetworkSegments(ctx context.Context) ([]model.NetworkSegment, error)
	GetHealthIndicators(ctx context.Context) ([]model.HealthIndicator, error)
}

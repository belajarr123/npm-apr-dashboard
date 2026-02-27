package repository

import (
	"context"
	"backend/internal/threat-feeds/model"
)

type ThreatFeedsRepository interface {
	GetFeedStats(ctx context.Context) (*model.FeedStats, error)
	GetActiveFeeds(ctx context.Context, limit int) ([]model.ThreatFeed, error)
	GetFeedDistribution(ctx context.Context) ([]model.FeedDistribution, error)
	GetFeedTimeline(ctx context.Context, hours int) ([]model.FeedTimelinePoint, error)
	GetRecentThreats(ctx context.Context, limit int, threatType string) ([]model.RecentThreat, error)
	GetFeedHealth(ctx context.Context) ([]model.FeedHealth, error)
	GetConfidenceDistribution(ctx context.Context) ([]model.ConfidenceDistribution, error)
}

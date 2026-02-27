package repository

import (
	"context"

	"backend/internal/ip-reputation/model"
)

type IPReputationRepository interface {
	GetReputationStats(ctx context.Context) (*model.ReputationStats, error)
	GetTopMaliciousIPs(ctx context.Context, filters model.IPReputationFilters, limit int) ([]model.IPReputation, error)
	GetRecentActivity(ctx context.Context, limit int) ([]model.ActivityEntry, error)
	GetThreatsByCategory(ctx context.Context) ([]model.ThreatDistribution, error)
	GetGeoDistribution(ctx context.Context) ([]model.GeoLocation, error)
	GetReputationTrend(ctx context.Context, hours int) ([]model.TrendPoint, error)
	GetBlocklists(ctx context.Context, limit int) ([]model.BlocklistEntry, error)
}

package repository

import (
	"context"

	"backend/internal/asn-tracking/model"
)

type ASNTrackingRepository interface {
	GetASNStats(ctx context.Context) (*model.ASNStats, error)
	GetTopASNs(ctx context.Context, filters model.ASNFilters, limit int) ([]model.TopASN, error)
	GetASNTrafficTimeseries(ctx context.Context, limit int) ([]model.ASNTraffic, error)
	GetASNDistribution(ctx context.Context) ([]model.ASNDistribution, error)
	GetSuspiciousActivity(ctx context.Context, limit int) ([]model.SuspiciousASN, error)
	GetCountryDistribution(ctx context.Context, limit int) ([]model.CountryDistribution, error)
	GetRecentConnections(ctx context.Context, limit int) ([]model.RecentConnection, error)
}

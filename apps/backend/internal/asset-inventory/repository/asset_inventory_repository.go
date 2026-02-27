package repository

import (
	"context"

	"backend/internal/asset-inventory/model"
)

type AssetInventoryRepository interface {
	GetAssetStats(ctx context.Context) (*model.AssetStats, error)
	GetAssets(ctx context.Context, filters model.AssetFilters, limit int) ([]model.Asset, error)
	GetAssetsByType(ctx context.Context) ([]model.AssetTypeDistribution, error)
	GetAssetsByCriticality(ctx context.Context) ([]model.CriticalityDistribution, error)
	GetTopCommunicators(ctx context.Context, limit int) ([]model.TopCommunicator, error)
	GetRecentActivity(ctx context.Context, limit int) ([]model.RecentActivity, error)
}

package service

import (
	"context"
	"time"

	"backend/internal/asset-inventory/cache"
	"backend/internal/asset-inventory/circuitbreaker"
	"backend/internal/asset-inventory/model"
	"backend/internal/asset-inventory/repository"
)

type AssetInventoryService struct {
	repo           repository.AssetInventoryRepository
	cache          *cache.AssetInventoryCache
	circuitBreaker *circuitbreaker.CircuitBreaker
}

func NewAssetInventoryService(repo repository.AssetInventoryRepository) *AssetInventoryService {
	return &AssetInventoryService{
		repo:           repo,
		cache:          cache.NewAssetInventoryCache(5 * time.Minute),
		circuitBreaker: circuitbreaker.NewCircuitBreaker(5, 30*time.Second),
	}
}

// ─── GetAssetInventoryData ───────────────────────────────────────────────────
// Main method to get all asset inventory data

func (s *AssetInventoryService) GetAssetInventoryData(ctx context.Context, filters model.AssetFilters) (*model.AssetInventoryData, error) {
	// Check cache first
	if cached := s.cache.Get(); cached != nil {
		// Apply filters to cached data
		return s.applyFilters(cached, filters), nil
	}

	// Check circuit breaker
	if !s.circuitBreaker.AllowRequest() {
		return nil, circuitbreaker.ErrCircuitOpen
	}

	// Fetch data from repository
	data, err := s.fetchAssetInventoryData(ctx, filters)
	if err != nil {
		s.circuitBreaker.RecordFailure()
		return nil, err
	}

	s.circuitBreaker.RecordSuccess()

	// Cache the result
	s.cache.Set(data)

	return data, nil
}

// ─── fetchAssetInventoryData ─────────────────────────────────────────────────

func (s *AssetInventoryService) fetchAssetInventoryData(ctx context.Context, filters model.AssetFilters) (*model.AssetInventoryData, error) {
	// Fetch all data in parallel using goroutines
	type result struct {
		stats              *model.AssetStats
		assets             []model.Asset
		assetsByType       []model.AssetTypeDistribution
		assetsByCriticality []model.CriticalityDistribution
		topCommunicators   []model.TopCommunicator
		recentActivity     []model.RecentActivity
		err                error
	}

	resultChan := make(chan result, 1)

	go func() {
		res := result{}

		// Get stats
		stats, err := s.repo.GetAssetStats(ctx)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.stats = stats

		// Get assets (limited to 50 for table)
		assets, err := s.repo.GetAssets(ctx, filters, 50)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.assets = assets

		// Get assets by type
		assetsByType, err := s.repo.GetAssetsByType(ctx)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.assetsByType = assetsByType

		// Get assets by criticality
		assetsByCriticality, err := s.repo.GetAssetsByCriticality(ctx)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.assetsByCriticality = assetsByCriticality

		// Get top communicators
		topCommunicators, err := s.repo.GetTopCommunicators(ctx, 10)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.topCommunicators = topCommunicators

		// Get recent activity
		recentActivity, err := s.repo.GetRecentActivity(ctx, 20)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.recentActivity = recentActivity

		resultChan <- res
	}()

	res := <-resultChan
	if res.err != nil {
		return nil, res.err
	}

	return &model.AssetInventoryData{
		Stats:              *res.stats,
		Assets:             res.assets,
		AssetsByType:       res.assetsByType,
		AssetsByCriticality: res.assetsByCriticality,
		TopCommunicators:   res.topCommunicators,
		RecentActivity:     res.recentActivity,
		LastUpdate:         time.Now(),
	}, nil
}

// ─── applyFilters ────────────────────────────────────────────────────────────
// Apply filters to cached data

func (s *AssetInventoryService) applyFilters(data *model.AssetInventoryData, filters model.AssetFilters) *model.AssetInventoryData {
	// If no filters, return as is
	if filters.AssetType == "" && filters.Criticality == "" && filters.Status == "" && filters.Search == "" {
		return data
	}

	// Filter assets
	filteredAssets := []model.Asset{}
	for _, asset := range data.Assets {
		if filters.AssetType != "" && filters.AssetType != "all" && string(asset.AssetType) != filters.AssetType {
			continue
		}
		if filters.Criticality != "" && filters.Criticality != "all" && string(asset.Criticality) != filters.Criticality {
			continue
		}
		if filters.Status != "" && filters.Status != "all" && string(asset.Status) != filters.Status {
			continue
		}
		if filters.Search != "" {
			// Search in IP, hostname, or MAC
			if !contains(asset.IPAddress, filters.Search) &&
				!contains(asset.Hostname, filters.Search) &&
				!contains(asset.MACAddress, filters.Search) {
				continue
			}
		}
		filteredAssets = append(filteredAssets, asset)
	}

	// Create new data with filtered assets
	return &model.AssetInventoryData{
		Stats:              data.Stats,
		Assets:             filteredAssets,
		AssetsByType:       data.AssetsByType,
		AssetsByCriticality: data.AssetsByCriticality,
		TopCommunicators:   data.TopCommunicators,
		RecentActivity:     data.RecentActivity,
		LastUpdate:         data.LastUpdate,
	}
}

// ─── Helper functions ────────────────────────────────────────────────────────

func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && (s == substr || len(s) >= len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

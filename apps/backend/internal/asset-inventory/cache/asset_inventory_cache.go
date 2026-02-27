package cache

import (
	"sync"
	"time"

	"backend/internal/asset-inventory/model"
)

type AssetInventoryCache struct {
	mu         sync.RWMutex
	data       *model.AssetInventoryData
	expiration time.Duration
	lastUpdate time.Time
}

func NewAssetInventoryCache(expiration time.Duration) *AssetInventoryCache {
	return &AssetInventoryCache{
		expiration: expiration,
	}
}

func (c *AssetInventoryCache) Get() *model.AssetInventoryData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.data == nil {
		return nil
	}

	// Check if cache is expired
	if time.Since(c.lastUpdate) > c.expiration {
		return nil
	}

	return c.data
}

func (c *AssetInventoryCache) Set(data *model.AssetInventoryData) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = data
	c.lastUpdate = time.Now()
}

func (c *AssetInventoryCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = nil
	c.lastUpdate = time.Time{}
}

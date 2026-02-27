package cache

import (
	"sync"
	"time"

	"backend/internal/asn-tracking/model"
)

type ASNTrackingCache struct {
	mu         sync.RWMutex
	data       *model.ASNTrackingData
	expiration time.Duration
	lastUpdate time.Time
}

func NewASNTrackingCache(expiration time.Duration) *ASNTrackingCache {
	return &ASNTrackingCache{
		expiration: expiration,
	}
}

func (c *ASNTrackingCache) Get() *model.ASNTrackingData {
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

func (c *ASNTrackingCache) Set(data *model.ASNTrackingData) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = data
	c.lastUpdate = time.Now()
}

func (c *ASNTrackingCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = nil
	c.lastUpdate = time.Time{}
}

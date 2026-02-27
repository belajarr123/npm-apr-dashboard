package cache

import (
	"sync"
	"time"

	"backend/internal/network-overview/model"
)

type NetworkOverviewCache struct {
	data      *model.NetworkOverviewData
	timestamp time.Time
	mu        sync.RWMutex
	ttl       time.Duration
}

func NewNetworkOverviewCache(ttl time.Duration) *NetworkOverviewCache {
	return &NetworkOverviewCache{
		ttl: ttl,
	}
}

func (c *NetworkOverviewCache) Get() (*model.NetworkOverviewData, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.data == nil {
		return nil, false
	}

	if time.Since(c.timestamp) > c.ttl {
		return nil, false
	}

	return c.data, true
}

func (c *NetworkOverviewCache) Set(data *model.NetworkOverviewData) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = data
	c.timestamp = time.Now()
}

func (c *NetworkOverviewCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = nil
	c.timestamp = time.Time{}
}

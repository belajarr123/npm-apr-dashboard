package cache

import (
	"sync"
	"time"
	"backend/internal/anomaly/model"
)

type AnomalyCache struct {
	mu      sync.RWMutex
	data    *model.AnomalyData
	expires time.Time
	ttl     time.Duration
}

func NewAnomalyCache(ttl time.Duration) *AnomalyCache {
	return &AnomalyCache{ttl: ttl}
}

func (c *AnomalyCache) Get() *model.AnomalyData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.data == nil || time.Now().After(c.expires) {
		return nil
	}
	return c.data
}

func (c *AnomalyCache) Set(data *model.AnomalyData) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = data
	c.expires = time.Now().Add(c.ttl)
}

func (c *AnomalyCache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = nil
	c.expires = time.Time{}
}

package cache

import (
	"sync"
	"time"

	"backend/internal/dpi/model"
)

type DPICache struct {
	mu        sync.RWMutex
	data      *model.DPIData
	expiresAt time.Time
	ttl       time.Duration
}

func NewDPICache(ttl time.Duration) *DPICache {
	return &DPICache{
		ttl: ttl,
	}
}

func (c *DPICache) Get() *model.DPIData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.data == nil || time.Now().After(c.expiresAt) {
		return nil
	}

	return c.data
}

func (c *DPICache) Set(data *model.DPIData) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = data
	c.expiresAt = time.Now().Add(c.ttl)
}

func (c *DPICache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = nil
	c.expiresAt = time.Time{}
}
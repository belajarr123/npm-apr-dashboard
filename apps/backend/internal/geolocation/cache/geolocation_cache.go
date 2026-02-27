package cache

import (
	"sync"
	"time"

	"backend/internal/geolocation/model"
)

type GeolocationCache struct {
	mu      sync.RWMutex
	data    *model.GeolocationData
	expires time.Time
	ttl     time.Duration
}

func NewGeolocationCache(ttl time.Duration) *GeolocationCache {
	return &GeolocationCache{
		ttl: ttl,
	}
}

func (c *GeolocationCache) Get() *model.GeolocationData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.data == nil || time.Now().After(c.expires) {
		return nil
	}

	return c.data
}

func (c *GeolocationCache) Set(data *model.GeolocationData) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = data
	c.expires = time.Now().Add(c.ttl)
}

func (c *GeolocationCache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = nil
	c.expires = time.Time{}
}

func (c *GeolocationCache) IsValid() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.data != nil && time.Now().Before(c.expires)
}

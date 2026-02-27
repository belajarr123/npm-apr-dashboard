package cache

import (
	"sync"
	"time"
	"backend/internal/session-analysis/model"
)

type SessionAnalysisCache struct {
	mu         sync.RWMutex
	data       *model.SessionAnalysisData
	expiration time.Duration
	lastUpdate time.Time
}

func NewSessionAnalysisCache(expiration time.Duration) *SessionAnalysisCache {
	return &SessionAnalysisCache{expiration: expiration}
}

func (c *SessionAnalysisCache) Get() *model.SessionAnalysisData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.data == nil || time.Since(c.lastUpdate) > c.expiration {
		return nil
	}
	return c.data
}

func (c *SessionAnalysisCache) Set(data *model.SessionAnalysisData) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = data
	c.lastUpdate = time.Now()
}

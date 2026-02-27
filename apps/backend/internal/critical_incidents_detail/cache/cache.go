package cache

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/critical_incidents_detail/model"
)

// TTL lebih pendek dari threats karena incident status sering berubah
const cacheTTL = 10 * time.Second

type CriticalIncidentsDetailCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewCriticalIncidentsDetailCache(client *redis.Client, logger *zap.Logger) *CriticalIncidentsDetailCache {
	return &CriticalIncidentsDetailCache{client: client, logger: logger}
}

func buildCacheKey(req model.CriticalIncidentRequest) string {
	raw := fmt.Sprintf("ci:%s|%s|%s|%s|%s|%d|%d",
		req.TimeRange, req.Search, req.Severity,
		req.Status, req.Assigned, req.Page, req.PageSize,
	)
	hash := md5.Sum([]byte(raw))
	return fmt.Sprintf("critical_incidents_detail:%x", hash)
}

func (c *CriticalIncidentsDetailCache) Get(ctx context.Context, req model.CriticalIncidentRequest) (*model.CriticalIncidentResponse, bool) {
	key := buildCacheKey(req)
	val, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		c.logger.Debug("cache miss", zap.String("key", key))
		return nil, false
	}
	if err != nil {
		c.logger.Warn("redis get error", zap.String("key", key), zap.Error(err))
		return nil, false
	}
	var data model.CriticalIncidentResponse
	if err := json.Unmarshal(val, &data); err != nil {
		c.logger.Warn("unmarshal cache error", zap.Error(err))
		_ = c.client.Del(ctx, key)
		return nil, false
	}
	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *CriticalIncidentsDetailCache) Set(ctx context.Context, req model.CriticalIncidentRequest, data *model.CriticalIncidentResponse) error {
	key := buildCacheKey(req)
	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	if err := c.client.Set(ctx, key, b, cacheTTL).Err(); err != nil {
		c.logger.Warn("redis set error", zap.String("key", key), zap.Error(err))
		return fmt.Errorf("redis set: %w", err)
	}
	return nil
}

func (c *CriticalIncidentsDetailCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

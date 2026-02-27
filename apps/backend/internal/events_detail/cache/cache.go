package cache

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/events_detail/model"
)

const cacheTTL = 15 * time.Second // event data berubah cepat, TTL pendek

type EventsDetailCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewEventsDetailCache(client *redis.Client, logger *zap.Logger) *EventsDetailCache {
	return &EventsDetailCache{client: client, logger: logger}
}

func buildCacheKey(req model.EventsDetailRequest) string {
	raw := fmt.Sprintf("ed:%s|%s|%s|%s|%d|%d",
		req.TimeRange, req.Search, req.Severity, req.Source,
		req.Page, req.PageSize,
	)
	hash := md5.Sum([]byte(raw))
	return fmt.Sprintf("events_detail:%x", hash)
}

func (c *EventsDetailCache) Get(ctx context.Context, req model.EventsDetailRequest) (*model.EventsDetailResponse, bool) {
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

	var data model.EventsDetailResponse
	if err := json.Unmarshal(val, &data); err != nil {
		c.logger.Warn("unmarshal cache error", zap.Error(err))
		_ = c.client.Del(ctx, key)
		return nil, false
	}

	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *EventsDetailCache) Set(ctx context.Context, req model.EventsDetailRequest, data *model.EventsDetailResponse) error {
	key := buildCacheKey(req)
	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	if err := c.client.Set(ctx, key, b, cacheTTL).Err(); err != nil {
		c.logger.Warn("redis set error", zap.String("key", key), zap.Error(err))
		return fmt.Errorf("redis set: %w", err)
	}
	c.logger.Debug("cache set", zap.String("key", key), zap.Duration("ttl", cacheTTL))
	return nil
}

func (c *EventsDetailCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

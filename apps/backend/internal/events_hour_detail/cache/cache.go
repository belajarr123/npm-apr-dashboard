package cache

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/events_hour_detail/model"
)

// TTL 20s — data per-hour berubah setiap menit saat jam berjalan
const cacheTTL = 20 * time.Second

type EventsHourDetailCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewEventsHourDetailCache(client *redis.Client, logger *zap.Logger) *EventsHourDetailCache {
	return &EventsHourDetailCache{client: client, logger: logger}
}

func buildCacheKey(req model.EventsHourRequest) string {
	raw := fmt.Sprintf("evh:%s|%s|%s|%s|%s|%d|%d",
		req.TimeRange, req.Search, req.Pipeline,
		req.Status, req.HourSlot,
		req.Page, req.PageSize,
	)
	hash := md5.Sum([]byte(raw))
	return fmt.Sprintf("events_hour_detail:%x", hash)
}

func (c *EventsHourDetailCache) Get(ctx context.Context, req model.EventsHourRequest) (*model.EventsHourResponse, bool) {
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
	var data model.EventsHourResponse
	if err := json.Unmarshal(val, &data); err != nil {
		c.logger.Warn("unmarshal cache error", zap.Error(err))
		_ = c.client.Del(ctx, key)
		return nil, false
	}
	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *EventsHourDetailCache) Set(ctx context.Context, req model.EventsHourRequest, data *model.EventsHourResponse) error {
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

func (c *EventsHourDetailCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

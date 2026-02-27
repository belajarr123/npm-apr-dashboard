package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/event_correlation_detail/model"
)

// TTL 30s — correlation bisa di-update status saat analyst bekerja
const cacheTTL = 30 * time.Second

type EventCorrelationDetailCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewEventCorrelationDetailCache(client *redis.Client, logger *zap.Logger) *EventCorrelationDetailCache {
	return &EventCorrelationDetailCache{client: client, logger: logger}
}

func buildCacheKey(correlationID string) string {
	return fmt.Sprintf("event_corr_detail:%s", correlationID)
}

func (c *EventCorrelationDetailCache) Get(ctx context.Context, correlationID string) (*model.CorrelationDetailResponse, bool) {
	key := buildCacheKey(correlationID)
	val, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		c.logger.Debug("cache miss", zap.String("key", key))
		return nil, false
	}
	if err != nil {
		c.logger.Warn("redis get error", zap.String("key", key), zap.Error(err))
		return nil, false
	}
	var data model.CorrelationDetailResponse
	if err := json.Unmarshal(val, &data); err != nil {
		c.logger.Warn("unmarshal cache error", zap.Error(err))
		_ = c.client.Del(ctx, key)
		return nil, false
	}
	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *EventCorrelationDetailCache) Set(ctx context.Context, correlationID string, data *model.CorrelationDetailResponse) error {
	key := buildCacheKey(correlationID)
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

// Invalidate — hapus cache saat correlation di-update (status change, dll)
func (c *EventCorrelationDetailCache) Invalidate(ctx context.Context, correlationID string) {
	key := buildCacheKey(correlationID)
	if err := c.client.Del(ctx, key).Err(); err != nil {
		c.logger.Warn("cache invalidate error", zap.String("key", key), zap.Error(err))
	}
}

func (c *EventCorrelationDetailCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

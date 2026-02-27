package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/event-correlation/model"
)

type EventCorrelationCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewEventCorrelationCache(client *redis.Client, logger *zap.Logger) *EventCorrelationCache {
	return &EventCorrelationCache{
		client: client,
		logger: logger,
	}
}

func (c *EventCorrelationCache) Get(ctx context.Context, key string) (*model.EventCorrelationData, bool) {
	val, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		c.logger.Debug("cache miss", zap.String("key", key))
		return nil, false
	}
	if err != nil {
		c.logger.Error("failed to get from cache",
			zap.String("key", key),
			zap.Error(err),
		)
		return nil, false
	}

	var data model.EventCorrelationData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		c.logger.Error("failed to unmarshal cached data",
			zap.String("key", key),
			zap.Error(err),
		)
		return nil, false
	}

	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *EventCorrelationCache) Set(ctx context.Context, key string, data *model.EventCorrelationData, ttl time.Duration) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		c.logger.Error("failed to marshal data for cache",
			zap.String("key", key),
			zap.Error(err),
		)
		return fmt.Errorf("marshal error: %w", err)
	}

	if err := c.client.Set(ctx, key, jsonData, ttl).Err(); err != nil {
		c.logger.Error("failed to set cache",
			zap.String("key", key),
			zap.Duration("ttl", ttl),
			zap.Error(err),
		)
		return fmt.Errorf("redis set error: %w", err)
	}

	c.logger.Debug("successfully set cache",
		zap.String("key", key),
		zap.Duration("ttl", ttl),
		zap.Int("data_size", len(jsonData)),
	)
	return nil
}

func (c *EventCorrelationCache) Delete(ctx context.Context, key string) error {
	if err := c.client.Del(ctx, key).Err(); err != nil {
		c.logger.Error("failed to delete from cache",
			zap.String("key", key),
			zap.Error(err),
		)
		return fmt.Errorf("redis delete error: %w", err)
	}

	c.logger.Debug("successfully deleted from cache", zap.String("key", key))
	return nil
}

func (c *EventCorrelationCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		c.logger.Error("cache health check failed", zap.Error(err))
		return err
	}
	return nil
}

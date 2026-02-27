package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/database-performance/model"
)

type DatabasePerformanceCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewDatabasePerformanceCache(client *redis.Client, logger *zap.Logger) *DatabasePerformanceCache {
	return &DatabasePerformanceCache{
		client: client,
		logger: logger,
	}
}

func (c *DatabasePerformanceCache) Get(ctx context.Context, key string) (*model.DatabasePerformanceData, bool) {
	val, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, false
	}
	if err != nil {
		c.logger.Error("redis get error", zap.Error(err), zap.String("key", key))
		return nil, false
	}

	var data model.DatabasePerformanceData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		c.logger.Error("failed to unmarshal cached data",
			zap.Error(err),
			zap.String("key", key),
		)
		return nil, false
	}

	return &data, true
}

func (c *DatabasePerformanceCache) Set(ctx context.Context, key string, data *model.DatabasePerformanceData, ttl time.Duration) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		c.logger.Error("failed to marshal data for cache",
			zap.Error(err),
			zap.String("key", key),
		)
		return err
	}

	if err := c.client.Set(ctx, key, jsonData, ttl).Err(); err != nil {
		c.logger.Error("failed to set cache",
			zap.Error(err),
			zap.String("key", key),
			zap.Duration("ttl", ttl),
		)
		return err
	}

	return nil
}

func (c *DatabasePerformanceCache) Delete(ctx context.Context, key string) error {
	if err := c.client.Del(ctx, key).Err(); err != nil {
		c.logger.Error("failed to delete cache key",
			zap.Error(err),
			zap.String("key", key),
		)
		return err
	}
	return nil
}

func (c *DatabasePerformanceCache) DeletePattern(ctx context.Context, pattern string) error {
	iter := c.client.Scan(ctx, 0, pattern, 0).Iterator()
	var keys []string

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		c.logger.Error("failed to scan cache keys",
			zap.Error(err),
			zap.String("pattern", pattern),
		)
		return err
	}

	if len(keys) > 0 {
		if err := c.client.Del(ctx, keys...).Err(); err != nil {
			c.logger.Error("failed to delete cache keys",
				zap.Error(err),
				zap.Int("key_count", len(keys)),
			)
			return err
		}
		c.logger.Info("deleted cache keys",
			zap.String("pattern", pattern),
			zap.Int("key_count", len(keys)),
		)
	}

	return nil
}

func (c *DatabasePerformanceCache) HealthCheck(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

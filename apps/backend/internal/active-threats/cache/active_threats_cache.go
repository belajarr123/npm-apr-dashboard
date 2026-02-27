package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/active-threats/model"
)

type ActiveThreatsCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewActiveThreatsCache(client *redis.Client, logger *zap.Logger) *ActiveThreatsCache {
	return &ActiveThreatsCache{
		client: client,
		logger: logger,
	}
}

// Get mengambil data dari cache
func (c *ActiveThreatsCache) Get(ctx context.Context, key string) (*model.ActiveThreatsData, bool) {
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

	var data model.ActiveThreatsData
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

// Set menyimpan data ke cache dengan TTL
func (c *ActiveThreatsCache) Set(ctx context.Context, key string, data *model.ActiveThreatsData, ttl time.Duration) error {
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

// Delete menghapus data dari cache
func (c *ActiveThreatsCache) Delete(ctx context.Context, key string) error {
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

// HealthCheck memeriksa koneksi Redis
func (c *ActiveThreatsCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		c.logger.Error("cache health check failed", zap.Error(err))
		return err
	}
	return nil
}

// InvalidatePattern menghapus semua key yang match dengan pattern
func (c *ActiveThreatsCache) InvalidatePattern(ctx context.Context, pattern string) error {
	iter := c.client.Scan(ctx, 0, pattern, 0).Iterator()
	var keys []string
	
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	
	if err := iter.Err(); err != nil {
		c.logger.Error("failed to scan cache keys",
			zap.String("pattern", pattern),
			zap.Error(err),
		)
		return fmt.Errorf("scan error: %w", err)
	}

	if len(keys) > 0 {
		if err := c.client.Del(ctx, keys...).Err(); err != nil {
			c.logger.Error("failed to delete cache keys",
				zap.String("pattern", pattern),
				zap.Int("key_count", len(keys)),
				zap.Error(err),
			)
			return fmt.Errorf("delete error: %w", err)
		}
		c.logger.Info("invalidated cache keys",
			zap.String("pattern", pattern),
			zap.Int("key_count", len(keys)),
		)
	}

	return nil
}

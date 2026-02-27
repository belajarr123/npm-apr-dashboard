package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/overview/model"
)

type OverviewCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewOverviewCache(client *redis.Client, logger *zap.Logger) *OverviewCache {
	return &OverviewCache{
		client: client,
		logger: logger,
	}
}

func (c *OverviewCache) Get(ctx context.Context, key string) (*model.Overview, bool) {
	val, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		// Cache miss - this is normal, not an error
		c.logger.Debug("cache miss", zap.String("key", key))
		return nil, false
	} else if err != nil {
		// Perbaikan: Log error tapi jangan crash aplikasi
		c.logger.Warn("redis get error",
			zap.String("key", key),
			zap.Error(err),
		)
		return nil, false
	}

	var data model.Overview
	if err := json.Unmarshal(val, &data); err != nil {
		// Perbaikan: Log jika ada corrupted data di cache
		c.logger.Warn("failed to unmarshal cached data",
			zap.String("key", key),
			zap.Error(err),
		)
		// Optionally delete corrupted cache entry
		c.Delete(ctx, key)
		return nil, false
	}

	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *OverviewCache) Set(ctx context.Context, key string, data *model.Overview, ttl time.Duration) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		c.logger.Error("failed to marshal data for cache",
			zap.String("key", key),
			zap.Error(err),
		)
		return fmt.Errorf("marshal error: %w", err)
	}

	if err := c.client.Set(ctx, key, bytes, ttl).Err(); err != nil {
		c.logger.Error("failed to set cache",
			zap.String("key", key),
			zap.Duration("ttl", ttl),
			zap.Error(err),
		)
		return fmt.Errorf("redis set error: %w", err)
	}

	c.logger.Debug("cache set successfully",
		zap.String("key", key),
		zap.Duration("ttl", ttl),
		zap.Int("size_bytes", len(bytes)),
	)
	return nil
}

// Perbaikan: Tambahkan method Delete untuk menghapus cache yang corrupted atau expired
func (c *OverviewCache) Delete(ctx context.Context, key string) error {
	if err := c.client.Del(ctx, key).Err(); err != nil {
		c.logger.Warn("failed to delete cache key",
			zap.String("key", key),
			zap.Error(err),
		)
		return fmt.Errorf("redis delete error: %w", err)
	}

	c.logger.Debug("cache key deleted", zap.String("key", key))
	return nil
}

// Perbaikan: Tambahkan method untuk check connection ke Redis
func (c *OverviewCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		c.logger.Error("redis health check failed", zap.Error(err))
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

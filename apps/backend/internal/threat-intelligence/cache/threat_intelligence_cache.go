package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/threat-intelligence/model"
)

type ThreatIntelligenceCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewThreatIntelligenceCache(client *redis.Client, logger *zap.Logger) *ThreatIntelligenceCache {
	return &ThreatIntelligenceCache{
		client: client,
		logger: logger,
	}
}

func (c *ThreatIntelligenceCache) Get(ctx context.Context, key string) (*model.ThreatIntelligenceData, bool) {
	val, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		c.logger.Debug("cache miss", zap.String("key", key))
		return nil, false
	} else if err != nil {
		c.logger.Warn("redis get error",
			zap.String("key", key),
			zap.Error(err),
		)
		return nil, false
	}

	var data model.ThreatIntelligenceData
	if err := json.Unmarshal(val, &data); err != nil {
		c.logger.Warn("failed to unmarshal cached data",
			zap.String("key", key),
			zap.Error(err),
		)
		c.Delete(ctx, key)
		return nil, false
	}

	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *ThreatIntelligenceCache) Set(ctx context.Context, key string, data *model.ThreatIntelligenceData, ttl time.Duration) error {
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

func (c *ThreatIntelligenceCache) Delete(ctx context.Context, key string) error {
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

func (c *ThreatIntelligenceCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		c.logger.Error("redis health check failed", zap.Error(err))
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

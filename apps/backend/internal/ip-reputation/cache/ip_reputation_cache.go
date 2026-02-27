package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/ip-reputation/model"
)

type IPReputationCache interface {
	Get(ctx context.Context, filters model.IPReputationFilters) (*model.IPReputationData, error)
	Set(ctx context.Context, filters model.IPReputationFilters, data *model.IPReputationData) error
	Clear(ctx context.Context) error
}

type ipReputationCache struct {
	redisClient *redis.Client
	logger      *zap.Logger
	ttl         time.Duration
}

func NewIPReputationCache(redisClient *redis.Client, logger *zap.Logger) IPReputationCache {
	return &ipReputationCache{
		redisClient: redisClient,
		logger:      logger,
		ttl:         2 * time.Minute, // Cache for 2 minutes
	}
}

func (c *ipReputationCache) Get(ctx context.Context, filters model.IPReputationFilters) (*model.IPReputationData, error) {
	key := c.buildKey(filters)

	val, err := c.redisClient.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("cache miss")
		}
		c.logger.Error("failed to get from cache", zap.Error(err))
		return nil, err
	}

	var data model.IPReputationData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		c.logger.Error("failed to unmarshal cached data", zap.Error(err))
		return nil, err
	}

	return &data, nil
}

func (c *ipReputationCache) Set(ctx context.Context, filters model.IPReputationFilters, data *model.IPReputationData) error {
	key := c.buildKey(filters)

	jsonData, err := json.Marshal(data)
	if err != nil {
		c.logger.Error("failed to marshal data", zap.Error(err))
		return err
	}

	err = c.redisClient.Set(ctx, key, jsonData, c.ttl).Err()
	if err != nil {
		c.logger.Error("failed to set cache", zap.Error(err))
		return err
	}

	return nil
}

func (c *ipReputationCache) Clear(ctx context.Context) error {
	pattern := "ip_reputation:*"

	iter := c.redisClient.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		if err := c.redisClient.Del(ctx, iter.Val()).Err(); err != nil {
			c.logger.Error("failed to delete cache key", zap.String("key", iter.Val()), zap.Error(err))
			return err
		}
	}

	if err := iter.Err(); err != nil {
		c.logger.Error("failed to scan cache keys", zap.Error(err))
		return err
	}

	return nil
}

func (c *ipReputationCache) buildKey(filters model.IPReputationFilters) string {
	return fmt.Sprintf("ip_reputation:%s:%s:%s",
		filters.ReputationScore,
		filters.ThreatCategory,
		filters.Country,
	)
}
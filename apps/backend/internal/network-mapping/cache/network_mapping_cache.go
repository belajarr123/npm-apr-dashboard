package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/network-mapping/model"
)

type NetworkMappingCache interface {
	Get(ctx context.Context, filters model.NetworkFilters) (*model.NetworkMappingData, error)
	Set(ctx context.Context, filters model.NetworkFilters, data *model.NetworkMappingData) error
	Clear(ctx context.Context) error
}

type networkMappingCache struct {
	redisClient *redis.Client
	logger      *zap.Logger
	ttl         time.Duration
}

func NewNetworkMappingCache(redisClient *redis.Client, logger *zap.Logger) NetworkMappingCache {
	return &networkMappingCache{
		redisClient: redisClient,
		logger:      logger,
		ttl:         2 * time.Minute, // Cache for 2 minutes
	}
}

func (c *networkMappingCache) Get(ctx context.Context, filters model.NetworkFilters) (*model.NetworkMappingData, error) {
	key := c.buildKey(filters)

	val, err := c.redisClient.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("cache miss")
		}
		c.logger.Error("failed to get from cache", zap.Error(err))
		return nil, err
	}

	var data model.NetworkMappingData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		c.logger.Error("failed to unmarshal cached data", zap.Error(err))
		return nil, err
	}

	return &data, nil
}

func (c *networkMappingCache) Set(ctx context.Context, filters model.NetworkFilters, data *model.NetworkMappingData) error {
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

func (c *networkMappingCache) Clear(ctx context.Context) error {
	pattern := "network_mapping:*"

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

func (c *networkMappingCache) buildKey(filters model.NetworkFilters) string {
	return fmt.Sprintf("network_mapping:%s:%s:%s",
		filters.DeviceType,
		filters.Status,
		filters.Subnet,
	)
}

package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"backend/internal/error-rate/model"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type ErrorRateCache interface {
	GetErrorRateData(ctx context.Context, timeRange model.TimeRange) (*model.ErrorRateData, error)
	SetErrorRateData(ctx context.Context, timeRange model.TimeRange, data *model.ErrorRateData) error
	InvalidateErrorRateData(ctx context.Context, timeRange model.TimeRange) error
}

type errorRateCacheImpl struct {
	client *redis.Client
	logger *zap.Logger
	ttl    time.Duration
}

func NewErrorRateCache(client *redis.Client, logger *zap.Logger) ErrorRateCache {
	return &errorRateCacheImpl{
		client: client,
		logger: logger,
		ttl:    2 * time.Minute, // Cache for 2 minutes
	}
}

func (c *errorRateCacheImpl) cacheKey(timeRange model.TimeRange) string {
	return fmt.Sprintf("error_rate:data:%s", timeRange)
}

func (c *errorRateCacheImpl) GetErrorRateData(ctx context.Context, timeRange model.TimeRange) (*model.ErrorRateData, error) {
	key := c.cacheKey(timeRange)
	
	val, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		c.logger.Debug("cache miss", zap.String("key", key))
		return nil, nil
	}
	if err != nil {
		c.logger.Error("cache get error", zap.Error(err), zap.String("key", key))
		return nil, err
	}

	var data model.ErrorRateData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		c.logger.Error("cache unmarshal error", zap.Error(err))
		return nil, err
	}

	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, nil
}

func (c *errorRateCacheImpl) SetErrorRateData(ctx context.Context, timeRange model.TimeRange, data *model.ErrorRateData) error {
	key := c.cacheKey(timeRange)
	
	jsonData, err := json.Marshal(data)
	if err != nil {
		c.logger.Error("cache marshal error", zap.Error(err))
		return err
	}

	if err := c.client.Set(ctx, key, jsonData, c.ttl).Err(); err != nil {
		c.logger.Error("cache set error", zap.Error(err), zap.String("key", key))
		return err
	}

	c.logger.Debug("cache set", zap.String("key", key), zap.Duration("ttl", c.ttl))
	return nil
}

func (c *errorRateCacheImpl) InvalidateErrorRateData(ctx context.Context, timeRange model.TimeRange) error {
	key := c.cacheKey(timeRange)
	
	if err := c.client.Del(ctx, key).Err(); err != nil {
		c.logger.Error("cache delete error", zap.Error(err), zap.String("key", key))
		return err
	}

	c.logger.Debug("cache invalidated", zap.String("key", key))
	return nil
}
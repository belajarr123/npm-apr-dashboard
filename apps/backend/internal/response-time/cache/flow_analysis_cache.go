package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"backend/internal/flow-analysis/model"
)

const (
	FlowAnalysisCacheTTL = 30 * time.Second
	flowAnalysisCacheKey = "flow_analysis:%s" // flow_analysis:1h, flow_analysis:24h, etc.
)

type FlowAnalysisCache struct {
	redis  *redis.Client
	logger *zap.Logger
}

func NewFlowAnalysisCache(redis *redis.Client, logger *zap.Logger) *FlowAnalysisCache {
	return &FlowAnalysisCache{
		redis:  redis,
		logger: logger,
	}
}

func (c *FlowAnalysisCache) Get(ctx context.Context, timeRange model.TimeRange) (*model.FlowAnalysisData, error) {
	key := fmt.Sprintf(flowAnalysisCacheKey, timeRange)
	
	val, err := c.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil // Cache miss
	}
	if err != nil {
		c.logger.Error("Failed to get from cache", zap.Error(err), zap.String("key", key))
		return nil, err
	}

	var data model.FlowAnalysisData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		c.logger.Error("Failed to unmarshal cached data", zap.Error(err))
		return nil, err
	}

	c.logger.Debug("Cache hit", zap.String("key", key))
	return &data, nil
}

func (c *FlowAnalysisCache) Set(ctx context.Context, timeRange model.TimeRange, data *model.FlowAnalysisData) error {
	key := fmt.Sprintf(flowAnalysisCacheKey, timeRange)
	
	jsonData, err := json.Marshal(data)
	if err != nil {
		c.logger.Error("Failed to marshal data", zap.Error(err))
		return err
	}

	if err := c.redis.Set(ctx, key, jsonData, FlowAnalysisCacheTTL).Err(); err != nil {
		c.logger.Error("Failed to set cache", zap.Error(err), zap.String("key", key))
		return err
	}

	c.logger.Debug("Cache set", zap.String("key", key), zap.Duration("ttl", FlowAnalysisCacheTTL))
	return nil
}

func (c *FlowAnalysisCache) Invalidate(ctx context.Context, timeRange model.TimeRange) error {
	key := fmt.Sprintf(flowAnalysisCacheKey, timeRange)
	
	if err := c.redis.Del(ctx, key).Err(); err != nil {
		c.logger.Error("Failed to invalidate cache", zap.Error(err), zap.String("key", key))
		return err
	}

	c.logger.Info("Cache invalidated", zap.String("key", key))
	return nil
}

func (c *FlowAnalysisCache) InvalidateAll(ctx context.Context) error {
	pattern := "flow_analysis:*"
	
	keys, err := c.redis.Keys(ctx, pattern).Result()
	if err != nil {
		c.logger.Error("Failed to get cache keys", zap.Error(err))
		return err
	}

	if len(keys) > 0 {
		if err := c.redis.Del(ctx, keys...).Err(); err != nil {
			c.logger.Error("Failed to delete cache keys", zap.Error(err))
			return err
		}
		c.logger.Info("All cache invalidated", zap.Int("count", len(keys)))
	}

	return nil
}

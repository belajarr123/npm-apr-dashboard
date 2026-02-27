package cache

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/throughput_detail/model"
)

// TTL pendek karena flow data real-time
const cacheTTL = 10 * time.Second

type ThroughputDetailCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewThroughputDetailCache(client *redis.Client, logger *zap.Logger) *ThroughputDetailCache {
	return &ThroughputDetailCache{client: client, logger: logger}
}

func buildCacheKey(req model.ThroughputDetailRequest) string {
	raw := fmt.Sprintf("tp:%s|%s|%s|%s|%s|%d|%d|%d",
		req.TimeRange, req.Search, req.Interface,
		req.Protocol, req.Direction, req.ThresholdMbps,
		req.Page, req.PageSize,
	)
	hash := md5.Sum([]byte(raw))
	return fmt.Sprintf("throughput_detail:%x", hash)
}

func (c *ThroughputDetailCache) Get(ctx context.Context, req model.ThroughputDetailRequest) (*model.ThroughputDetailResponse, bool) {
	key := buildCacheKey(req)
	val, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		c.logger.Debug("cache miss", zap.String("key", key))
		return nil, false
	}
	if err != nil {
		c.logger.Warn("redis get error", zap.String("key", key), zap.Error(err))
		return nil, false
	}
	var data model.ThroughputDetailResponse
	if err := json.Unmarshal(val, &data); err != nil {
		c.logger.Warn("unmarshal cache error", zap.Error(err))
		_ = c.client.Del(ctx, key)
		return nil, false
	}
	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *ThroughputDetailCache) Set(ctx context.Context, req model.ThroughputDetailRequest, data *model.ThroughputDetailResponse) error {
	key := buildCacheKey(req)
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

func (c *ThroughputDetailCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

package cache

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/response_time_detail/model"
)

const cacheTTL = 15 * time.Second

type ResponseTimeCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewResponseTimeCache(client *redis.Client, logger *zap.Logger) *ResponseTimeCache {
	return &ResponseTimeCache{client: client, logger: logger}
}

func buildCacheKey(req model.ResponseTimeRequest) string {
	raw := fmt.Sprintf("rt:%s|%s|%s|%s|%s|%s|%d|%d",
		req.TimeRange, req.Search, req.Method,
		req.StatusCode, req.Service, req.Latency,
		req.Page, req.PageSize,
	)
	hash := md5.Sum([]byte(raw))
	return fmt.Sprintf("response_time:%x", hash)
}

func (c *ResponseTimeCache) Get(ctx context.Context, req model.ResponseTimeRequest) (*model.ResponseTimeResponse, bool) {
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
	var data model.ResponseTimeResponse
	if err := json.Unmarshal(val, &data); err != nil {
		c.logger.Warn("unmarshal cache error", zap.Error(err))
		_ = c.client.Del(ctx, key)
		return nil, false
	}
	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *ResponseTimeCache) Set(ctx context.Context, req model.ResponseTimeRequest, data *model.ResponseTimeResponse) error {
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

func (c *ResponseTimeCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

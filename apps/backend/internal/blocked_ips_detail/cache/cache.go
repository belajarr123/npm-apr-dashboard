package cache

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/blocked_ips_detail/model"
)

// TTL cukup singkat — blocked list bisa berubah kapan saja
const cacheTTL = 15 * time.Second

type BlockedIPsDetailCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewBlockedIPsDetailCache(client *redis.Client, logger *zap.Logger) *BlockedIPsDetailCache {
	return &BlockedIPsDetailCache{client: client, logger: logger}
}

func buildCacheKey(req model.BlockedIPRequest) string {
	raw := fmt.Sprintf("bip:%s|%s|%s|%s|%d|%s|%d|%d",
		req.TimeRange, req.Search, req.Source,
		req.Expires, req.ScoreMin, req.Country,
		req.Page, req.PageSize,
	)
	hash := md5.Sum([]byte(raw))
	return fmt.Sprintf("blocked_ips_detail:%x", hash)
}

func (c *BlockedIPsDetailCache) Get(ctx context.Context, req model.BlockedIPRequest) (*model.BlockedIPResponse, bool) {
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
	var data model.BlockedIPResponse
	if err := json.Unmarshal(val, &data); err != nil {
		c.logger.Warn("unmarshal cache error", zap.Error(err))
		_ = c.client.Del(ctx, key)
		return nil, false
	}
	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *BlockedIPsDetailCache) Set(ctx context.Context, req model.BlockedIPRequest, data *model.BlockedIPResponse) error {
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

func (c *BlockedIPsDetailCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

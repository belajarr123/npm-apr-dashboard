package cache

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/unique_ips_detail/model"
)

// TTL agak panjang karena aggregation berat, tapi data tidak terlalu real-time
const cacheTTL = 30 * time.Second

type UniqueIPsDetailCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewUniqueIPsDetailCache(client *redis.Client, logger *zap.Logger) *UniqueIPsDetailCache {
	return &UniqueIPsDetailCache{client: client, logger: logger}
}

func buildCacheKey(req model.UniqueIPRequest) string {
	raw := fmt.Sprintf("uip:%s|%s|%s|%s|%s|%v|%v|%d|%d",
		req.TimeRange, req.Search, req.Classification,
		req.Direction, req.Country,
		req.InternalOnly, req.ExternalOnly,
		req.Page, req.PageSize,
	)
	hash := md5.Sum([]byte(raw))
	return fmt.Sprintf("unique_ips_detail:%x", hash)
}

func (c *UniqueIPsDetailCache) Get(ctx context.Context, req model.UniqueIPRequest) (*model.UniqueIPResponse, bool) {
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
	var data model.UniqueIPResponse
	if err := json.Unmarshal(val, &data); err != nil {
		c.logger.Warn("unmarshal cache error", zap.Error(err))
		_ = c.client.Del(ctx, key)
		return nil, false
	}
	c.logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func (c *UniqueIPsDetailCache) Set(ctx context.Context, req model.UniqueIPRequest, data *model.UniqueIPResponse) error {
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

func (c *UniqueIPsDetailCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

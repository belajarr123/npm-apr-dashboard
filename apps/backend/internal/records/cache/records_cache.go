package cache

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/records/model"
)

const (
	cachePrefix = "records:"
	defaultTTL  = 15 * time.Second // records lebih sering berubah → TTL pendek
)

type RecordsCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewRecordsCache(client *redis.Client, logger *zap.Logger) *RecordsCache {
	return &RecordsCache{client: client, logger: logger}
}

// cacheKey menghasilkan key unik berdasarkan request parameters
func (c *RecordsCache) cacheKey(req model.RecordsRequest) string {
	data, _ := json.Marshal(req)
	hash := md5.Sum(data)
	return fmt.Sprintf("%s%x", cachePrefix, hash)
}

func (c *RecordsCache) Get(ctx context.Context, req model.RecordsRequest) (*model.RecordsResponse, bool) {
	key := c.cacheKey(req)
	val, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, false
	}
	if err != nil {
		c.logger.Warn("redis get error", zap.String("key", key), zap.Error(err))
		return nil, false
	}

	var data model.RecordsResponse
	if err := json.Unmarshal(val, &data); err != nil {
		c.logger.Warn("failed to unmarshal cached records", zap.Error(err))
		c.client.Del(ctx, key)
		return nil, false
	}

	c.logger.Debug("records cache hit", zap.String("key", key))
	return &data, true
}

func (c *RecordsCache) Set(ctx context.Context, req model.RecordsRequest, data *model.RecordsResponse) error {
	key := c.cacheKey(req)
	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal records for cache: %w", err)
	}

	if err := c.client.Set(ctx, key, b, defaultTTL).Err(); err != nil {
		return fmt.Errorf("redis set error: %w", err)
	}

	c.logger.Debug("records cached", zap.String("key", key), zap.Duration("ttl", defaultTTL))
	return nil
}

func (c *RecordsCache) HealthCheck(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

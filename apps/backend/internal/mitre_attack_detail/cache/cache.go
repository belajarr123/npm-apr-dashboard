package cache

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"backend/internal/mitre_attack_detail/model"
)

const matrixTTL = 30 * time.Second // matrix lebih berat, cache lebih lama
const alertsTTL = 15 * time.Second

type MitreAttackCache struct {
	client *redis.Client
	logger *zap.Logger
}

func NewMitreAttackCache(client *redis.Client, logger *zap.Logger) *MitreAttackCache {
	return &MitreAttackCache{client: client, logger: logger}
}

func matrixKey(req model.MitreAttackRequest) string {
	raw := fmt.Sprintf("mitre:matrix:%s|%s|%s|%s", req.TimeRange, req.TacticID, req.Search, req.Source)
	h := md5.Sum([]byte(raw))
	return fmt.Sprintf("mitre_matrix:%x", h)
}

func alertsKey(req model.MitreAlertsRequest) string {
	raw := fmt.Sprintf("mitre:alerts:%s|%s|%d|%d", req.TimeRange, req.TechniqueID, req.Page, req.PageSize)
	h := md5.Sum([]byte(raw))
	return fmt.Sprintf("mitre_alerts:%x", h)
}

func (c *MitreAttackCache) GetMatrix(ctx context.Context, req model.MitreAttackRequest) (*model.MitreAttackResponse, bool) {
	return getJSON[model.MitreAttackResponse](ctx, c.client, matrixKey(req), c.logger)
}

func (c *MitreAttackCache) SetMatrix(ctx context.Context, req model.MitreAttackRequest, data *model.MitreAttackResponse) error {
	return setJSON(ctx, c.client, matrixKey(req), data, matrixTTL, c.logger)
}

func (c *MitreAttackCache) GetAlerts(ctx context.Context, req model.MitreAlertsRequest) (*model.MitreAlertsResponse, bool) {
	return getJSON[model.MitreAlertsResponse](ctx, c.client, alertsKey(req), c.logger)
}

func (c *MitreAttackCache) SetAlerts(ctx context.Context, req model.MitreAlertsRequest, data *model.MitreAlertsResponse) error {
	return setJSON(ctx, c.client, alertsKey(req), data, alertsTTL, c.logger)
}

func (c *MitreAttackCache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}

// ─── generic helpers ─────────────────────────────────────────

func getJSON[T any](ctx context.Context, client *redis.Client, key string, logger *zap.Logger) (*T, bool) {
	val, err := client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		logger.Debug("cache miss", zap.String("key", key))
		return nil, false
	}
	if err != nil {
		logger.Warn("redis get error", zap.String("key", key), zap.Error(err))
		return nil, false
	}
	var data T
	if err := json.Unmarshal(val, &data); err != nil {
		logger.Warn("unmarshal error", zap.String("key", key), zap.Error(err))
		_ = client.Del(ctx, key)
		return nil, false
	}
	logger.Debug("cache hit", zap.String("key", key))
	return &data, true
}

func setJSON(ctx context.Context, client *redis.Client, key string, data any, ttl time.Duration, logger *zap.Logger) error {
	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	if err := client.Set(ctx, key, b, ttl).Err(); err != nil {
		logger.Warn("redis set error", zap.String("key", key), zap.Error(err))
		return fmt.Errorf("redis set: %w", err)
	}
	return nil
}

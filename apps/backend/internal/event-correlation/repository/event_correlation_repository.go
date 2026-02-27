package repository

import (
	"context"
	"backend/internal/event-correlation/model"
)

type EventCorrelationRepository interface {
	GetCorrelationStats(ctx context.Context) (*model.CorrelationStats, error)
	GetCorrelationTimeline(ctx context.Context, days int) ([]model.CorrelationTimelinePoint, error)
	GetCorrelatedIncidents(ctx context.Context, limit int, severity, status string) ([]model.CorrelatedIncident, error)
	GetTopCorrelationRules(ctx context.Context, limit int) ([]model.CorrelationRule, error)
	GetAttackPatterns(ctx context.Context, limit int) ([]model.AttackPattern, error)
	GetSeverityBreakdown(ctx context.Context) ([]model.SeverityBreakdown, error)
	GetConfidenceDistribution(ctx context.Context) ([]model.ConfidenceDistribution, error)
}

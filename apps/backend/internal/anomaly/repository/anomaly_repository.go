package repository

import (
	"context"
	"backend/internal/anomaly/model"
)

type AnomalyRepository interface {
	GetAnomalyStats(ctx context.Context) (*model.AnomalyStats, error)
	GetDetectedAnomalies(ctx context.Context, filters model.AnomalyFilters, limit int) ([]model.DetectedAnomaly, error)
	GetAnomalyTimeline(ctx context.Context, hours int) ([]model.AnomalyTimeline, error)
	GetTypeDistribution(ctx context.Context) ([]model.AnomalyTypeCount, error)
	GetMLMetrics(ctx context.Context) (*model.MLModelMetrics, error)
	GetHostAnalysis(ctx context.Context, limit int) ([]model.HostAnomalyCount, error)
}

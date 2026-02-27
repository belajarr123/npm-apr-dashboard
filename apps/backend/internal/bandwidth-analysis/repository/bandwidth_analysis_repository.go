package repository

import (
	"context"
	"backend/internal/bandwidth-analysis/model"
)

type BandwidthAnalysisRepository interface {
	GetBandwidthAnalysis(ctx context.Context, tr model.TimeRange) (*model.BandwidthAnalysisData, error)
}

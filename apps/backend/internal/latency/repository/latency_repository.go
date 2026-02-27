package repository

import (
	"context"
	"backend/internal/latency/model"
)

type LatencyRepository interface {
	GetLatencyData(ctx context.Context, tr model.TimeRange) (*model.LatencyData, error)
}
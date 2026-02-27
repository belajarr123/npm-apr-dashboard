package repository

import (
	"context"
	"backend/internal/model"
)

type ForensicsRepository interface {
	GetForensicsData(ctx context.Context, timeRange model.TimeRange) (*model.ForensicsData, error)
}

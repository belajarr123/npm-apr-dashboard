package repository

import (
	"context"

	"backend/internal/overview/model"
)

type OverviewRepository interface {
	GetOverviewData(ctx context.Context) (*model.Overview, error)
}
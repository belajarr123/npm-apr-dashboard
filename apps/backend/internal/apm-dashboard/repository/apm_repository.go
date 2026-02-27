package repository

import (
	"context"
	"backend/internal/apm-dashboard/model"
)

type APMRepositoryInterface interface {
	GetAPMDashboard(ctx context.Context) (*model.APMDashboard, error)
}

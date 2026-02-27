package repository

import (
	"context"
	"backend/internal/active-incidents/model"
)

type ActiveIncidentRepository interface {
	GetActiveIncidentData(ctx context.Context, filters map[string]string) (*model.ActiveIncidentData, error)
}

package repository

import (
	"context"
	"backend/internal/mitre-attack/model"
)

type MitreAttackRepository interface {
	GetStats(ctx context.Context, tr model.TimeRange) (*model.MitreStats, error)
	GetTacticsMatrix(ctx context.Context, tr model.TimeRange) ([]model.TacticColumn, error)
	GetTopTechniques(ctx context.Context, tr model.TimeRange) ([]model.Technique, error)
	GetTechniqueTrends(ctx context.Context, tr model.TimeRange) ([]model.TechniqueTrend, error)
	GetTechniqueDetails(ctx context.Context, tr model.TimeRange) ([]model.TechniqueDetail, error)
	GetMitigations(ctx context.Context, tr model.TimeRange) ([]model.Mitigation, error)
}

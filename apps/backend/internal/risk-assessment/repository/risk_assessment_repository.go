package repository

import (
	"context"
	"backend/internal/risk-assessment/model"
)

type RiskAssessmentRepository interface {
	GetRiskStats(ctx context.Context) (*model.RiskStats, error)
	GetTopRisks(ctx context.Context, limit int, severity string, category string) ([]model.Risk, error)
	GetRiskHeatmap(ctx context.Context) ([]model.RiskHeatmapCell, error)
	GetRiskCategories(ctx context.Context) ([]model.RiskCategory, error)
	GetRiskTrends(ctx context.Context, months int) ([]model.RiskTrend, error)
	GetTreatmentPlans(ctx context.Context) ([]model.RiskTreatmentPlan, error)
	GetComplianceMetrics(ctx context.Context) ([]model.ComplianceMetric, error)
	SearchRisks(ctx context.Context, query string, limit int) ([]model.Risk, error)
}

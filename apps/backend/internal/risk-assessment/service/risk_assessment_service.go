package service

import (
	"context"
	"time"

	"backend/internal/risk-assessment/model"
	"backend/internal/risk-assessment/repository"
)

type RiskAssessmentService struct {
	repo repository.RiskAssessmentRepository
}

func NewRiskAssessmentService(repo repository.RiskAssessmentRepository) *RiskAssessmentService {
	return &RiskAssessmentService{
		repo: repo,
	}
}

// GetAllData retrieves all risk assessment data
func (s *RiskAssessmentService) GetAllData(ctx context.Context) (*model.RiskAssessmentData, error) {
	stats, err := s.repo.GetRiskStats(ctx)
	if err != nil {
		return nil, err
	}

	topRisks, err := s.repo.GetTopRisks(ctx, 20, "", "")
	if err != nil {
		return nil, err
	}

	riskHeatmap, err := s.repo.GetRiskHeatmap(ctx)
	if err != nil {
		return nil, err
	}

	riskCategories, err := s.repo.GetRiskCategories(ctx)
	if err != nil {
		return nil, err
	}

	riskTrends, err := s.repo.GetRiskTrends(ctx, 6)
	if err != nil {
		return nil, err
	}

	treatmentPlans, err := s.repo.GetTreatmentPlans(ctx)
	if err != nil {
		return nil, err
	}

	complianceMetrics, err := s.repo.GetComplianceMetrics(ctx)
	if err != nil {
		return nil, err
	}

	data := &model.RiskAssessmentData{
		Stats:             *stats,
		TopRisks:          topRisks,
		RiskHeatmap:       riskHeatmap,
		RiskCategories:    riskCategories,
		RiskTrends:        riskTrends,
		TreatmentPlans:    treatmentPlans,
		ComplianceMetrics: complianceMetrics,
		LastUpdate:        time.Now(),
	}

	return data, nil
}

// GetRiskStats retrieves risk statistics
func (s *RiskAssessmentService) GetRiskStats(ctx context.Context) (*model.RiskStats, error) {
	return s.repo.GetRiskStats(ctx)
}

// GetTopRisks retrieves top risks with filtering
func (s *RiskAssessmentService) GetTopRisks(ctx context.Context, limit int, severity string, category string) ([]model.Risk, error) {
	return s.repo.GetTopRisks(ctx, limit, severity, category)
}

// GetRiskHeatmap retrieves risk heatmap
func (s *RiskAssessmentService) GetRiskHeatmap(ctx context.Context) ([]model.RiskHeatmapCell, error) {
	return s.repo.GetRiskHeatmap(ctx)
}

// GetRiskCategories retrieves risk categories
func (s *RiskAssessmentService) GetRiskCategories(ctx context.Context) ([]model.RiskCategory, error) {
	return s.repo.GetRiskCategories(ctx)
}

// GetRiskTrends retrieves risk trends
func (s *RiskAssessmentService) GetRiskTrends(ctx context.Context, months int) ([]model.RiskTrend, error) {
	return s.repo.GetRiskTrends(ctx, months)
}

// GetTreatmentPlans retrieves treatment plans
func (s *RiskAssessmentService) GetTreatmentPlans(ctx context.Context) ([]model.RiskTreatmentPlan, error) {
	return s.repo.GetTreatmentPlans(ctx)
}

// GetComplianceMetrics retrieves compliance metrics
func (s *RiskAssessmentService) GetComplianceMetrics(ctx context.Context) ([]model.ComplianceMetric, error) {
	return s.repo.GetComplianceMetrics(ctx)
}

// SearchRisks searches risks
func (s *RiskAssessmentService) SearchRisks(ctx context.Context, query string, limit int) ([]model.Risk, error) {
	return s.repo.SearchRisks(ctx, query, limit)
}

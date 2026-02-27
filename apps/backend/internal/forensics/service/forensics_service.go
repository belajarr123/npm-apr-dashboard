package service

import (
	"context"
	"time"

	"backend/internal/forensics/model"
	"backend/internal/forensics/repository"
)

type ForensicsService interface {
	GetForensicsData(ctx context.Context, tr model.TimeRange, caseID string, evidenceID string) (*model.ForensicsData, error)
}

type ForensicsServiceImpl struct {
	repo repository.ForensicsRepository
}

func NewForensicsService(repo repository.ForensicsRepository) ForensicsService {
	return &ForensicsServiceImpl{repo: repo}
}

func (s *ForensicsServiceImpl) GetForensicsData(ctx context.Context, tr model.TimeRange, caseID string, evidenceID string) (*model.ForensicsData, error) {
	stats, err := s.repo.GetStats(ctx, tr)
	if err != nil {
		return nil, err
	}

	activeInvestigations, err := s.repo.GetActiveInvestigations(ctx, tr, 10)
	if err != nil {
		return nil, err
	}

	evidenceRepository, err := s.repo.GetEvidenceRepository(ctx, tr, 10)
	if err != nil {
		return nil, err
	}

	evidenceTypeDistribution, err := s.repo.GetEvidenceTypeDistribution(ctx, tr)
	if err != nil {
		return nil, err
	}

	forensicTools, err := s.repo.GetForensicTools(ctx)
	if err != nil {
		return nil, err
	}

	// Default to first case if not specified
	if caseID == "" && len(activeInvestigations) > 0 {
		caseID = activeInvestigations[0].CaseID
	}

	timeline, err := s.repo.GetTimeline(ctx, caseID)
	if err != nil {
		return nil, err
	}

	// Default to first evidence if not specified
	if evidenceID == "" && len(evidenceRepository) > 0 {
		evidenceID = evidenceRepository[0].EvidenceID
	}

	chainOfCustody, err := s.repo.GetChainOfCustody(ctx, evidenceID)
	if err != nil {
		return nil, err
	}

	analysisProgress, err := s.repo.GetAnalysisProgress(ctx, caseID)
	if err != nil {
		return nil, err
	}

	return &model.ForensicsData{
		Stats:                    *stats,
		ActiveInvestigations:     activeInvestigations,
		EvidenceRepository:       evidenceRepository,
		EvidenceTypeDistribution: evidenceTypeDistribution,
		ForensicTools:            forensicTools,
		Timeline:                 timeline,
		ChainOfCustody:           chainOfCustody,
		AnalysisProgress:         analysisProgress,
		LastUpdate:               time.Now().Format("02 Jan 2006, 15:04:05 MST"),
	}, nil
}

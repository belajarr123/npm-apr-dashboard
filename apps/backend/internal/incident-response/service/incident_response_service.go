package service

import (
	"context"
	"time"

	"backend/internal/incident-response/model"
	"backend/internal/incident-response/repository"
)

type IncidentResponseService struct {
	repo repository.IncidentResponseRepository
}

func NewIncidentResponseService(repo repository.IncidentResponseRepository) *IncidentResponseService {
	return &IncidentResponseService{
		repo: repo,
	}
}

// GetAllData retrieves all incident response data
func (s *IncidentResponseService) GetAllData(ctx context.Context) (*model.IncidentResponseData, error) {
	stats, err := s.repo.GetResponseStats(ctx)
	if err != nil {
		return nil, err
	}

	workflowPhases, err := s.repo.GetWorkflowPhases(ctx)
	if err != nil {
		return nil, err
	}

	activePlaybooks, err := s.repo.GetActivePlaybooks(ctx)
	if err != nil {
		return nil, err
	}

	quickActions, err := s.repo.GetQuickActions(ctx)
	if err != nil {
		return nil, err
	}

	playbookLibrary, err := s.repo.GetPlaybookLibrary(ctx)
	if err != nil {
		return nil, err
	}

	communicationLog, err := s.repo.GetCommunicationLog(ctx, 20)
	if err != nil {
		return nil, err
	}

	escalationMatrix, err := s.repo.GetEscalationMatrix(ctx)
	if err != nil {
		return nil, err
	}

	data := &model.IncidentResponseData{
		Stats:            *stats,
		WorkflowPhases:   workflowPhases,
		ActivePlaybooks:  activePlaybooks,
		QuickActions:     quickActions,
		PlaybookLibrary:  playbookLibrary,
		CommunicationLog: communicationLog,
		EscalationMatrix: escalationMatrix,
		LastUpdate:       time.Now(),
	}

	return data, nil
}

// GetResponseStats retrieves response statistics
func (s *IncidentResponseService) GetResponseStats(ctx context.Context) (*model.ResponseStats, error) {
	return s.repo.GetResponseStats(ctx)
}

// GetWorkflowPhases retrieves workflow phases
func (s *IncidentResponseService) GetWorkflowPhases(ctx context.Context) ([]model.WorkflowPhase, error) {
	return s.repo.GetWorkflowPhases(ctx)
}

// GetActivePlaybooks retrieves active playbooks
func (s *IncidentResponseService) GetActivePlaybooks(ctx context.Context) ([]model.ActivePlaybook, error) {
	return s.repo.GetActivePlaybooks(ctx)
}

// GetPlaybookLibrary retrieves playbook library
func (s *IncidentResponseService) GetPlaybookLibrary(ctx context.Context) ([]model.PlaybookLibrary, error) {
	return s.repo.GetPlaybookLibrary(ctx)
}

// GetCommunicationLog retrieves communication logs
func (s *IncidentResponseService) GetCommunicationLog(ctx context.Context, limit int) ([]model.CommunicationLog, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.repo.GetCommunicationLog(ctx, limit)
}

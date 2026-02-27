package repository

import (
	"context"
	"backend/internal/incident-response/model"
)

type IncidentResponseRepository interface {
	GetResponseStats(ctx context.Context) (*model.ResponseStats, error)
	GetWorkflowPhases(ctx context.Context) ([]model.WorkflowPhase, error)
	GetActivePlaybooks(ctx context.Context) ([]model.ActivePlaybook, error)
	GetQuickActions(ctx context.Context) ([]model.QuickAction, error)
	GetPlaybookLibrary(ctx context.Context) ([]model.PlaybookLibrary, error)
	GetCommunicationLog(ctx context.Context, limit int) ([]model.CommunicationLog, error)
	GetEscalationMatrix(ctx context.Context) ([]model.EscalationLevel, error)
}

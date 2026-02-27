package repository

import (
	"context"
	"backend/internal/session-analysis/model"
)

type SessionAnalysisRepository interface {
	GetSessionStats(ctx context.Context) (*model.SessionStats, error)
	GetActiveSessions(ctx context.Context, filters model.SessionFilters, limit int) ([]model.NetworkSession, error)
	GetLongSessions(ctx context.Context, limit int) ([]model.LongSession, error)
	GetSessionTimeline(ctx context.Context) ([]model.TimelinePoint, error)
	GetProtocolDistribution(ctx context.Context) ([]model.ProtocolDist, error)
}

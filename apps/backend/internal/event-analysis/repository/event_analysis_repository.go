package repository

import (
	"context"

	"backend/internal/event-analysis/model"
)

type EventAnalysisRepository interface {
	// Single method untuk get all data seperti Overview pattern
	GetEventAnalysisData(ctx context.Context, severity string) (*model.EventAnalysisData, error)
	
	// Optional: Keep individual methods jika diperlukan untuk flexibility
	GetEventStats(ctx context.Context) (*model.EventStats, error)
	GetEventVolumeTimeline(ctx context.Context, hours int) ([]model.EventVolumeDataPoint, error)
	GetEventSourceDistribution(ctx context.Context) ([]model.EventSourceData, error)
	GetEventTypeDistribution(ctx context.Context, limit int) ([]model.EventTypeData, error)
	GetZeekEventTypes(ctx context.Context, limit int) ([]model.ZeekEventData, error)
	GetSuricataEventCategories(ctx context.Context, limit int) ([]model.SuricataEventData, error)
	GetRecentSecurityEvents(ctx context.Context, limit int, severity string) ([]model.SecurityEvent, error)
	GetTopEventGenerators(ctx context.Context, limit int) ([]model.TopEventGenerator, error)
	GetTopEventTypes(ctx context.Context, limit int) ([]model.TopEventType, error)
	GetEventDeepDive(ctx context.Context) (*model.EventDeepDive, error)
}

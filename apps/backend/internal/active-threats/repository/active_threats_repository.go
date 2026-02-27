package repository

import (
	"context"
	"backend/internal/active-threats/model"
)

type ActiveThreatsRepository interface {
	// Stats
	GetThreatStats(ctx context.Context) (*model.ThreatStats, error)

	// Real-time threat feed (filterable by severity)
	GetThreatFeed(ctx context.Context, filters model.ThreatFilters, limit int) ([]model.ThreatFeedEntry, error)

	// Top threat actors by attack count in last 24 h
	GetTopThreatActors(ctx context.Context, limit int) ([]model.ThreatActor, error)

	// Attack vector breakdown
	GetAttackVectors(ctx context.Context) ([]model.AttackVector, error)

	// Chart: threat-type doughnut
	GetThreatTypeDistribution(ctx context.Context) ([]model.ThreatTypeDistribution, error)

	// Chart: source timeline (Zeek vs Suricata per hour)
	GetSourceTimeline(ctx context.Context, hours int) ([]model.SourceTimelinePoint, error)

	// Chart: severity distribution
	GetSeverityDistribution(ctx context.Context) ([]model.SeverityDistribution, error)
}

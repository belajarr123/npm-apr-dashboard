package repository

import (
	"context"
	
	"backend/internal/packet-loss/model"
)

type PacketLossRepository interface {
	GetStats(ctx context.Context, tr model.TimeRange) (*model.PacketLossStats, error)
	GetTimeline(ctx context.Context, tr model.TimeRange) ([]model.PacketLossTimelinePoint, error)
	GetInterfaceStats(ctx context.Context, tr model.TimeRange) ([]model.InterfacePacketLoss, error)
	GetRecentEvents(ctx context.Context, limit int) ([]model.LossEvent, error)
	GetTopDestinations(ctx context.Context, tr model.TimeRange, topN int) ([]model.DestinationLoss, error)
	GetHourlyPattern(ctx context.Context) ([]model.HourlyLoss, error)
	GetQualityMetrics(ctx context.Context, tr model.TimeRange) (*model.QualityMetrics, error)
	GetLossDistribution(ctx context.Context, tr model.TimeRange) ([]model.LossDistribution, error)
}

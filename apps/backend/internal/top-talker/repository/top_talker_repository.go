package repository

import (
	"context"
	
	"backend/internal/top-talker/model"
)

type TopTalkerRepository interface {
	GetStats(ctx context.Context, tr model.TimeRange) (*model.TopTalkerStats, error)
	GetTopTalkersByBytes(ctx context.Context, tr model.TimeRange, topN int) ([]model.TopHost, error)
	GetTopTalkersByConnections(ctx context.Context, tr model.TimeRange, topN int) ([]model.TopHost, error)
	GetTopConversations(ctx context.Context, tr model.TimeRange, topN int) ([]model.Conversation, error)
	GetTimeline(ctx context.Context, tr model.TimeRange) ([]model.TopTalkerTimeline, error)
	GetProtocolBreakdown(ctx context.Context, tr model.TimeRange) ([]model.ProtocolBreakdown, error)
	GetHostCategories(ctx context.Context, tr model.TimeRange) ([]model.HostCategory, error)
	GetTrafficDirection(ctx context.Context, tr model.TimeRange, topN int) ([]model.TrafficDirection, error)
	GetGeographicDistribution(ctx context.Context, tr model.TimeRange) ([]model.GeographicDistribution, error)
}

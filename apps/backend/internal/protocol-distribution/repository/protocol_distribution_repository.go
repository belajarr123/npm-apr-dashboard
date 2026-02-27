package repository

import (
	"context"
	
	"backend/internal/protocol-distribution/model"
)

type ProtocolDistributionRepository interface {
	GetStats(ctx context.Context, tr model.TimeRange) (*model.ProtocolStats, error)
	GetProtocolDistribution(ctx context.Context, tr model.TimeRange) ([]model.ProtocolDistribution, error)
	GetProtocolTrends(ctx context.Context, tr model.TimeRange) ([]model.ProtocolTrend, error)
	GetProtocolDetails(ctx context.Context, tr model.TimeRange) ([]model.ProtocolDetail, error)
	GetLayerDistribution(ctx context.Context, tr model.TimeRange) ([]model.LayerDistribution, error)
	GetApplicationProtocols(ctx context.Context, tr model.TimeRange) ([]model.ApplicationProtocol, error)
	GetEncryptionStatus(ctx context.Context, tr model.TimeRange) ([]model.EncryptionStatus, error)
	GetSecurityRecommendations(ctx context.Context, tr model.TimeRange) ([]model.SecurityRecommendation, error)
}

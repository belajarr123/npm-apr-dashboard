package service

import (
	"context"
	"time"

	"backend/internal/protocol-distribution/model"
	"backend/internal/protocol-distribution/repository"
)

type ProtocolDistributionService interface {
	GetProtocolDistributionData(ctx context.Context, tr model.TimeRange) (*model.ProtocolDistributionData, error)
}

type ProtocolDistributionServiceImpl struct {
	repo repository.ProtocolDistributionRepository
}

func NewProtocolDistributionService(repo repository.ProtocolDistributionRepository) ProtocolDistributionService {
	return &ProtocolDistributionServiceImpl{repo: repo}
}

func (s *ProtocolDistributionServiceImpl) GetProtocolDistributionData(ctx context.Context, tr model.TimeRange) (*model.ProtocolDistributionData, error) {
	stats, err := s.repo.GetStats(ctx, tr)
	if err != nil {
		return nil, err
	}

	protocolDistribution, err := s.repo.GetProtocolDistribution(ctx, tr)
	if err != nil {
		return nil, err
	}

	protocolTrends, err := s.repo.GetProtocolTrends(ctx, tr)
	if err != nil {
		return nil, err
	}

	protocolDetails, err := s.repo.GetProtocolDetails(ctx, tr)
	if err != nil {
		return nil, err
	}

	layerDistribution, err := s.repo.GetLayerDistribution(ctx, tr)
	if err != nil {
		return nil, err
	}

	applicationProtocols, err := s.repo.GetApplicationProtocols(ctx, tr)
	if err != nil {
		return nil, err
	}

	encryptionStatus, err := s.repo.GetEncryptionStatus(ctx, tr)
	if err != nil {
		return nil, err
	}

	securityRecommendations, err := s.repo.GetSecurityRecommendations(ctx, tr)
	if err != nil {
		return nil, err
	}

	return &model.ProtocolDistributionData{
		Stats:                   *stats,
		ProtocolDistribution:    protocolDistribution,
		ProtocolTrends:          protocolTrends,
		ProtocolDetails:         protocolDetails,
		LayerDistribution:       layerDistribution,
		ApplicationProtocols:    applicationProtocols,
		EncryptionStatus:        encryptionStatus,
		SecurityRecommendations: securityRecommendations,
		LastUpdate:              time.Now().Format("02 Jan 2006, 15:04:05 MST"),
	}, nil
}

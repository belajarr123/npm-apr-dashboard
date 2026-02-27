package repository

import (
	"context"

	"backend/internal/network-mapping/model"
)

type NetworkMappingRepository interface {
	GetMappingStats(ctx context.Context) (*model.MappingStats, error)
	GetDevices(ctx context.Context, filters model.NetworkFilters, limit int) ([]model.Device, error)
	GetNetworkGraph(ctx context.Context) (*model.NetworkGraph, error)
	GetDevicesByType(ctx context.Context) ([]model.DeviceTypeDistribution, error)
	GetDevicesBySegment(ctx context.Context) ([]model.DeviceSegmentDistribution, error)
	GetDiscoveryScans(ctx context.Context) ([]model.DiscoveryScan, error)
}

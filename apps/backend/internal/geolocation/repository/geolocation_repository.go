package repository

import (
	"context"
	"backend/internal/geolocation/model"
)

type GeolocationRepository interface {
	GetGeoStats(ctx context.Context) (*model.GeoStats, error)
	GetCountryTraffic(ctx context.Context, limit int) ([]model.CountryTraffic, error)
	GetRegionDistribution(ctx context.Context) ([]model.RegionDistribution, error)
	GetTimeline(ctx context.Context, hours int) ([]model.GeoTimelinePoint, error)
	GetRiskCountries(ctx context.Context, limit int) ([]model.RiskCountry, error)
	GetConnectionTypes(ctx context.Context) ([]model.ConnectionType, error)
}

package repository

import (
	"context"

	"backend/internal/dpi/model"
)

type DPIRepository interface {
	GetDPIStats(ctx context.Context) (*model.DPIStats, error)
	GetProtocolAnalysis(ctx context.Context, limit int) ([]model.ProtocolAnalysis, error)
	GetPacketCaptures(ctx context.Context, filters model.DPIFilters, limit int) ([]model.PacketCapture, error)
	GetTimeline(ctx context.Context, hours int) ([]model.DPITimelinePoint, error)
	GetPayloadAnalysis(ctx context.Context) ([]model.PayloadAnalysis, error)
	GetApplicationProtocols(ctx context.Context, limit int) ([]model.ApplicationProtocol, error)
}
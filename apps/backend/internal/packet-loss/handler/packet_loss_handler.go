package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/packet-loss/model"
	"backend/internal/packet-loss/service"
)

type PacketLossHandler struct {
	service service.PacketLossService
	logger  *zap.Logger
}

func NewPacketLossHandler(service service.PacketLossService, logger *zap.Logger) *PacketLossHandler {
	return &PacketLossHandler{
		service: service,
		logger:  logger,
	}
}

func (h *PacketLossHandler) GetPacketLoss(c echo.Context) error {
	timeRange := c.QueryParam("timeRange")
	if timeRange == "" {
		timeRange = "1h"
	}

	h.logger.Info("processing packet loss request",
		zap.String("time_range", timeRange),
		zap.String("method", c.Request().Method),
		zap.String("path", c.Request().URL.Path),
	)

	tr := model.TimeRange(timeRange)
	data, err := h.service.GetPacketLossData(c.Request().Context(), tr)
	if err != nil {
		h.logger.Error("failed to get packet loss data",
			zap.String("time_range", timeRange),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	h.logger.Info("successfully processed packet loss request",
		zap.String("time_range", timeRange),
	)

	return c.JSON(http.StatusOK, data)
}
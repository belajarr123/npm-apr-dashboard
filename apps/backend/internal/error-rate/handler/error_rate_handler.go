package handler

import (
	"net/http"

	"backend/internal/error-rate/model"
	"backend/internal/error-rate/service"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type ErrorRateHandler struct {
	service service.ErrorRateService
	logger  *zap.Logger
}

func NewErrorRateHandler(service service.ErrorRateService, logger *zap.Logger) *ErrorRateHandler {
	return &ErrorRateHandler{
		service: service,
		logger:  logger,
	}
}

func (h *ErrorRateHandler) GetErrorRate(c echo.Context) error {
	timeRangeStr := c.QueryParam("timeRange")
	if timeRangeStr == "" {
		timeRangeStr = "24h"
	}

	timeRange := model.TimeRange(timeRangeStr)

	// Validate time range
	validRanges := []model.TimeRange{
		model.TimeRange1H,
		model.TimeRange6H,
		model.TimeRange24H,
		model.TimeRange7D,
		model.TimeRange30D,
	}

	valid := false
	for _, vr := range validRanges {
		if timeRange == vr {
			valid = true
			break
		}
	}

	if !valid {
		h.logger.Warn("invalid time range", zap.String("timeRange", timeRangeStr))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid time range. Valid values: 1h, 6h, 24h, 7d, 30d",
		})
	}

	data, err := h.service.GetErrorRate(c.Request().Context(), timeRange)
	if err != nil {
		h.logger.Error("failed to get error rate", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve error rate data",
		})
	}

	return c.JSON(http.StatusOK, data)
}
package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/response-time/model"
	"backend/internal/response-time/service"
)

type ResponseTimeHandler struct {
	service service.ResponseTimeService
	logger  *zap.Logger
}

func NewResponseTimeHandler(service service.ResponseTimeService, logger *zap.Logger) *ResponseTimeHandler {
	return &ResponseTimeHandler{
		service: service,
		logger:  logger,
	}
}

func (h *ResponseTimeHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/response-time", h.GetResponseTime)
	g.GET("/response-time/health", h.GetHealth)
	g.GET("/response-time/health/detailed", h.GetHealthDetailed)
	g.POST("/response-time/cache/invalidate", h.InvalidateCache)
}

func (h *ResponseTimeHandler) GetResponseTime(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 30*time.Second)
	defer cancel()

	timeRange := c.QueryParam("timeRange")
	if timeRange == "" {
		timeRange = "24h"
	}

	tr := model.TimeRange(timeRange)
	if !h.isValidTimeRange(tr) {
		h.logger.Warn("invalid time range requested",
			zap.String("time_range", timeRange),
		)
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid time range, must be one of: 1h, 6h, 24h, 7d, 30d",
		})
	}

	h.logger.Debug("response time request received",
		zap.String("time_range", timeRange),
	)

	data, err := h.service.GetResponseTime(ctx, tr)
	if err != nil {
		h.logger.Error("failed to get response time",
			zap.Error(err),
			zap.String("time_range", timeRange),
		)

		if err.Error() == "service temporarily unavailable, please try again later" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error": err.Error(),
			})
		}

		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	h.logger.Debug("response time request completed",
		zap.String("time_range", timeRange),
	)

	return c.JSON(http.StatusOK, data)
}

func (h *ResponseTimeHandler) GetHealth(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func (h *ResponseTimeHandler) GetHealthDetailed(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	health := h.service.GetHealthStatus(ctx)

	status := http.StatusOK
	if healthStatus, ok := health["status"].(string); ok {
		if healthStatus == "critical" {
			status = http.StatusServiceUnavailable
		} else if healthStatus == "degraded" {
			status = http.StatusOK
		}
	}

	return c.JSON(status, health)
}

func (h *ResponseTimeHandler) InvalidateCache(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	timeRange := c.QueryParam("timeRange")
	if timeRange == "" {
		h.logger.Warn("cache invalidation requested without time range")
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "time range parameter is required",
		})
	}

	tr := model.TimeRange(timeRange)
	if !h.isValidTimeRange(tr) {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid time range",
		})
	}

	h.logger.Info("cache invalidation requested",
		zap.String("time_range", timeRange),
	)

	if err := h.service.InvalidateCache(ctx, tr); err != nil {
		h.logger.Error("cache invalidation failed",
			zap.Error(err),
			zap.String("time_range", timeRange),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to invalidate cache",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":    "cache invalidated successfully",
		"time_range": timeRange,
		"timestamp":  time.Now().Format(time.RFC3339),
	})
}

func (h *ResponseTimeHandler) isValidTimeRange(tr model.TimeRange) bool {
	validRanges := []model.TimeRange{
		model.TimeRange1H,
		model.TimeRange6H,
		model.TimeRange24H,
		model.TimeRange7D,
		model.TimeRange30D,
	}

	for _, valid := range validRanges {
		if tr == valid {
			return true
		}
	}
	return false
}

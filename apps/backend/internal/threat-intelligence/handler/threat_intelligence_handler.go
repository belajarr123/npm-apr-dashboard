package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/threat-intelligence/model"
	"backend/internal/threat-intelligence/service"
)

type ThreatIntelligenceHandler struct {
	service service.ThreatIntelligenceService
	logger  *zap.Logger
}

func NewThreatIntelligenceHandler(svc service.ThreatIntelligenceService, logger *zap.Logger) *ThreatIntelligenceHandler {
	return &ThreatIntelligenceHandler{
		service: svc,
		logger:  logger,
	}
}

func (h *ThreatIntelligenceHandler) GetThreatIntelligence(c echo.Context) error {
	startTime := time.Now()

	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	h.logger.Info("processing threat intelligence request",
		zap.String("request_id", requestID),
		zap.String("method", c.Request().Method),
		zap.String("path", c.Path()),
	)

	trParam := c.QueryParam("timeRange")
	if trParam == "" {
		trParam = "7d"
	}
	tr := model.ParseTimeRange(trParam)

	data, err := h.service.GetThreatIntelligence(ctx, tr)
	if err != nil {
		duration := time.Since(startTime)

		if ctx.Err() == context.DeadlineExceeded {
			h.logger.Error("request timeout",
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
				zap.Error(err),
			)
			return c.JSON(http.StatusGatewayTimeout, map[string]string{
				"error": "request timeout",
			})
		}

		if ctx.Err() == context.Canceled {
			h.logger.Warn("request canceled by client",
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
			)
			return c.JSON(http.StatusRequestTimeout, map[string]string{
				"error": "request canceled",
			})
		}

		if err.Error() == "service temporarily unavailable, please try again later" {
			h.logger.Error("service unavailable due to circuit breaker",
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
			)
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error":   "service temporarily unavailable",
				"message": "Our systems are experiencing high load. Please try again in a moment.",
			})
		}

		h.logger.Error("failed to get threat intelligence data",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	duration := time.Since(startTime)
	h.logger.Info("successfully processed threat intelligence request",
		zap.String("request_id", requestID),
		zap.Duration("duration", duration),
		zap.String("time_range", string(tr)),
	)

	return c.JSON(http.StatusOK, data)
}

func (h *ThreatIntelligenceHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.service.GetHealthStatus(ctx)

	status := healthStatus["status"].(string)
	httpStatus := http.StatusOK

	switch status {
	case "critical":
		httpStatus = http.StatusServiceUnavailable
	case "degraded":
		httpStatus = http.StatusOK
	case "healthy_with_warnings":
		httpStatus = http.StatusOK
	case "healthy":
		httpStatus = http.StatusOK
	}

	return c.JSON(httpStatus, healthStatus)
}

func (h *ThreatIntelligenceHandler) DetailedHealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.service.GetHealthStatus(ctx)

	healthStatus["application"] = map[string]interface{}{
		"name":    "threat-intelligence-service",
		"version": "1.0.0",
	}

	return c.JSON(http.StatusOK, healthStatus)
}

func (h *ThreatIntelligenceHandler) InvalidateCache(c echo.Context) error {
	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	trParam := c.QueryParam("timeRange")
	if trParam == "" {
		trParam = "7d"
	}
	tr := model.ParseTimeRange(trParam)

	h.logger.Info("cache invalidation requested",
		zap.String("request_id", requestID),
		zap.String("time_range", string(tr)),
	)

	if err := h.service.InvalidateCache(ctx, tr); err != nil {
		h.logger.Error("failed to invalidate cache",
			zap.String("request_id", requestID),
			zap.Error(err),
		)

		if err.Error() == "cache service unavailable" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error": "cache service temporarily unavailable",
			})
		}

		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to invalidate cache",
		})
	}

	h.logger.Info("cache invalidated successfully",
		zap.String("request_id", requestID),
	)

	return c.JSON(http.StatusOK, map[string]string{
		"message": "cache invalidated successfully",
	})
}

func (h *ThreatIntelligenceHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/threat-intelligence", h.GetThreatIntelligence)
	g.GET("/health", h.HealthCheck)
	g.GET("/health/detailed", h.DetailedHealthCheck)
	g.POST("/cache/invalidate", h.InvalidateCache)
}

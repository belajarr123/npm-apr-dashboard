package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/threat-timeline/model"
	"backend/internal/threat-timeline/service"
)

type ThreatTimelineHandler struct {
	svc    service.ThreatTimelineService
	logger *zap.Logger
}

func NewThreatTimelineHandler(svc service.ThreatTimelineService, logger *zap.Logger) *ThreatTimelineHandler {
	return &ThreatTimelineHandler{
		svc:    svc,
		logger: logger,
	}
}

func (h *ThreatTimelineHandler) GetThreatTimeline(c echo.Context) error {
	startTime := time.Now()

	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	h.logger.Info("processing threat timeline request",
		zap.String("request_id", requestID),
		zap.String("method", c.Request().Method),
		zap.String("path", c.Path()),
	)

	trParam := c.QueryParam("timeRange")
	if trParam == "" {
		trParam = "7d"
	}
	tr := model.ParseTimeRange(trParam)

	data, err := h.svc.GetThreatTimeline(ctx, tr)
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

		h.logger.Error("failed to get threat timeline data",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	duration := time.Since(startTime)
	h.logger.Info("successfully processed threat timeline request",
		zap.String("request_id", requestID),
		zap.Duration("duration", duration),
		zap.Int("total_threats", data.Stats.TotalThreats),
		zap.Int("peak_hour_count", data.Stats.PeakHourCount),
	)

	return c.JSON(http.StatusOK, data)
}

func (h *ThreatTimelineHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.svc.GetHealthStatus(ctx)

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

func (h *ThreatTimelineHandler) DetailedHealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.svc.GetHealthStatus(ctx)

	healthStatus["application"] = map[string]interface{}{
		"name":    "threat-timeline-service",
		"version": "1.0.0",
	}

	return c.JSON(http.StatusOK, healthStatus)
}

func (h *ThreatTimelineHandler) InvalidateCache(c echo.Context) error {
	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	h.logger.Info("cache invalidation requested",
		zap.String("request_id", requestID),
	)

	trParam := c.QueryParam("timeRange")
	if trParam == "" {
		trParam = "7d"
	}
	tr := model.ParseTimeRange(trParam)

	if err := h.svc.InvalidateCache(ctx, tr); err != nil {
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

func (h *ThreatTimelineHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/threat-timeline", h.GetThreatTimeline)
	g.GET("/health", h.HealthCheck)
	g.GET("/health/detailed", h.DetailedHealthCheck)
	g.POST("/cache/invalidate", h.InvalidateCache)
}
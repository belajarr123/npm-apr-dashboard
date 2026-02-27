package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/latency/model"
	"backend/internal/latency/service"
)

type LatencyHandler struct {
	svc    service.LatencyService
	logger *zap.Logger
}

func NewLatencyHandler(svc service.LatencyService, logger *zap.Logger) *LatencyHandler {
	return &LatencyHandler{svc: svc, logger: logger}
}

func (h *LatencyHandler) GetLatency(c echo.Context) error {
	startTime := time.Now()

	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	trParam := c.QueryParam("timeRange")
	if trParam == "" {
		trParam = "24h"
	}

	var tr model.TimeRange
	switch trParam {
	case "1h":
		tr = model.TimeRange1H
	case "6h":
		tr = model.TimeRange6H
	case "24h":
		tr = model.TimeRange24H
	case "7d":
		tr = model.TimeRange7D
	case "30d":
		tr = model.TimeRange30D
	default:
		tr = model.TimeRange24H
	}

	h.logger.Info("processing latency request",
		zap.String("request_id", requestID),
		zap.String("method", c.Request().Method),
		zap.String("path", c.Path()),
		zap.String("time_range", string(tr)),
	)

	data, err := h.svc.GetLatencyData(ctx, tr)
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

		h.logger.Error("failed to get latency data",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	duration := time.Since(startTime)
	h.logger.Info("successfully processed latency request",
		zap.String("request_id", requestID),
		zap.Duration("duration", duration),
		zap.Float64("avg_latency", data.Stats.AvgLatency),
		zap.Float64("p95_latency", data.Stats.P95Latency),
	)

	return c.JSON(http.StatusOK, data)
}

func (h *LatencyHandler) HealthCheck(c echo.Context) error {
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

func (h *LatencyHandler) DetailedHealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.svc.GetHealthStatus(ctx)

	healthStatus["application"] = map[string]interface{}{
		"name":    "latency-service",
		"version": "1.0.0",
	}

	return c.JSON(http.StatusOK, healthStatus)
}

func (h *LatencyHandler) InvalidateCache(c echo.Context) error {
	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	trParam := c.QueryParam("timeRange")
	if trParam == "" {
		trParam = "24h"
	}

	var tr model.TimeRange
	switch trParam {
	case "1h":
		tr = model.TimeRange1H
	case "6h":
		tr = model.TimeRange6H
	case "24h":
		tr = model.TimeRange24H
	case "7d":
		tr = model.TimeRange7D
	case "30d":
		tr = model.TimeRange30D
	default:
		tr = model.TimeRange24H
	}

	h.logger.Info("cache invalidation requested",
		zap.String("request_id", requestID),
		zap.String("time_range", string(tr)),
	)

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
		zap.String("time_range", string(tr)),
	)

	return c.JSON(http.StatusOK, map[string]string{
		"message": "cache invalidated successfully",
	})
}

func (h *LatencyHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/latency", h.GetLatency)
	g.GET("/latency/health", h.HealthCheck)
	g.GET("/latency/health/detailed", h.DetailedHealthCheck)
	g.POST("/latency/cache/invalidate", h.InvalidateCache)
}

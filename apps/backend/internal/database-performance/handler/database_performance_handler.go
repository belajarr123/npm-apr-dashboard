package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/database-performance/model"
	"backend/internal/database-performance/service"
)

type DatabasePerformanceHandler struct {
	svc    *service.DatabasePerformanceService
	logger *zap.Logger
}

func NewDatabasePerformanceHandler(svc *service.DatabasePerformanceService, logger *zap.Logger) *DatabasePerformanceHandler {
	return &DatabasePerformanceHandler{svc: svc, logger: logger}
}

func (h *DatabasePerformanceHandler) GetPerformanceData(c echo.Context) error {
	startTime := time.Now()

	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	timeRange := c.QueryParam("timeRange")
	if timeRange == "" {
		timeRange = "1h"
	}

	validRanges := map[string]bool{
		"1h": true, "6h": true, "24h": true, "7d": true, "30d": true,
	}
	if !validRanges[timeRange] {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid time range, must be one of: 1h, 6h, 24h, 7d, 30d",
		})
	}

	h.logger.Info("processing database performance request",
		zap.String("request_id", requestID),
		zap.String("time_range", timeRange),
		zap.String("method", c.Request().Method),
		zap.String("path", c.Path()),
	)

	data, err := h.svc.GetPerformanceData(ctx, model.TimeRange(timeRange))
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
				"message": "Database performance service is experiencing high load. Please try again in a moment.",
			})
		}

		h.logger.Error("failed to get database performance data",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	duration := time.Since(startTime)
	h.logger.Info("successfully processed database performance request",
		zap.String("request_id", requestID),
		zap.Duration("duration", duration),
		zap.String("time_range", timeRange),
		zap.Int64("queries_per_second", data.Stats.QueriesPerSecond),
	)

	return c.JSON(http.StatusOK, data)
}

func (h *DatabasePerformanceHandler) HealthCheck(c echo.Context) error {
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

func (h *DatabasePerformanceHandler) DetailedHealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.svc.GetHealthStatus(ctx)

	healthStatus["application"] = map[string]interface{}{
		"name":    "database-performance-service",
		"version": "1.0.0",
	}

	return c.JSON(http.StatusOK, healthStatus)
}

func (h *DatabasePerformanceHandler) InvalidateCache(c echo.Context) error {
	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	timeRange := c.QueryParam("timeRange")

	h.logger.Info("cache invalidation requested",
		zap.String("request_id", requestID),
		zap.String("time_range", timeRange),
	)

	var err error
	if timeRange == "" || timeRange == "all" {
		err = h.svc.InvalidateAllCache(ctx)
	} else {
		validRanges := map[string]bool{
			"1h": true, "6h": true, "24h": true, "7d": true, "30d": true,
		}
		if !validRanges[timeRange] {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "invalid time range",
			})
		}
		err = h.svc.InvalidateCache(ctx, model.TimeRange(timeRange))
	}

	if err != nil {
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

func (h *DatabasePerformanceHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/performance-data", h.GetPerformanceData)
	g.GET("/health", h.HealthCheck)
	g.GET("/health/detailed", h.DetailedHealthCheck)
	g.POST("/cache/invalidate", h.InvalidateCache)
}

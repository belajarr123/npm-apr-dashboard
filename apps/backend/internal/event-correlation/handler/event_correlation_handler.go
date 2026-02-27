package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/event-correlation/service"
)

type EventCorrelationHandler struct {
	svc    service.EventCorrelationService
	logger *zap.Logger
}

func NewEventCorrelationHandler(svc service.EventCorrelationService, logger *zap.Logger) *EventCorrelationHandler {
	return &EventCorrelationHandler{
		svc:    svc,
		logger: logger,
	}
}

func (h *EventCorrelationHandler) GetEventCorrelation(c echo.Context) error {
	startTime := time.Now()

	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	severity := c.QueryParam("severity")
	if severity == "" {
		severity = "all"
	}

	status := c.QueryParam("status")
	if status == "" {
		status = "all"
	}

	h.logger.Info("processing event correlation request",
		zap.String("request_id", requestID),
		zap.String("method", c.Request().Method),
		zap.String("path", c.Path()),
		zap.String("severity", severity),
		zap.String("status", status),
	)

	data, err := h.svc.GetEventCorrelation(ctx, severity, status)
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

		h.logger.Error("failed to get event correlation data",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	duration := time.Since(startTime)
	h.logger.Info("successfully processed event correlation request",
		zap.String("request_id", requestID),
		zap.Duration("duration", duration),
		zap.Int("correlated_incidents", data.Stats.CorrelatedIncidents),
		zap.Int("active_rules", data.Stats.ActiveRules),
	)

	return c.JSON(http.StatusOK, data)
}

func (h *EventCorrelationHandler) HealthCheck(c echo.Context) error {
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

func (h *EventCorrelationHandler) DetailedHealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.svc.GetHealthStatus(ctx)

	healthStatus["application"] = map[string]interface{}{
		"name":    "event-correlation-service",
		"version": "1.0.0",
	}

	return c.JSON(http.StatusOK, healthStatus)
}

func (h *EventCorrelationHandler) InvalidateCache(c echo.Context) error {
	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	h.logger.Info("cache invalidation requested",
		zap.String("request_id", requestID),
	)

	if err := h.svc.InvalidateCache(ctx); err != nil {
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

func (h *EventCorrelationHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/event-correlation", h.GetEventCorrelation)
	g.GET("/health", h.HealthCheck)
	g.GET("/health/detailed", h.DetailedHealthCheck)
	g.POST("/cache/invalidate", h.InvalidateCache)
}

package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/event-analysis/service"
)

type EventAnalysisHandler struct {
	svc    service.EventAnalysisService
	logger *zap.Logger
}

func NewEventAnalysisHandler(svc service.EventAnalysisService, logger *zap.Logger) *EventAnalysisHandler {
	return &EventAnalysisHandler{
		svc:    svc,
		logger: logger,
	}
}

func (h *EventAnalysisHandler) GetEventAnalysis(c echo.Context) error {
	startTime := time.Now()

	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	// Get query parameters
	severity := c.QueryParam("severity")
	if severity == "" {
		severity = "all"
	}

	h.logger.Info("processing event analysis request",
		zap.String("request_id", requestID),
		zap.String("severity", severity),
		zap.String("method", c.Request().Method),
		zap.String("path", c.Path()),
	)

	data, err := h.svc.GetEventAnalysis(ctx, severity)
	if err != nil {
		duration := time.Since(startTime)

		// Error handling dengan context awareness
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

		// Cek jika error dari circuit breaker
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

		h.logger.Error("failed to get event analysis data",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	duration := time.Since(startTime)
	h.logger.Info("successfully processed event analysis request",
		zap.String("request_id", requestID),
		zap.Duration("duration", duration),
		zap.Int("total_events", data.Stats.TotalEvents),
		zap.Int("high_severity_events", data.Stats.HighSeverityEvents),
	)

	return c.JSON(http.StatusOK, data)
}

// HealthCheck endpoint yang menampilkan status lengkap termasuk circuit breakers
func (h *EventAnalysisHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.svc.GetHealthStatus(ctx)

	// Tentukan HTTP status code berdasarkan overall status
	status := healthStatus["status"].(string)
	httpStatus := http.StatusOK

	switch status {
	case "critical":
		httpStatus = http.StatusServiceUnavailable
	case "degraded":
		httpStatus = http.StatusOK // Masih bisa serve traffic
	case "healthy_with_warnings":
		httpStatus = http.StatusOK
	case "healthy":
		httpStatus = http.StatusOK
	}

	return c.JSON(httpStatus, healthStatus)
}

// DetailedHealthCheck endpoint yang lebih detail untuk ops/monitoring
func (h *EventAnalysisHandler) DetailedHealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.svc.GetHealthStatus(ctx)

	// Tambahkan informasi aplikasi
	healthStatus["application"] = map[string]interface{}{
		"name":    "event-analysis-service",
		"version": "1.0.0",
	}

	return c.JSON(http.StatusOK, healthStatus)
}

// InvalidateCache endpoint untuk admin force refresh
func (h *EventAnalysisHandler) InvalidateCache(c echo.Context) error {
	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	severity := c.QueryParam("severity")
	if severity == "" {
		severity = "all"
	}

	h.logger.Info("cache invalidation requested",
		zap.String("request_id", requestID),
		zap.String("severity", severity),
	)

	if err := h.svc.InvalidateCache(ctx, severity); err != nil {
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
		zap.String("severity", severity),
	)

	return c.JSON(http.StatusOK, map[string]string{
		"message": "cache invalidated successfully",
	})
}

func (h *EventAnalysisHandler) RegisterRoutes(g *echo.Group) {
	// Public endpoints
	g.GET("/event-analysis", h.GetEventAnalysis)
	g.GET("/health", h.HealthCheck)

	// Admin/monitoring endpoints (sebaiknya dilindungi dengan auth)
	g.GET("/health/detailed", h.DetailedHealthCheck)
	g.POST("/cache/invalidate", h.InvalidateCache)
}

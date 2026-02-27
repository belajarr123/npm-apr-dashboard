package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/event_correlation_detail/service"
)

type EventCorrelationDetailHandler struct {
	svc    *service.EventCorrelationDetailService
	logger *zap.Logger
}

func NewEventCorrelationDetailHandler(svc *service.EventCorrelationDetailService, logger *zap.Logger) *EventCorrelationDetailHandler {
	return &EventCorrelationDetailHandler{svc: svc, logger: logger}
}

// RegisterRoutes mendaftarkan semua route event-correlation-detail
func (h *EventCorrelationDetailHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/event-correlation-detail/health", h.HealthCheck)
	g.GET("/event-correlation-detail/:id", h.GetByID)
}

// GetByID — GET /api/event-correlation-detail/:id
// Param: id = correlation ID (e.g. "CORR-2026-0042")
func (h *EventCorrelationDetailHandler) GetByID(c echo.Context) error {
	start := time.Now()
	requestID     := c.Response().Header().Get(echo.HeaderXRequestID)
	correlationID := c.Param("id")

	if correlationID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "correlation ID is required",
		})
	}

	h.logger.Info("event-correlation-detail request",
		zap.String("request_id", requestID),
		zap.String("correlation_id", correlationID),
	)

	ctx := c.Request().Context()
	data, err := h.svc.GetByID(ctx, correlationID)
	if err != nil {
		duration := time.Since(start)

		if ctx.Err() == context.DeadlineExceeded {
			return c.JSON(http.StatusGatewayTimeout, map[string]string{
				"error": "request timeout",
			})
		}

		if err.Error() == "service temporarily unavailable, please try again later" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error": "service temporarily unavailable",
			})
		}

		// Not found
		if err.Error() == "correlation "+correlationID+" not found" {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "correlation not found",
			})
		}

		h.logger.Error("failed to get correlation",
			zap.String("request_id", requestID),
			zap.String("correlation_id", correlationID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	h.logger.Info("event-correlation-detail success",
		zap.String("request_id", requestID),
		zap.String("correlation_id", correlationID),
		zap.Duration("duration", time.Since(start)),
		zap.Int64("took_ms", data.TookMs),
	)

	return c.JSON(http.StatusOK, data)
}

// HealthCheck — GET /api/event-correlation-detail/health
func (h *EventCorrelationDetailHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()
	status := h.svc.GetHealthStatus(ctx)

	httpStatus := http.StatusOK
	if s, ok := status["status"].(string); ok && s == "critical" {
		httpStatus = http.StatusServiceUnavailable
	}

	return c.JSON(httpStatus, status)
}
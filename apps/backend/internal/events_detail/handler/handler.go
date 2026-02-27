package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/events_detail/model"
	"backend/internal/events_detail/service"
)

type EventsDetailHandler struct {
	svc    *service.EventsDetailService
	logger *zap.Logger
}

func NewEventsDetailHandler(svc *service.EventsDetailService, logger *zap.Logger) *EventsDetailHandler {
	return &EventsDetailHandler{svc: svc, logger: logger}
}

// RegisterRoutes mendaftarkan semua route events-detail
func (h *EventsDetailHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/events-detail", h.GetEvents)
	g.GET("/events-detail/health", h.HealthCheck)
}

// GetEvents — GET /api/events-detail
// Query params: time_range, search, severity, source, page, page_size
func (h *EventsDetailHandler) GetEvents(c echo.Context) error {
	start := time.Now()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	req := model.EventsDetailRequest{
		TimeRange: c.QueryParam("time_range"),
		Search:    c.QueryParam("search"),
		Severity:  c.QueryParam("severity"),
		Source:    c.QueryParam("source"),
	}

	// Parse pagination
	if p := c.QueryParam("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			req.Page = v
		}
	}
	if ps := c.QueryParam("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil {
			req.PageSize = v
		}
	}

	// Defaults
	if req.TimeRange == "" {
		req.TimeRange = "24h"
	}
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 25
	}

	h.logger.Info("events-detail request",
		zap.String("request_id", requestID),
		zap.String("time_range", req.TimeRange),
		zap.String("search", req.Search),
		zap.String("severity", req.Severity),
		zap.String("source", req.Source),
		zap.Int("page", req.Page),
		zap.Int("page_size", req.PageSize),
	)

	ctx := c.Request().Context()
	data, err := h.svc.GetEvents(ctx, req)
	if err != nil {
		duration := time.Since(start)

		if ctx.Err() == context.DeadlineExceeded {
			h.logger.Error("request timeout",
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
			)
			return c.JSON(http.StatusGatewayTimeout, map[string]string{
				"error": "request timeout",
			})
		}

		if err.Error() == "service temporarily unavailable, please try again later" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error":   "service temporarily unavailable",
				"message": "Systems are experiencing high load. Please try again.",
			})
		}

		h.logger.Error("failed to get events",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	h.logger.Info("events-detail success",
		zap.String("request_id", requestID),
		zap.Duration("duration", time.Since(start)),
		zap.Int64("total", data.Total),
		zap.Int("count", len(data.Events)),
	)

	return c.JSON(http.StatusOK, data)
}

// HealthCheck — GET /api/events-detail/health
func (h *EventsDetailHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()
	status := h.svc.GetHealthStatus(ctx)

	httpStatus := http.StatusOK
	if s, ok := status["status"].(string); ok && s == "critical" {
		httpStatus = http.StatusServiceUnavailable
	}

	return c.JSON(httpStatus, status)
}

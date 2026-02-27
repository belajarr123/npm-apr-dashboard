package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/events_hour_detail/model"
	"backend/internal/events_hour_detail/service"
)

type EventsHourDetailHandler struct {
	svc    *service.EventsHourDetailService
	logger *zap.Logger
}

func NewEventsHourDetailHandler(svc *service.EventsHourDetailService, logger *zap.Logger) *EventsHourDetailHandler {
	return &EventsHourDetailHandler{svc: svc, logger: logger}
}

// RegisterRoutes mendaftarkan semua route events-hour-detail
func (h *EventsHourDetailHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/events-hour-detail", h.GetEventsPerHour)
	g.GET("/events-hour-detail/health", h.HealthCheck)
}

// GetEventsPerHour — GET /api/events-hour-detail
// Query params: time_range, search, pipeline, status, hour_slot, page, page_size
func (h *EventsHourDetailHandler) GetEventsPerHour(c echo.Context) error {
	start := time.Now()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	req := model.EventsHourRequest{
		TimeRange: c.QueryParam("time_range"),
		Search:    c.QueryParam("search"),
		Pipeline:  c.QueryParam("pipeline"),
		Status:    c.QueryParam("status"),
		HourSlot:  c.QueryParam("hour_slot"),
	}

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

	if req.TimeRange == "" {
		req.TimeRange = "24h"
	}
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 25
	}

	h.logger.Info("events-hour-detail request",
		zap.String("request_id", requestID),
		zap.String("time_range", req.TimeRange),
		zap.String("search", req.Search),
		zap.String("pipeline", req.Pipeline),
		zap.String("status", req.Status),
		zap.String("hour_slot", req.HourSlot),
		zap.Int("page", req.Page),
		zap.Int("page_size", req.PageSize),
	)

	ctx := c.Request().Context()
	data, err := h.svc.GetEventsPerHour(ctx, req)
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

		h.logger.Error("failed to get events per hour",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	h.logger.Info("events-hour-detail success",
		zap.String("request_id", requestID),
		zap.Duration("duration", time.Since(start)),
		zap.Int64("total_records", data.Total),
		zap.Int64("events_this_hour", data.TotalEventsThisHour),
	)

	return c.JSON(http.StatusOK, data)
}

// HealthCheck — GET /api/events-hour-detail/health
func (h *EventsHourDetailHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()
	status := h.svc.GetHealthStatus(ctx)

	httpStatus := http.StatusOK
	if s, ok := status["status"].(string); ok && s == "critical" {
		httpStatus = http.StatusServiceUnavailable
	}

	return c.JSON(httpStatus, status)
}

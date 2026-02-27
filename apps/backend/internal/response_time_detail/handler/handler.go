package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/response_time_detail/model"
	"backend/internal/response_time_detail/service"
)

type ResponseTimeHandler struct {
	svc    *service.ResponseTimeService
	logger *zap.Logger
}

func NewResponseTimeHandler(svc *service.ResponseTimeService, logger *zap.Logger) *ResponseTimeHandler {
	return &ResponseTimeHandler{svc: svc, logger: logger}
}

// RegisterRoutes mendaftarkan semua route response-time
func (h *ResponseTimeHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/response-time", h.GetRequests)
	g.GET("/response-time/health", h.HealthCheck)
}

// GetRequests — GET /api/response-time
// Query params: time_range, search, method, status_code, service, latency, page, page_size
func (h *ResponseTimeHandler) GetRequests(c echo.Context) error {
	start := time.Now()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	req := model.ResponseTimeRequest{
		TimeRange:  c.QueryParam("time_range"),
		Search:     c.QueryParam("search"),
		Method:     c.QueryParam("method"),
		StatusCode: c.QueryParam("status_code"),
		Service:    c.QueryParam("service"),
		Latency:    c.QueryParam("latency"),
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

	h.logger.Info("response-time request",
		zap.String("request_id", requestID),
		zap.String("time_range", req.TimeRange),
		zap.String("search", req.Search),
		zap.String("method", req.Method),
		zap.String("status_code", req.StatusCode),
		zap.String("service", req.Service),
		zap.String("latency", req.Latency),
		zap.Int("page", req.Page),
	)

	ctx := c.Request().Context()
	data, err := h.svc.GetRequests(ctx, req)
	if err != nil {
		duration := time.Since(start)

		if ctx.Err() == context.DeadlineExceeded {
			h.logger.Error("request timeout",
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
			)
			return c.JSON(http.StatusGatewayTimeout, map[string]string{"error": "request timeout"})
		}

		if err.Error() == "service temporarily unavailable, please try again later" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error":   "service temporarily unavailable",
				"message": "Systems are experiencing high load. Please try again.",
			})
		}

		h.logger.Error("failed to get response time data",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	h.logger.Info("response-time success",
		zap.String("request_id", requestID),
		zap.Duration("duration", time.Since(start)),
		zap.Int64("total", data.Total),
		zap.Float64("avg_latency_ms", data.AvgLatency),
	)

	return c.JSON(http.StatusOK, data)
}

// HealthCheck — GET /api/response-time/health
func (h *ResponseTimeHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()
	status := h.svc.GetHealthStatus(ctx)

	httpStatus := http.StatusOK
	if s, ok := status["status"].(string); ok && s == "critical" {
		httpStatus = http.StatusServiceUnavailable
	}

	return c.JSON(httpStatus, status)
}

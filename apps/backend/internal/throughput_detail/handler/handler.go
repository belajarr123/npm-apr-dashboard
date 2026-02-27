package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/throughput_detail/model"
	"backend/internal/throughput_detail/service"
)

type ThroughputDetailHandler struct {
	svc    *service.ThroughputDetailService
	logger *zap.Logger
}

func NewThroughputDetailHandler(svc *service.ThroughputDetailService, logger *zap.Logger) *ThroughputDetailHandler {
	return &ThroughputDetailHandler{svc: svc, logger: logger}
}

// RegisterRoutes mendaftarkan semua route throughput-detail
func (h *ThroughputDetailHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/throughput-detail", h.GetFlows)
	g.GET("/throughput-detail/health", h.HealthCheck)
}

// GetFlows — GET /api/throughput-detail
// Query params: time_range, search, interface, protocol, direction, threshold_mbps, page, page_size
func (h *ThroughputDetailHandler) GetFlows(c echo.Context) error {
	start := time.Now()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	req := model.ThroughputDetailRequest{
		TimeRange: c.QueryParam("time_range"),
		Search:    c.QueryParam("search"),
		Interface: c.QueryParam("interface"),
		Protocol:  c.QueryParam("protocol"),
		Direction: c.QueryParam("direction"),
	}

	if t := c.QueryParam("threshold_mbps"); t != "" {
		if v, err := strconv.Atoi(t); err == nil {
			req.ThresholdMbps = v
		}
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

	h.logger.Info("throughput-detail request",
		zap.String("request_id", requestID),
		zap.String("time_range", req.TimeRange),
		zap.String("search", req.Search),
		zap.String("interface", req.Interface),
		zap.String("protocol", req.Protocol),
		zap.String("direction", req.Direction),
		zap.Int("threshold_mbps", req.ThresholdMbps),
		zap.Int("page", req.Page),
		zap.Int("page_size", req.PageSize),
	)

	ctx := c.Request().Context()
	data, err := h.svc.GetFlows(ctx, req)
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

		h.logger.Error("failed to get flows",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	h.logger.Info("throughput-detail success",
		zap.String("request_id", requestID),
		zap.Duration("duration", time.Since(start)),
		zap.Int64("total", data.Total),
		zap.Int("count", len(data.Flows)),
		zap.Float64("current_gbps", data.CurrentGbps),
	)

	return c.JSON(http.StatusOK, data)
}

// HealthCheck — GET /api/throughput-detail/health
func (h *ThroughputDetailHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()
	status := h.svc.GetHealthStatus(ctx)

	httpStatus := http.StatusOK
	if s, ok := status["status"].(string); ok && s == "critical" {
		httpStatus = http.StatusServiceUnavailable
	}

	return c.JSON(httpStatus, status)
}

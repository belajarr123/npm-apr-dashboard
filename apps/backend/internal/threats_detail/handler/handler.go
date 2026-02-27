package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/threats_detail/model"
	"backend/internal/threats_detail/service"
)

type ThreatsDetailHandler struct {
	svc    *service.ThreatsDetailService
	logger *zap.Logger
}

func NewThreatsDetailHandler(svc *service.ThreatsDetailService, logger *zap.Logger) *ThreatsDetailHandler {
	return &ThreatsDetailHandler{svc: svc, logger: logger}
}

// RegisterRoutes mendaftarkan semua route threats-detail
func (h *ThreatsDetailHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/threats-detail", h.GetThreats)
	g.GET("/threats-detail/health", h.HealthCheck)
}

// GetThreats — GET /api/threats-detail
// Query params: time_range, search, severity, category, action, page, page_size
func (h *ThreatsDetailHandler) GetThreats(c echo.Context) error {
	start := time.Now()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	req := model.ThreatDetailRequest{
		TimeRange: c.QueryParam("time_range"),
		Search:    c.QueryParam("search"),
		Severity:  c.QueryParam("severity"),
		Category:  c.QueryParam("category"),
		Action:    c.QueryParam("action"),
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

	h.logger.Info("threats-detail request",
		zap.String("request_id", requestID),
		zap.String("time_range", req.TimeRange),
		zap.String("search", req.Search),
		zap.String("severity", req.Severity),
		zap.String("category", req.Category),
		zap.String("action", req.Action),
		zap.Int("page", req.Page),
		zap.Int("page_size", req.PageSize),
	)

	ctx := c.Request().Context()
	data, err := h.svc.GetThreats(ctx, req)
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

		h.logger.Error("failed to get threats",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	h.logger.Info("threats-detail success",
		zap.String("request_id", requestID),
		zap.Duration("duration", time.Since(start)),
		zap.Int64("total", data.Total),
		zap.Int("count", len(data.Threats)),
	)

	return c.JSON(http.StatusOK, data)
}

// HealthCheck — GET /api/threats-detail/health
func (h *ThreatsDetailHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()
	status := h.svc.GetHealthStatus(ctx)

	httpStatus := http.StatusOK
	if s, ok := status["status"].(string); ok && s == "critical" {
		httpStatus = http.StatusServiceUnavailable
	}

	return c.JSON(httpStatus, status)
}

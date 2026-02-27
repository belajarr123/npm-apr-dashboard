package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/blocked_ips_detail/model"
	"backend/internal/blocked_ips_detail/service"
)

type BlockedIPsDetailHandler struct {
	svc    *service.BlockedIPsDetailService
	logger *zap.Logger
}

func NewBlockedIPsDetailHandler(svc *service.BlockedIPsDetailService, logger *zap.Logger) *BlockedIPsDetailHandler {
	return &BlockedIPsDetailHandler{svc: svc, logger: logger}
}

// RegisterRoutes mendaftarkan semua route blocked-ips-detail
func (h *BlockedIPsDetailHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/blocked-ips-detail", h.GetBlockedIPs)
	g.GET("/blocked-ips-detail/health", h.HealthCheck)
}

// GetBlockedIPs — GET /api/blocked-ips-detail
// Query params: time_range, search, source, expires, score_min, country, page, page_size
func (h *BlockedIPsDetailHandler) GetBlockedIPs(c echo.Context) error {
	start := time.Now()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	req := model.BlockedIPRequest{
		TimeRange: c.QueryParam("time_range"),
		Search:    c.QueryParam("search"),
		Source:    c.QueryParam("source"),
		Expires:   c.QueryParam("expires"),
		Country:   strings.ToUpper(c.QueryParam("country")),
	}

	if sm := c.QueryParam("score_min"); sm != "" {
		if v, err := strconv.Atoi(sm); err == nil {
			req.ScoreMin = v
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

	h.logger.Info("blocked-ips-detail request",
		zap.String("request_id", requestID),
		zap.String("time_range", req.TimeRange),
		zap.String("search", req.Search),
		zap.String("source", req.Source),
		zap.String("expires", req.Expires),
		zap.Int("score_min", req.ScoreMin),
		zap.String("country", req.Country),
		zap.Int("page", req.Page),
		zap.Int("page_size", req.PageSize),
	)

	ctx := c.Request().Context()
	data, err := h.svc.GetBlockedIPs(ctx, req)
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

		h.logger.Error("failed to get blocked IPs",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	h.logger.Info("blocked-ips-detail success",
		zap.String("request_id", requestID),
		zap.Duration("duration", time.Since(start)),
		zap.Int64("total", data.Total),
		zap.Int("count", len(data.BlockedIPs)),
		zap.Int64("added_today", data.AddedToday),
	)

	return c.JSON(http.StatusOK, data)
}

// HealthCheck — GET /api/blocked-ips-detail/health
func (h *BlockedIPsDetailHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()
	status := h.svc.GetHealthStatus(ctx)

	httpStatus := http.StatusOK
	if s, ok := status["status"].(string); ok && s == "critical" {
		httpStatus = http.StatusServiceUnavailable
	}

	return c.JSON(httpStatus, status)
}

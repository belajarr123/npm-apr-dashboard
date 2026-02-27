package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/unique_ips_detail/model"
	"backend/internal/unique_ips_detail/service"
)

type UniqueIPsDetailHandler struct {
	svc    *service.UniqueIPsDetailService
	logger *zap.Logger
}

func NewUniqueIPsDetailHandler(svc *service.UniqueIPsDetailService, logger *zap.Logger) *UniqueIPsDetailHandler {
	return &UniqueIPsDetailHandler{svc: svc, logger: logger}
}

// RegisterRoutes mendaftarkan semua route unique-ips-detail
func (h *UniqueIPsDetailHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/unique-ips-detail", h.GetUniqueIPs)
	g.GET("/unique-ips-detail/health", h.HealthCheck)
}

// GetUniqueIPs — GET /api/unique-ips-detail
// Query params: time_range, search, classification, direction, country,
//               internal_only, external_only, page, page_size
func (h *UniqueIPsDetailHandler) GetUniqueIPs(c echo.Context) error {
	start := time.Now()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	req := model.UniqueIPRequest{
		TimeRange:      c.QueryParam("time_range"),
		Search:         c.QueryParam("search"),
		Classification: c.QueryParam("classification"),
		Direction:      c.QueryParam("direction"),
		Country:        strings.ToUpper(c.QueryParam("country")),
		InternalOnly:   c.QueryParam("internal_only") == "true",
		ExternalOnly:   c.QueryParam("external_only") == "true",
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

	h.logger.Info("unique-ips-detail request",
		zap.String("request_id", requestID),
		zap.String("time_range", req.TimeRange),
		zap.String("search", req.Search),
		zap.String("classification", req.Classification),
		zap.String("direction", req.Direction),
		zap.String("country", req.Country),
		zap.Bool("internal_only", req.InternalOnly),
		zap.Bool("external_only", req.ExternalOnly),
		zap.Int("page", req.Page),
		zap.Int("page_size", req.PageSize),
	)

	ctx := c.Request().Context()
	data, err := h.svc.GetUniqueIPs(ctx, req)
	if err != nil {
		duration := time.Since(start)

		if ctx.Err() == context.DeadlineExceeded {
			h.logger.Error("request timeout",
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
			)
			return c.JSON(http.StatusGatewayTimeout, map[string]string{
				"error": "request timeout — aggregation too large, try narrowing filters",
			})
		}

		if err.Error() == "service temporarily unavailable, please try again later" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error":   "service temporarily unavailable",
				"message": "Systems are experiencing high load. Please try again.",
			})
		}

		h.logger.Error("failed to get unique IPs",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	h.logger.Info("unique-ips-detail success",
		zap.String("request_id", requestID),
		zap.Duration("duration", time.Since(start)),
		zap.Int64("total_unique_ips", data.Total),
		zap.Int("page_count", len(data.IPs)),
		zap.Int64("malicious", data.TotalMalicious),
	)

	return c.JSON(http.StatusOK, data)
}

// HealthCheck — GET /api/unique-ips-detail/health
func (h *UniqueIPsDetailHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()
	status := h.svc.GetHealthStatus(ctx)

	httpStatus := http.StatusOK
	if s, ok := status["status"].(string); ok && s == "critical" {
		httpStatus = http.StatusServiceUnavailable
	}

	return c.JSON(httpStatus, status)
}

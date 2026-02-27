package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/mitre_attack_detail/model"
	"backend/internal/mitre_attack_detail/service"
)

type MitreAttackHandler struct {
	svc    *service.MitreAttackService
	logger *zap.Logger
}

func NewMitreAttackHandler(svc *service.MitreAttackService, logger *zap.Logger) *MitreAttackHandler {
	return &MitreAttackHandler{svc: svc, logger: logger}
}

func (h *MitreAttackHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/mitre-attack",         h.GetMatrix)        // matrix view
	g.GET("/mitre-attack/alerts",  h.GetAlerts)        // drill-down per technique
	g.GET("/mitre-attack/health",  h.HealthCheck)
}

// GetMatrix — GET /api/mitre-attack
// Query: time_range, tactic_id, search, source
func (h *MitreAttackHandler) GetMatrix(c echo.Context) error {
	start := time.Now()
	reqID := c.Response().Header().Get(echo.HeaderXRequestID)

	req := model.MitreAttackRequest{
		TimeRange: c.QueryParam("time_range"),
		TacticID:  c.QueryParam("tactic_id"),
		Search:    c.QueryParam("search"),
		Source:    c.QueryParam("source"),
	}
	if req.TimeRange == "" {
		req.TimeRange = "24h"
	}

	h.logger.Info("mitre-attack matrix request",
		zap.String("request_id", reqID),
		zap.String("time_range", req.TimeRange),
		zap.String("tactic_id", req.TacticID),
		zap.String("search", req.Search),
	)

	ctx := c.Request().Context()
	data, err := h.svc.GetMatrix(ctx, req)
	if err != nil {
		return h.handleErr(c, ctx, reqID, time.Since(start), err)
	}

	h.logger.Info("mitre-attack matrix success",
		zap.String("request_id", reqID),
		zap.Duration("duration", time.Since(start)),
		zap.Int("tactics", len(data.Tactics)),
		zap.Int64("total_hits", data.TotalHits),
	)
	return c.JSON(http.StatusOK, data)
}

// GetAlerts — GET /api/mitre-attack/alerts
// Query: time_range, technique_id (wajib), page, page_size
func (h *MitreAttackHandler) GetAlerts(c echo.Context) error {
	start := time.Now()
	reqID := c.Response().Header().Get(echo.HeaderXRequestID)

	req := model.MitreAlertsRequest{
		TimeRange:   c.QueryParam("time_range"),
		TechniqueID: c.QueryParam("technique_id"),
	}
	if req.TimeRange == "" {
		req.TimeRange = "24h"
	}
	if req.TechniqueID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "technique_id is required",
		})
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
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 25
	}

	ctx := c.Request().Context()
	data, err := h.svc.GetAlerts(ctx, req)
	if err != nil {
		return h.handleErr(c, ctx, reqID, time.Since(start), err)
	}

	h.logger.Info("mitre-attack alerts success",
		zap.String("request_id", reqID),
		zap.Duration("duration", time.Since(start)),
		zap.String("technique_id", req.TechniqueID),
		zap.Int64("total", data.Total),
	)
	return c.JSON(http.StatusOK, data)
}

func (h *MitreAttackHandler) HealthCheck(c echo.Context) error {
	status := h.svc.GetHealthStatus(c.Request().Context())
	code := http.StatusOK
	if s, _ := status["status"].(string); s == "critical" {
		code = http.StatusServiceUnavailable
	}
	return c.JSON(code, status)
}

func (h *MitreAttackHandler) handleErr(c echo.Context, ctx context.Context, reqID string, dur time.Duration, err error) error {
	if ctx.Err() == context.DeadlineExceeded {
		return c.JSON(http.StatusGatewayTimeout, map[string]string{"error": "request timeout"})
	}
	if err.Error() == "service temporarily unavailable, please try again later" {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"error": "service temporarily unavailable",
		})
	}
	h.logger.Error("handler error",
		zap.String("request_id", reqID),
		zap.Duration("duration", dur),
		zap.Error(err),
	)
	return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

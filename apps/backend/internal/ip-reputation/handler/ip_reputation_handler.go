package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/ip-reputation/model"
	"backend/internal/ip-reputation/service"
)

type IPReputationHandler struct {
	svc    service.IPReputationService
	logger *zap.Logger
}

func NewIPReputationHandler(svc service.IPReputationService, logger *zap.Logger) *IPReputationHandler {
	return &IPReputationHandler{svc: svc, logger: logger}
}

func (h *IPReputationHandler) GetIPReputation(c echo.Context) error {
	startTime := time.Now()
	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	filters := model.IPReputationFilters{
		ReputationScore: c.QueryParam("reputation_score"),
		ThreatCategory:  c.QueryParam("threat_category"),
		Country:         c.QueryParam("country"),
	}

	h.logger.Info("processing ip reputation request",
		zap.String("request_id", requestID),
		zap.String("reputation_score", filters.ReputationScore),
		zap.String("threat_category", filters.ThreatCategory),
	)

	data, err := h.svc.GetIPReputation(ctx, filters)
	if err != nil {
		duration := time.Since(startTime)

		if ctx.Err() == context.DeadlineExceeded {
			h.logger.Error("request timeout", zap.String("request_id", requestID), zap.Duration("duration", duration), zap.Error(err))
			return c.JSON(http.StatusGatewayTimeout, map[string]string{"error": "request timeout"})
		}
		if ctx.Err() == context.Canceled {
			h.logger.Warn("request canceled", zap.String("request_id", requestID), zap.Duration("duration", duration))
			return c.JSON(http.StatusRequestTimeout, map[string]string{"error": "request canceled"})
		}
		if err.Error() == "service temporarily unavailable, please try again later" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error":   "service temporarily unavailable",
				"message": "Our systems are experiencing high load. Please try again in a moment.",
			})
		}

		h.logger.Error("failed to get ip reputation data",
			zap.String("request_id", requestID),
			zap.Duration("duration", time.Since(startTime)),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	h.logger.Info("successfully processed ip reputation request",
		zap.String("request_id", requestID),
		zap.Duration("duration", time.Since(startTime)),
		zap.Int("total_scanned_ips", data.Stats.TotalScannedIPs),
		zap.Int("malicious_ips", data.Stats.MaliciousIPs),
		zap.Int("top_ips_count", len(data.TopMaliciousIPs)),
		zap.Int("activity_count", len(data.RecentActivity)),
	)

	return c.JSON(http.StatusOK, data)
}

func (h *IPReputationHandler) HealthCheck(c echo.Context) error {
	healthStatus := h.svc.GetHealthStatus(c.Request().Context())
	status := healthStatus["status"].(string)
	httpStatus := http.StatusOK
	if status == "critical" {
		httpStatus = http.StatusServiceUnavailable
	}
	return c.JSON(httpStatus, healthStatus)
}

func (h *IPReputationHandler) InvalidateCache(c echo.Context) error {
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)
	h.logger.Info("cache invalidation requested", zap.String("request_id", requestID))

	if err := h.svc.InvalidateCache(c.Request().Context()); err != nil {
		h.logger.Error("failed to invalidate cache", zap.String("request_id", requestID), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to invalidate cache"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "cache invalidated successfully"})
}

func (h *IPReputationHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/ip-reputation", h.GetIPReputation)
	g.GET("/ip-reputation/health", h.HealthCheck)
	g.POST("/ip-reputation/cache/invalidate", h.InvalidateCache)
}
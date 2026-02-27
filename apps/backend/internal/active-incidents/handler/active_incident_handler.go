package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/active-incidents/service"
)

type ActiveIncidentHandler struct {
	service service.ActiveIncidentService
	logger  *zap.Logger
}

func NewActiveIncidentHandler(service service.ActiveIncidentService, logger *zap.Logger) *ActiveIncidentHandler {
	return &ActiveIncidentHandler{
		service: service,
		logger:  logger,
	}
}

func (h *ActiveIncidentHandler) GetActiveIncidents(c echo.Context) error {
	startTime := time.Now()

	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	h.logger.Info("processing active incidents request",
		zap.String("request_id", requestID),
		zap.String("method", c.Request().Method),
		zap.String("path", c.Path()),
	)

	filters := make(map[string]string)
	if severity := c.QueryParam("severity"); severity != "" {
		filters["severity"] = severity
	}
	if status := c.QueryParam("status"); status != "" {
		filters["status"] = status
	}
	if search := c.QueryParam("search"); search != "" {
		filters["search"] = search
	}

	data, err := h.service.GetActiveIncidentData(ctx, filters)
	if err != nil {
		duration := time.Since(startTime)

		if ctx.Err() == context.DeadlineExceeded {
			h.logger.Error("request timeout",
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
				zap.Error(err),
			)
			return c.JSON(http.StatusGatewayTimeout, map[string]string{
				"error": "request timeout",
			})
		}

		if ctx.Err() == context.Canceled {
			h.logger.Warn("request canceled by client",
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
			)
			return c.JSON(http.StatusRequestTimeout, map[string]string{
				"error": "request canceled",
			})
		}

		if err.Error() == "service temporarily unavailable, please try again later" {
			h.logger.Error("service unavailable due to circuit breaker",
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
			)
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error":   "service temporarily unavailable",
				"message": "Our systems are experiencing high load. Please try again in a moment.",
			})
		}

		h.logger.Error("failed to get active incidents data",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	duration := time.Since(startTime)
	h.logger.Info("successfully processed active incidents request",
		zap.String("request_id", requestID),
		zap.Duration("duration", duration),
	)

	return c.JSON(http.StatusOK, data)
}

func (h *ActiveIncidentHandler) GetIncidentStats(c echo.Context) error {
	ctx := c.Request().Context()
	filters := make(map[string]string)
	
	data, err := h.service.GetActiveIncidentData(ctx, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data.Stats)
}

func (h *ActiveIncidentHandler) GetIncidentTimeline(c echo.Context) error {
	ctx := c.Request().Context()
	filters := make(map[string]string)
	
	data, err := h.service.GetActiveIncidentData(ctx, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data.Timeline)
}

func (h *ActiveIncidentHandler) GetIncidentCategories(c echo.Context) error {
	ctx := c.Request().Context()
	filters := make(map[string]string)
	
	data, err := h.service.GetActiveIncidentData(ctx, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data.IncidentCategories)
}

func (h *ActiveIncidentHandler) GetTeamPerformance(c echo.Context) error {
	ctx := c.Request().Context()
	filters := make(map[string]string)
	
	data, err := h.service.GetActiveIncidentData(ctx, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data.TeamPerformance)
}

func (h *ActiveIncidentHandler) GetSLACompliance(c echo.Context) error {
	ctx := c.Request().Context()
	filters := make(map[string]string)
	
	data, err := h.service.GetActiveIncidentData(ctx, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data.SLACompliance)
}

func (h *ActiveIncidentHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.service.GetHealthStatus(ctx)

	status := healthStatus["status"].(string)
	httpStatus := http.StatusOK

	switch status {
	case "critical":
		httpStatus = http.StatusServiceUnavailable
	case "degraded":
		httpStatus = http.StatusOK
	case "healthy_with_warnings":
		httpStatus = http.StatusOK
	case "healthy":
		httpStatus = http.StatusOK
	}

	return c.JSON(httpStatus, healthStatus)
}

func (h *ActiveIncidentHandler) DetailedHealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.service.GetHealthStatus(ctx)

	healthStatus["application"] = map[string]interface{}{
		"name":    "active-incidents-service",
		"version": "1.0.0",
	}

	return c.JSON(http.StatusOK, healthStatus)
}

func (h *ActiveIncidentHandler) InvalidateCache(c echo.Context) error {
	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	h.logger.Info("cache invalidation requested",
		zap.String("request_id", requestID),
	)

	if err := h.service.InvalidateCache(ctx); err != nil {
		h.logger.Error("failed to invalidate cache",
			zap.String("request_id", requestID),
			zap.Error(err),
		)

		if err.Error() == "cache service unavailable" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error": "cache service temporarily unavailable",
			})
		}

		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to invalidate cache",
		})
	}

	h.logger.Info("cache invalidated successfully",
		zap.String("request_id", requestID),
	)

	return c.JSON(http.StatusOK, map[string]string{
		"message": "cache invalidated successfully",
	})
}

func (h *ActiveIncidentHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/active-incidents", h.GetActiveIncidents)
	g.GET("/active-incidents/stats", h.GetIncidentStats)
	g.GET("/active-incidents/timeline", h.GetIncidentTimeline)
	g.GET("/active-incidents/categories", h.GetIncidentCategories)
	g.GET("/active-incidents/team-performance", h.GetTeamPerformance)
	g.GET("/active-incidents/sla-compliance", h.GetSLACompliance)
	g.GET("/active-incidents/health", h.HealthCheck)
	g.GET("/active-incidents/health/detailed", h.DetailedHealthCheck)
	g.POST("/active-incidents/cache/invalidate", h.InvalidateCache)
}
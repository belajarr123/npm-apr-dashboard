package handler

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"backend/internal/flow-analysis/model"
	"backend/internal/flow-analysis/service"
)

type FlowAnalysisHandler struct {
	service *service.FlowAnalysisService
	logger  *zap.Logger
}

func NewFlowAnalysisHandler(service *service.FlowAnalysisService, logger *zap.Logger) *FlowAnalysisHandler {
	return &FlowAnalysisHandler{
		service: service,
		logger:  logger,
	}
}

func (h *FlowAnalysisHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.GetFlowAnalysis)
	g.GET("/health", h.HealthCheck)
	g.GET("/health/detailed", h.DetailedHealthCheck)
	g.POST("/cache/invalidate", h.InvalidateCache)
}

func (h *FlowAnalysisHandler) GetFlowAnalysis(c echo.Context) error {
	ctx := c.Request().Context()
	
	// Get time range from query param
	timeRangeStr := c.QueryParam("timeRange")
	if timeRangeStr == "" {
		timeRangeStr = "1h"
	}

	timeRange := model.TimeRange(timeRangeStr)
	
	h.logger.Info("Flow analysis request received",
		zap.String("timeRange", string(timeRange)),
		zap.String("ip", c.RealIP()),
	)

	data, err := h.service.GetFlowAnalysis(ctx, timeRange)
	if err != nil {
		h.logger.Error("Failed to get flow analysis",
			zap.Error(err),
			zap.String("timeRange", string(timeRange)),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve flow analysis data",
		})
	}

	// Add request time to context
	data.LastUpdate = time.Now().Format(time.RFC3339)

	return c.JSON(http.StatusOK, data)
}

func (h *FlowAnalysisHandler) HealthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"status": "healthy",
		"service": "flow-analysis",
	})
}

func (h *FlowAnalysisHandler) DetailedHealthCheck(c echo.Context) error {
	health := h.service.GetHealthStatus()
	health["status"] = "healthy"
	health["service"] = "flow-analysis"
	health["timestamp"] = time.Now().Format(time.RFC3339)

	return c.JSON(http.StatusOK, health)
}

func (h *FlowAnalysisHandler) InvalidateCache(c echo.Context) error {
	ctx := c.Request().Context()
	
	timeRangeStr := c.QueryParam("timeRange")
	
	var err error
	if timeRangeStr == "" {
		err = h.service.InvalidateAllCache(ctx)
		h.logger.Info("All cache invalidated", zap.String("ip", c.RealIP()))
	} else {
		timeRange := model.TimeRange(timeRangeStr)
		err = h.service.InvalidateCache(ctx, timeRange)
		h.logger.Info("Cache invalidated",
			zap.String("timeRange", string(timeRange)),
			zap.String("ip", c.RealIP()),
		)
	}

	if err != nil {
		h.logger.Error("Failed to invalidate cache", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to invalidate cache",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Cache invalidated successfully",
	})
}

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"backend/internal/anomaly/model"
	"backend/internal/anomaly/service"
)

type AnomalyHandler struct {
	service *service.AnomalyService
}

func NewAnomalyHandler(service *service.AnomalyService) *AnomalyHandler {
	return &AnomalyHandler{service: service}
}

func (h *AnomalyHandler) GetAnomalyData(c echo.Context) error {
	filters := model.AnomalyFilters{
		TimeRange: c.QueryParam("time_range"),
		Type:      c.QueryParam("type"),
		Severity:  c.QueryParam("severity"),
		Status:    c.QueryParam("status"),
		Host:      c.QueryParam("host"),
	}

	if filters.TimeRange == "" {
		filters.TimeRange = "24h"
	}
	if filters.Type == "" {
		filters.Type = "all"
	}
	if filters.Severity == "" {
		filters.Severity = "all"
	}
	if filters.Status == "" {
		filters.Status = "all"
	}

	data, err := h.service.GetAnomalyData(c.Request().Context(), filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error":   "Failed to fetch anomaly data",
			"details": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data)
}

func (h *AnomalyHandler) InvalidateCache(c echo.Context) error {
	h.service.InvalidateCache()
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Cache invalidated successfully",
	})
}

func (h *AnomalyHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/anomaly", h.GetAnomalyData)
	g.POST("/anomaly/cache/invalidate", h.InvalidateCache)
}
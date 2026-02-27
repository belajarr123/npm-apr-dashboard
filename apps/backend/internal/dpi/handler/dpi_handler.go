package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"backend/internal/dpi/model"
	"backend/internal/dpi/service"
)

type DPIHandler struct {
	service *service.DPIService
}

func NewDPIHandler(service *service.DPIService) *DPIHandler {
	return &DPIHandler{service: service}
}

func (h *DPIHandler) GetDPIData(c echo.Context) error {
	filters := model.DPIFilters{
		TimeRange: c.QueryParam("time_range"),
		Protocol:  c.QueryParam("protocol"),
		Status:    c.QueryParam("status"),
		SourceIP:  c.QueryParam("source_ip"),
		DestIP:    c.QueryParam("dest_ip"),
	}

	if filters.TimeRange == "" {
		filters.TimeRange = "24h"
	}
	if filters.Protocol == "" {
		filters.Protocol = "all"
	}
	if filters.Status == "" {
		filters.Status = "all"
	}

	data, err := h.service.GetDPIData(c.Request().Context(), filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error":   "Failed to fetch DPI data",
			"details": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data)
}

func (h *DPIHandler) InvalidateCache(c echo.Context) error {
	h.service.InvalidateCache()
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Cache invalidated successfully",
	})
}

func (h *DPIHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/dpi", h.GetDPIData)
	g.POST("/dpi/cache/invalidate", h.InvalidateCache)
}
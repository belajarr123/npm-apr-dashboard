package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"backend/internal/asn-tracking/model"
	"backend/internal/asn-tracking/service"
)

type ASNTrackingHandler struct {
	service *service.ASNTrackingService
}

func NewASNTrackingHandler(service *service.ASNTrackingService) *ASNTrackingHandler {
	return &ASNTrackingHandler{
		service: service,
	}
}

// ─── GetASNTracking ──────────────────────────────────────────────────────────
// GET /api/asn-tracking
// Query params: reputation, country, minTraffic, search

func (h *ASNTrackingHandler) GetASNTracking(c echo.Context) error {
	ctx := c.Request().Context()

	// Parse filters from query params
	filters := model.ASNFilters{
		Reputation: c.QueryParam("reputation"),
		Country:    c.QueryParam("country"),
		Search:     c.QueryParam("search"),
	}

	// Default values
	if filters.Reputation == "" {
		filters.Reputation = "all"
	}
	if filters.Country == "" {
		filters.Country = "all"
	}

	// Parse minTraffic
	if minTrafficStr := c.QueryParam("minTraffic"); minTrafficStr != "" {
		if minTraffic, err := strconv.ParseInt(minTrafficStr, 10, 64); err == nil {
			filters.MinTraffic = minTraffic
		}
	}

	// Get data from service
	data, err := h.service.GetASNTrackingData(ctx, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data)
}

// ─── RegisterRoutes ──────────────────────────────────────────────────────────

func (h *ASNTrackingHandler) RegisterRoutes(e *echo.Group) {
	e.GET("/asn-tracking", h.GetASNTracking)
}

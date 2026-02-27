package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"backend/internal/asset-inventory/model"
	"backend/internal/asset-inventory/service"
)

type AssetInventoryHandler struct {
	service *service.AssetInventoryService
}

func NewAssetInventoryHandler(service *service.AssetInventoryService) *AssetInventoryHandler {
	return &AssetInventoryHandler{
		service: service,
	}
}

// ─── GetAssetInventory ───────────────────────────────────────────────────────
// GET /api/asset-inventory
// Query params: assetType, criticality, status, search

func (h *AssetInventoryHandler) GetAssetInventory(c echo.Context) error {
	ctx := c.Request().Context()

	// Parse filters from query params
	filters := model.AssetFilters{
		AssetType:   c.QueryParam("assetType"),
		Criticality: c.QueryParam("criticality"),
		Status:      c.QueryParam("status"),
		Search:      c.QueryParam("search"),
	}

	// Default values
	if filters.AssetType == "" {
		filters.AssetType = "all"
	}
	if filters.Criticality == "" {
		filters.Criticality = "all"
	}
	if filters.Status == "" {
		filters.Status = "all"
	}

	// Get data from service
	data, err := h.service.GetAssetInventoryData(ctx, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data)
}

// ─── RegisterRoutes ──────────────────────────────────────────────────────────

func (h *AssetInventoryHandler) RegisterRoutes(e *echo.Group) {
	e.GET("/asset-inventory", h.GetAssetInventory)
}

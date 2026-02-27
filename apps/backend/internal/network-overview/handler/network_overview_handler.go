package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"backend/internal/network-overview/service"
)

type NetworkOverviewHandler struct {
	service *service.NetworkOverviewService
}

func NewNetworkOverviewHandler(service *service.NetworkOverviewService) *NetworkOverviewHandler {
	return &NetworkOverviewHandler{service: service}
}

func (h *NetworkOverviewHandler) GetNetworkOverview(c echo.Context) error {
	ctx := c.Request().Context()

	// Set timeout for the request
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	data, err := h.service.GetNetworkOverview(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data)
}

// RegisterRoutes registers the network overview routes
func (h *NetworkOverviewHandler) RegisterRoutes(router *echo.Group) {
	router.GET("/network-overview", h.GetNetworkOverview)
}
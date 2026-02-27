package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/geolocation/service"
)

type GeolocationHandler struct {
	svc    *service.GeolocationService
	logger *zap.Logger
}

func NewGeolocationHandler(svc *service.GeolocationService, logger *zap.Logger) *GeolocationHandler {
	return &GeolocationHandler{svc: svc, logger: logger}
}

// GetGeolocationData godoc
// @Summary Get geolocation analysis data
// @Description Retrieve comprehensive geolocation statistics and analytics
// @Tags geolocation
// @Produce json
// @Success 200 {object} model.GeolocationData
// @Failure 500 {object} map[string]string
// @Router /api/geolocation [get]
func (h *GeolocationHandler) GetGeolocationData(c echo.Context) error {
	data, err := h.svc.GetGeolocationData(c.Request().Context())
	if err != nil {
		h.logger.Error("failed to get geolocation data", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error":   "Failed to fetch geolocation data",
			"details": err.Error(),
		})
	}
	return c.JSON(http.StatusOK, data)
}

// InvalidateCache godoc
// @Summary Invalidate geolocation cache
// @Description Force refresh of cached geolocation data
// @Tags geolocation
// @Produce json
// @Success 200 {object} map[string]string
// @Router /api/geolocation/cache/invalidate [post]
func (h *GeolocationHandler) InvalidateCache(c echo.Context) error {
	h.svc.InvalidateCache()
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Cache invalidated successfully",
	})
}

// RegisterRoutes registers all geolocation routes
func (h *GeolocationHandler) RegisterRoutes(g *echo.Group) {
	geo := g.Group("/geolocation")
	geo.GET("", h.GetGeolocationData)
	geo.POST("/cache/invalidate", h.InvalidateCache)
}
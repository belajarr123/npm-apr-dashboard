package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/network-mapping/model"
	"backend/internal/network-mapping/service"
)

type NetworkMappingHandler struct {
	svc    service.NetworkMappingService
	logger *zap.Logger
}

func NewNetworkMappingHandler(svc service.NetworkMappingService, logger *zap.Logger) *NetworkMappingHandler {
	return &NetworkMappingHandler{
		svc:    svc,
		logger: logger,
	}
}

func (h *NetworkMappingHandler) GetNetworkMapping(c echo.Context) error {
	startTime := time.Now()

	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	// Parse query parameters
	deviceType := c.QueryParam("device_type")
	if deviceType == "" {
		deviceType = "all"
	}

	status := c.QueryParam("status")
	if status == "" {
		status = "all"
	}

	subnet := c.QueryParam("subnet")

	h.logger.Info("processing network mapping request",
		zap.String("request_id", requestID),
		zap.String("method", c.Request().Method),
		zap.String("path", c.Path()),
		zap.String("device_type_filter", deviceType),
		zap.String("status_filter", status),
		zap.String("subnet_filter", subnet),
	)

	filters := model.NetworkFilters{
		DeviceType: deviceType,
		Status:     status,
		Subnet:     subnet,
	}

	data, err := h.svc.GetNetworkMapping(ctx, filters)
	if err != nil {
		duration := time.Since(startTime)

		// Error handling dengan context awareness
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

		// Cek jika error dari circuit breaker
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

		h.logger.Error("failed to get network mapping data",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	duration := time.Since(startTime)
	h.logger.Info("successfully processed network mapping request",
		zap.String("request_id", requestID),
		zap.Duration("duration", duration),
		zap.Int("discovered_devices", data.Stats.DiscoveredDevices),
		zap.Int("network_segments", data.Stats.NetworkSegments),
		zap.Int("devices_count", len(data.Devices)),
		zap.Int("nodes_count", len(data.NetworkGraph.Nodes)),
		zap.Int("edges_count", len(data.NetworkGraph.Edges)),
	)

	return c.JSON(http.StatusOK, data)
}

// HealthCheck endpoint yang menampilkan status lengkap termasuk circuit breakers
func (h *NetworkMappingHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.svc.GetHealthStatus(ctx)

	// Tentukan HTTP status code berdasarkan overall status
	status := healthStatus["status"].(string)
	httpStatus := http.StatusOK

	switch status {
	case "critical":
		httpStatus = http.StatusServiceUnavailable
	case "degraded":
		httpStatus = http.StatusOK // Masih bisa serve traffic
	case "healthy_with_warnings":
		httpStatus = http.StatusOK
	case "healthy":
		httpStatus = http.StatusOK
	}

	return c.JSON(httpStatus, healthStatus)
}

// DetailedHealthCheck endpoint yang lebih detail untuk ops/monitoring
func (h *NetworkMappingHandler) DetailedHealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	healthStatus := h.svc.GetHealthStatus(ctx)

	// Tambahkan informasi aplikasi
	healthStatus["application"] = map[string]interface{}{
		"name":    "network-mapping-service",
		"version": "1.0.0",
	}

	return c.JSON(http.StatusOK, healthStatus)
}

// InvalidateCache endpoint untuk admin force refresh
func (h *NetworkMappingHandler) InvalidateCache(c echo.Context) error {
	ctx := c.Request().Context()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	h.logger.Info("cache invalidation requested",
		zap.String("request_id", requestID),
	)

	if err := h.svc.InvalidateCache(ctx); err != nil {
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

func (h *NetworkMappingHandler) RegisterRoutes(g *echo.Group) {
	// Public endpoints
	g.GET("/network-mapping", h.GetNetworkMapping)
	g.GET("/health", h.HealthCheck)

	// Admin/monitoring endpoints (sebaiknya dilindungi dengan auth)
	g.GET("/health/detailed", h.DetailedHealthCheck)
	g.POST("/cache/invalidate", h.InvalidateCache)
}

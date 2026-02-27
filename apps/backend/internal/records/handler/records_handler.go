package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"backend/internal/records/model"
	"backend/internal/records/service"
)

type RecordsHandler struct {
	svc    *service.RecordsService
	logger *zap.Logger
}

func NewRecordsHandler(svc *service.RecordsService, logger *zap.Logger) *RecordsHandler {
	return &RecordsHandler{svc: svc, logger: logger}
}

// GetRecords godoc
// @Summary     Get filtered records from OpenSearch
// @Description Returns paginated records from Suricata + Zeek indices with filter and query support
// @Tags        records
// @Accept      json
// @Produce     json
// @Param       body body model.RecordsRequest true "Query parameters"
// @Success     200 {object} model.RecordsResponse
// @Router      /records [post]
func (h *RecordsHandler) GetRecords(c echo.Context) error {
	startTime := time.Now()
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	var req model.RecordsRequest
	if err := c.Bind(&req); err != nil {
		h.logger.Warn("invalid request body",
			zap.String("request_id", requestID),
			zap.Error(err),
		)
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error":   "invalid_request",
			"message": "Request body tidak valid: " + err.Error(),
		})
	}

	// Validate pagination
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 25
	}
	if req.PageSize > 1000 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error":   "page_size_too_large",
			"message": "page_size maksimal 1000",
		})
	}

	h.logger.Info("records query request",
		zap.String("request_id", requestID),
		zap.Int("page", req.Page),
		zap.Int("page_size", req.PageSize),
		zap.Int("filter_count", len(req.Filters)),
		zap.String("time_range", req.TimeRange),
	)

	ctx := c.Request().Context()
	data, err := h.svc.GetRecords(ctx, req)
	if err != nil {
		duration := time.Since(startTime)

		if ctx.Err() == context.DeadlineExceeded {
			h.logger.Error("records request timeout",
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
			)
			return c.JSON(http.StatusGatewayTimeout, map[string]string{
				"error": "request timeout",
			})
		}

		if err.Error() == "service temporarily unavailable, please try again later" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error":   "service_unavailable",
				"message": "Service sedang dalam kondisi high load. Silakan coba lagi.",
			})
		}

		h.logger.Error("failed to fetch records",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal_server_error",
		})
	}

	duration := time.Since(startTime)
	h.logger.Info("records request completed",
		zap.String("request_id", requestID),
		zap.Duration("duration", duration),
		zap.Int64("total", data.Total),
		zap.Int("returned", len(data.Records)),
		zap.Int("took_ms", data.Took),
	)

	return c.JSON(http.StatusOK, data)
}

// GetAvailableFields godoc
// @Summary  Get all available fields for filter/column picker
// @Tags     records
// @Produce  json
// @Success  200 {array} model.AvailableField
// @Router   /records/fields [get]
func (h *RecordsHandler) GetAvailableFields(c echo.Context) error {
	fields := h.svc.GetAvailableFields()
	return c.JSON(http.StatusOK, map[string]interface{}{
		"fields": fields,
	})
}

// HealthCheck godoc
// @Summary  Records service health check
// @Tags     records
// @Produce  json
// @Success  200
// @Router   /records/health [get]
func (h *RecordsHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()
	status := h.svc.GetHealthStatus(ctx)

	httpStatus := http.StatusOK
	if s, ok := status["status"].(string); ok && s == "critical" {
		httpStatus = http.StatusServiceUnavailable
	}

	return c.JSON(httpStatus, status)
}

// RegisterRoutes mendaftarkan semua route ke echo group
func (h *RecordsHandler) RegisterRoutes(g *echo.Group) {
	g.POST("/records", h.GetRecords)
	g.GET("/records/fields", h.GetAvailableFields)
	g.GET("/records/health", h.HealthCheck)
}

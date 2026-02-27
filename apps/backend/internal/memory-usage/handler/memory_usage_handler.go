package handler

import (
	"net/http"

	"backend/internal/memory-usage/model"
	"backend/internal/memory-usage/service"

	"github.com/labstack/echo/v4"
)

type MemoryUsageHandler struct {
	service service.MemoryUsageService
}

func NewMemoryUsageHandler(service service.MemoryUsageService) *MemoryUsageHandler {
	return &MemoryUsageHandler{service: service}
}

func (h *MemoryUsageHandler) GetMemoryUsage(c echo.Context) error {
	timeRangeStr := c.QueryParam("timeRange")
	if timeRangeStr == "" {
		timeRangeStr = "1h"
	}

	timeRange := model.TimeRange(timeRangeStr)

	data, err := h.service.GetMemoryUsageData(c.Request().Context(), timeRange)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data)
}

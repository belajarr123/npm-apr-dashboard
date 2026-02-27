package handler

import (
	"net/http"

	"backend/internal/cpu-usage/model"
	"backend/internal/cpu-usage/service"

	"github.com/labstack/echo/v4"
)

type CPUUsageHandler struct {
	service service.CPUUsageService
}

func NewCPUUsageHandler(service service.CPUUsageService) *CPUUsageHandler {
	return &CPUUsageHandler{service: service}
}

func (h *CPUUsageHandler) GetCPUUsage(c echo.Context) error {
	timeRangeStr := c.QueryParam("timeRange")
	if timeRangeStr == "" {
		timeRangeStr = "1h"
	}

	timeRange := model.TimeRange(timeRangeStr)

	data, err := h.service.GetCPUUsageData(c.Request().Context(), timeRange)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data)
}

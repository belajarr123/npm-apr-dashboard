package handler

import (
	"net/http"
	"github.com/labstack/echo/v4"
	"backend/internal/transaction-tracing/model"
	"backend/internal/transaction-tracing/service"
)

type TransactionTracingHandler struct {
	service service.TransactionTracingService
}

func NewTransactionTracingHandler(service service.TransactionTracingService) *TransactionTracingHandler {
	return &TransactionTracingHandler{service: service}
}

func (h *TransactionTracingHandler) GetDashboard(c echo.Context) error {
	timeRange := c.QueryParam("time_range")
	if timeRange == "" {
		timeRange = "1h"
	}
	
	dashboard, err := h.service.GetDashboard(c.Request().Context(), model.TimeRange(timeRange))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, dashboard)
}

func (h *TransactionTracingHandler) GetTraceStats(c echo.Context) error {
	timeRange := c.QueryParam("time_range")
	if timeRange == "" {
		timeRange = "1h"
	}
	
	stats, err := h.service.GetTraceStats(c.Request().Context(), model.TimeRange(timeRange))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, stats)
}

func (h *TransactionTracingHandler) SearchTraces(c echo.Context) error {
	var req model.TraceSearchRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	
	traces, err := h.service.SearchTraces(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, traces)
}

func (h *TransactionTracingHandler) GetTraceDetails(c echo.Context) error {
	traceID := c.Param("traceId")
	
	details, err := h.service.GetTraceDetails(c.Request().Context(), traceID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, details)
}

func (h *TransactionTracingHandler) GetServiceDependencies(c echo.Context) error {
	timeRange := c.QueryParam("time_range")
	if timeRange == "" {
		timeRange = "1h"
	}
	
	dependencies, err := h.service.GetServiceDependencies(c.Request().Context(), model.TimeRange(timeRange))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, dependencies)
}

func (h *TransactionTracingHandler) GetDurationDistribution(c echo.Context) error {
	timeRange := c.QueryParam("time_range")
	if timeRange == "" {
		timeRange = "1h"
	}
	
	distribution, err := h.service.GetDurationDistribution(c.Request().Context(), model.TimeRange(timeRange))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, distribution)
}
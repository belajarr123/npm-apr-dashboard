package handler

import (
	"net/http"
	"github.com/labstack/echo/v4"
	"backend/internal/session-analysis/model"
	"backend/internal/session-analysis/service"
)

type SessionAnalysisHandler struct {
	service *service.SessionAnalysisService
}

func NewSessionAnalysisHandler(service *service.SessionAnalysisService) *SessionAnalysisHandler {
	return &SessionAnalysisHandler{service: service}
}

func (h *SessionAnalysisHandler) GetSessionAnalysis(c echo.Context) error {
	ctx := c.Request().Context()
	
	filters := model.SessionFilters{
		Protocol: c.QueryParam("protocol"),
		State:    c.QueryParam("state"),
		Search:   c.QueryParam("search"),
	}
	
	if filters.Protocol == "" {
		filters.Protocol = "all"
	}
	if filters.State == "" {
		filters.State = "all"
	}
	
	data, err := h.service.GetSessionAnalysisData(ctx, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": err.Error(),
		})
	}
	
	return c.JSON(http.StatusOK, data)
}

func (h *SessionAnalysisHandler) RegisterRoutes(e *echo.Group) {
	e.GET("/session-analysis", h.GetSessionAnalysis)
}

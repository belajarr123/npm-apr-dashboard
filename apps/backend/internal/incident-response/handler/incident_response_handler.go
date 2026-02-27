package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"backend/internal/incident-response/service"
)

type IncidentResponseHandler struct {
	service *service.IncidentResponseService
}

func NewIncidentResponseHandler(service *service.IncidentResponseService) *IncidentResponseHandler {
	return &IncidentResponseHandler{
		service: service,
	}
}

// GetAllData retrieves all incident response data
func (h *IncidentResponseHandler) GetAllData(c echo.Context) error {
	data, err := h.service.GetAllData(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data)
}

// GetResponseStats retrieves response statistics
func (h *IncidentResponseHandler) GetResponseStats(c echo.Context) error {
	stats, err := h.service.GetResponseStats(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, stats)
}

// GetWorkflowPhases retrieves workflow phases
func (h *IncidentResponseHandler) GetWorkflowPhases(c echo.Context) error {
	phases, err := h.service.GetWorkflowPhases(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, phases)
}

// GetActivePlaybooks retrieves active playbooks
func (h *IncidentResponseHandler) GetActivePlaybooks(c echo.Context) error {
	playbooks, err := h.service.GetActivePlaybooks(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, playbooks)
}

// GetPlaybookLibrary retrieves playbook library
func (h *IncidentResponseHandler) GetPlaybookLibrary(c echo.Context) error {
	library, err := h.service.GetPlaybookLibrary(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, library)
}

// GetCommunicationLog retrieves communication logs
func (h *IncidentResponseHandler) GetCommunicationLog(c echo.Context) error {
	limit := 20
	if limitParam := c.QueryParam("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 {
			limit = l
		}
	}

	logs, err := h.service.GetCommunicationLog(c.Request().Context(), limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, logs)
}

// RegisterRoutes registers all incident response routes
func (h *IncidentResponseHandler) RegisterRoutes(e *echo.Echo) {
	ir := e.Group("/api/incident-response")
	
	ir.GET("", h.GetAllData)
	ir.GET("/stats", h.GetResponseStats)
	ir.GET("/workflow-phases", h.GetWorkflowPhases)
	ir.GET("/active-playbooks", h.GetActivePlaybooks)
	ir.GET("/playbook-library", h.GetPlaybookLibrary)
	ir.GET("/communication-log", h.GetCommunicationLog)
}

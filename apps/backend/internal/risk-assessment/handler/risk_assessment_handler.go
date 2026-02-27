package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"backend/internal/risk-assessment/service"
)

type RiskAssessmentHandler struct {
	service *service.RiskAssessmentService
}

func NewRiskAssessmentHandler(service *service.RiskAssessmentService) *RiskAssessmentHandler {
	return &RiskAssessmentHandler{
		service: service,
	}
}

// GetAllData retrieves all risk assessment data
func (h *RiskAssessmentHandler) GetAllData(c echo.Context) error {
	data, err := h.service.GetAllData(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, data)
}

// GetRiskStats retrieves risk statistics
func (h *RiskAssessmentHandler) GetRiskStats(c echo.Context) error {
	stats, err := h.service.GetRiskStats(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, stats)
}

// GetTopRisks retrieves top risks
func (h *RiskAssessmentHandler) GetTopRisks(c echo.Context) error {
	limit := 20
	if limitParam := c.QueryParam("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 {
			limit = l
		}
	}

	severity := c.QueryParam("severity")
	category := c.QueryParam("category")

	risks, err := h.service.GetTopRisks(c.Request().Context(), limit, severity, category)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, risks)
}

// GetRiskHeatmap retrieves risk heatmap
func (h *RiskAssessmentHandler) GetRiskHeatmap(c echo.Context) error {
	heatmap, err := h.service.GetRiskHeatmap(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, heatmap)
}

// GetRiskCategories retrieves risk categories
func (h *RiskAssessmentHandler) GetRiskCategories(c echo.Context) error {
	categories, err := h.service.GetRiskCategories(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, categories)
}

// GetRiskTrends retrieves risk trends
func (h *RiskAssessmentHandler) GetRiskTrends(c echo.Context) error {
	months := 6
	if monthsParam := c.QueryParam("months"); monthsParam != "" {
		if m, err := strconv.Atoi(monthsParam); err == nil && m > 0 {
			months = m
		}
	}

	trends, err := h.service.GetRiskTrends(c.Request().Context(), months)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, trends)
}

// GetTreatmentPlans retrieves treatment plans
func (h *RiskAssessmentHandler) GetTreatmentPlans(c echo.Context) error {
	plans, err := h.service.GetTreatmentPlans(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, plans)
}

// GetComplianceMetrics retrieves compliance metrics
func (h *RiskAssessmentHandler) GetComplianceMetrics(c echo.Context) error {
	metrics, err := h.service.GetComplianceMetrics(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, metrics)
}

// SearchRisks searches risks
func (h *RiskAssessmentHandler) SearchRisks(c echo.Context) error {
	query := c.QueryParam("q")
	if query == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "query parameter 'q' is required",
		})
	}

	limit := 50
	if limitParam := c.QueryParam("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 {
			limit = l
		}
	}

	risks, err := h.service.SearchRisks(c.Request().Context(), query, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, risks)
}

// RegisterRoutes registers all risk assessment routes
func (h *RiskAssessmentHandler) RegisterRoutes(e *echo.Echo) {
	risk := e.Group("/api/risk-assessment")

	risk.GET("", h.GetAllData)
	risk.GET("/stats", h.GetRiskStats)
	risk.GET("/top-risks", h.GetTopRisks)
	risk.GET("/heatmap", h.GetRiskHeatmap)
	risk.GET("/categories", h.GetRiskCategories)
	risk.GET("/trends", h.GetRiskTrends)
	risk.GET("/treatment-plans", h.GetTreatmentPlans)
	risk.GET("/compliance-metrics", h.GetComplianceMetrics)
	risk.GET("/search", h.SearchRisks)
}

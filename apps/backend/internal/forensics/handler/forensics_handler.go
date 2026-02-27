package handler

import (
	"encoding/json"
	"net/http"

	"backend/internal/forensics/model"
	"backend/internal/forensics/service"
)

type ForensicsHandler struct {
	service service.ForensicsService
}

func NewForensicsHandler(service service.ForensicsService) *ForensicsHandler {
	return &ForensicsHandler{service: service}
}

func (h *ForensicsHandler) GetForensics(w http.ResponseWriter, r *http.Request) {
	timeRange := r.URL.Query().Get("timeRange")
	if timeRange == "" {
		timeRange = "1h"
	}

	caseID := r.URL.Query().Get("caseId")
	evidenceID := r.URL.Query().Get("evidenceId")

	tr := model.TimeRange(timeRange)
	data, err := h.service.GetForensicsData(r.Context(), tr, caseID, evidenceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

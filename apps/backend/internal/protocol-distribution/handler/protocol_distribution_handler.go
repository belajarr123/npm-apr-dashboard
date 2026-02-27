package handler

import (
	"encoding/json"
	"net/http"

	"backend/internal/protocol-distribution/model"
	"backend/internal/protocol-distribution/service"
)

type ProtocolDistributionHandler struct {
	service service.ProtocolDistributionService
}

func NewProtocolDistributionHandler(service service.ProtocolDistributionService) *ProtocolDistributionHandler {
	return &ProtocolDistributionHandler{service: service}
}

func (h *ProtocolDistributionHandler) GetProtocolDistribution(w http.ResponseWriter, r *http.Request) {
	timeRange := r.URL.Query().Get("timeRange")
	if timeRange == "" {
		timeRange = "24h"
	}

	tr := model.TimeRange(timeRange)
	data, err := h.service.GetProtocolDistributionData(r.Context(), tr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

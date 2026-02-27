package handler

import (
	"encoding/json"
	"net/http"
	"backend/internal/threat-feeds/service"
)

type ThreatFeedsHandler struct {
	service service.ThreatFeedsService
}

func NewThreatFeedsHandler(service service.ThreatFeedsService) *ThreatFeedsHandler {
	return &ThreatFeedsHandler{
		service: service,
	}
}

func (h *ThreatFeedsHandler) GetThreatFeeds(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get threat type filter from query params
	threatType := r.URL.Query().Get("threatType")
	if threatType == "" {
		threatType = "all"
	}

	data, err := h.service.GetThreatFeeds(ctx, threatType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"backend/internal/top-talker/circuitbreaker"
	"backend/internal/top-talker/model"
	"backend/internal/top-talker/service"
)

type TopTalkerHandler struct {
	service service.TopTalkerService
	logger  *zap.Logger
}

func NewTopTalkerHandler(service service.TopTalkerService, logger *zap.Logger) *TopTalkerHandler {
	return &TopTalkerHandler{
		service: service,
		logger:  logger,
	}
}

func (h *TopTalkerHandler) GetTopTalker(w http.ResponseWriter, r *http.Request) {
	timeRange := r.URL.Query().Get("timeRange")
	if timeRange == "" {
		timeRange = "1h"
	}

	h.logger.Info("top-talker request received",
		zap.String("time_range", timeRange),
		zap.String("method", r.Method),
		zap.String("remote_addr", r.RemoteAddr),
	)

	tr := model.TimeRange(timeRange)
	
	// Validate time range
	validRanges := map[model.TimeRange]bool{
		model.TimeRange1H:  true,
		model.TimeRange6H:  true,
		model.TimeRange24H: true,
		model.TimeRange7D:  true,
		model.TimeRange30D: true,
	}
	
	if !validRanges[tr] {
		h.logger.Warn("invalid time range",
			zap.String("time_range", timeRange),
		)
		http.Error(w, "Invalid time range. Valid values: 1h, 6h, 24h, 7d, 30d", http.StatusBadRequest)
		return
	}

	data, err := h.service.GetTopTalkerData(r.Context(), tr)
	
	if err != nil {
		h.logger.Error("failed to get top talker data",
			zap.String("time_range", string(tr)),
			zap.Error(err),
		)

		if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
			h.logger.Warn("circuit breaker is open",
				zap.String("time_range", string(tr)),
			)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Service temporarily unavailable, please try again later",
			})
			return
		}

		if errors.Is(err, circuitbreaker.ErrTooManyRequests) {
			h.logger.Warn("too many requests",
				zap.String("time_range", string(tr)),
			)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Too many requests, please try again later",
			})
			return
		}

		// Generic error
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Internal server error",
		})
		return
	}

	h.logger.Info("top-talker request successful",
		zap.String("time_range", string(tr)),
		zap.Int("hosts_count", len(data.TopTalkersByBytes)),
		zap.Int("conversations_count", len(data.TopConversations)),
	)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode response",
			zap.Error(err),
		)
	}
}

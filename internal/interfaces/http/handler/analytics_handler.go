package handler

import (
	"net/http"

	"github.com/oziev02/SalesTracker/internal/application/usecase"
	appvalidator "github.com/oziev02/SalesTracker/internal/application/validator"
	"github.com/oziev02/SalesTracker/internal/domain/repository"
	"github.com/oziev02/SalesTracker/internal/infrastructure/logger"
)

// AnalyticsHandler handles analytics requests
type AnalyticsHandler struct {
	analyticsUseCase *usecase.AnalyticsUseCase
	logger           *logger.Logger
}

// NewAnalyticsHandler creates a new analytics handler
func NewAnalyticsHandler(analyticsUseCase *usecase.AnalyticsUseCase, logger *logger.Logger) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsUseCase: analyticsUseCase,
		logger:           logger,
	}
}

// GetAnalytics handles GET /analytics
func (h *AnalyticsHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	h.logger.Debug("GetAnalytics request received")
	
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	if err := appvalidator.ValidateDateRange(from, to); err != nil {
		h.logger.Warn("Invalid date range: from=%s, to=%s, error=%v", from, to, err)
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	filters := repository.FilterParams{
		FromDate: from,
		ToDate:   to,
	}

	if typeFilter := r.URL.Query().Get("type"); typeFilter != "" {
		filters.Type = typeFilter
	}
	if categoryFilter := r.URL.Query().Get("category"); categoryFilter != "" {
		filters.Category = categoryFilter
	}

	analytics, err := h.analyticsUseCase.GetAnalytics(filters)
	if err != nil {
		h.logger.Error("Failed to get analytics: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("Analytics calculated successfully: count=%d, sum=%.2f", analytics.Count, analytics.Sum)
	respondWithJSON(w, http.StatusOK, analytics)
}


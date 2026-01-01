package handler

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"github.com/oziev02/SalesTracker/internal/application/usecase"
	"github.com/oziev02/SalesTracker/internal/domain/repository"
	"github.com/oziev02/SalesTracker/internal/infrastructure/logger"
)

// CSVHandler handles CSV export requests
type CSVHandler struct {
	itemUseCase *usecase.ItemUseCase
	logger      *logger.Logger
}

// NewCSVHandler creates a new CSV handler
func NewCSVHandler(itemUseCase *usecase.ItemUseCase, logger *logger.Logger) *CSVHandler {
	return &CSVHandler{
		itemUseCase: itemUseCase,
		logger:      logger,
	}
}

// ExportItems handles GET /items/export/csv
func (h *CSVHandler) ExportItems(w http.ResponseWriter, r *http.Request) {
	h.logger.Debug("CSV export request received")
	
	filters := repository.FilterParams{}

	if typeFilter := r.URL.Query().Get("type"); typeFilter != "" {
		filters.Type = typeFilter
	}
	if categoryFilter := r.URL.Query().Get("category"); categoryFilter != "" {
		filters.Category = categoryFilter
	}
	if fromDate := r.URL.Query().Get("from"); fromDate != "" {
		filters.FromDate = fromDate
	}
	if toDate := r.URL.Query().Get("to"); toDate != "" {
		filters.ToDate = toDate
	}

	items, err := h.itemUseCase.GetAll(filters)
	if err != nil {
		h.logger.Error("Failed to get items for CSV export: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("CSV export completed: %d items exported", len(items))

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=items.csv")

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write header
	header := []string{"ID", "Type", "Amount", "Date", "Category", "Notes", "Created At", "Updated At"}
	if err := writer.Write(header); err != nil {
		return
	}

	// Write data
	for _, item := range items {
		record := []string{
			strconv.FormatInt(item.ID, 10),
			item.Type,
			strconv.FormatFloat(item.Amount, 'f', 2, 64),
			item.Date.Format("2006-01-02"),
			item.Category,
			item.Notes,
			item.CreatedAt.Format(time.RFC3339),
			item.UpdatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(record); err != nil {
			return
		}
	}
}


package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/oziev02/SalesTracker/internal/application/dto"
	"github.com/oziev02/SalesTracker/internal/application/usecase"
	domainerrors "github.com/oziev02/SalesTracker/internal/domain/errors"
	"github.com/oziev02/SalesTracker/internal/domain/repository"
	"github.com/oziev02/SalesTracker/internal/infrastructure/logger"
)

// ItemHandler handles HTTP requests for items
type ItemHandler struct {
	itemUseCase *usecase.ItemUseCase
	logger      *logger.Logger
}

// NewItemHandler creates a new item handler
func NewItemHandler(itemUseCase *usecase.ItemUseCase, logger *logger.Logger) *ItemHandler {
	return &ItemHandler{
		itemUseCase: itemUseCase,
		logger:      logger,
	}
}

// CreateItem handles POST /items
func (h *ItemHandler) CreateItem(w http.ResponseWriter, r *http.Request) {
	h.logger.Debug("CreateItem request received")
	
	var req dto.CreateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Failed to decode request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	item, err := h.itemUseCase.Create(&req)
	if err != nil {
		h.logger.Error("Failed to create item: %v", err)
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.logger.Info("Item created successfully with ID: %d", item.ID)
	respondWithJSON(w, http.StatusCreated, item)
}

// GetItem handles GET /items/{id}
func (h *ItemHandler) GetItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid item ID")
		return
	}

	item, err := h.itemUseCase.GetByID(id)
	if err != nil {
		if errors.Is(err, domainerrors.ErrItemNotFound) {
			h.logger.Warn("Item not found: ID=%d", id)
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			h.logger.Error("Failed to get item: %v", err)
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	h.logger.Debug("Item retrieved successfully: ID=%d", id)

	respondWithJSON(w, http.StatusOK, item)
}

// GetAllItems handles GET /items
func (h *ItemHandler) GetAllItems(w http.ResponseWriter, r *http.Request) {
	filters := repository.FilterParams{}

	// Extract query parameters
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
	if sortBy := r.URL.Query().Get("sort_by"); sortBy != "" {
		filters.SortBy = sortBy
	}
	if sortOrder := r.URL.Query().Get("sort_order"); sortOrder != "" {
		filters.SortOrder = sortOrder
	}

	items, err := h.itemUseCase.GetAll(filters)
	if err != nil {
		h.logger.Error("Failed to get items: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Debug("Retrieved %d items", len(items))
	respondWithJSON(w, http.StatusOK, items)
}

// UpdateItem handles PUT /items/{id}
func (h *ItemHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid item ID")
		return
	}

	var req dto.UpdateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	item, err := h.itemUseCase.Update(id, &req)
	if err != nil {
		if errors.Is(err, domainerrors.ErrItemNotFound) {
			h.logger.Warn("Item not found for update: ID=%d", id)
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			h.logger.Error("Failed to update item: %v", err)
			respondWithError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	h.logger.Info("Item updated successfully: ID=%d", id)

	respondWithJSON(w, http.StatusOK, item)
}

// DeleteItem handles DELETE /items/{id}
func (h *ItemHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid item ID")
		return
	}

	if err := h.itemUseCase.Delete(id); err != nil {
		if errors.Is(err, domainerrors.ErrItemNotFound) {
			h.logger.Warn("Item not found for deletion: ID=%d", id)
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			h.logger.Error("Failed to delete item: %v", err)
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	h.logger.Info("Item deleted successfully: ID=%d", id)

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Item deleted successfully"})
}


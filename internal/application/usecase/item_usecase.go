package usecase

import (
	"fmt"
	"time"

	"github.com/oziev02/SalesTracker/internal/application/dto"
	"github.com/oziev02/SalesTracker/internal/domain/entity"
	"github.com/oziev02/SalesTracker/internal/domain/repository"
	"github.com/oziev02/SalesTracker/internal/infrastructure/logger"
)

// ItemUseCase handles item business logic (Use Case - Application Layer)
type ItemUseCase struct {
	itemRepo repository.ItemRepository
	logger   *logger.Logger
}

// NewItemUseCase creates a new item use case
func NewItemUseCase(itemRepo repository.ItemRepository, logger *logger.Logger) *ItemUseCase {
	return &ItemUseCase{
		itemRepo: itemRepo,
		logger:   logger,
	}
}

// Create creates a new item
func (uc *ItemUseCase) Create(req *dto.CreateItemRequest) (*dto.ItemResponse, error) {
	uc.logger.Debug("Creating new item: type=%s, amount=%.2f, category=%s", req.Type, req.Amount, req.Category)
	
	// Parse date
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		uc.logger.Warn("Invalid date format: %s, error: %v", req.Date, err)
		return nil, fmt.Errorf("invalid date format: %w", err)
	}

	// Create domain entity
	item := &entity.Item{
		Type:     entity.ItemType(req.Type),
		Amount:   req.Amount,
		Date:     date,
		Category: req.Category,
		Notes:    req.Notes,
	}

	// Validate entity
	if err := item.Validate(); err != nil {
		uc.logger.Warn("Item validation failed: %v", err)
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Save via repository
	createdItem, err := uc.itemRepo.Create(item)
	if err != nil {
		uc.logger.Error("Failed to create item in repository: %v", err)
		return nil, fmt.Errorf("failed to create item: %w", err)
	}

	uc.logger.Info("Item created successfully: ID=%d", createdItem.ID)
	return toItemResponse(createdItem), nil
}

// GetByID retrieves an item by ID
func (uc *ItemUseCase) GetByID(id int64) (*dto.ItemResponse, error) {
	uc.logger.Debug("Getting item by ID: %d", id)
	
	item, err := uc.itemRepo.GetByID(id)
	if err != nil {
		uc.logger.Warn("Failed to get item by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get item: %w", err)
	}
	
	uc.logger.Debug("Item retrieved successfully: ID=%d", id)
	return toItemResponse(item), nil
}

// GetAll retrieves all items with filters
func (uc *ItemUseCase) GetAll(filters repository.FilterParams) ([]*dto.ItemResponse, error) {
	uc.logger.Debug("Getting all items with filters: type=%s, category=%s", filters.Type, filters.Category)
	
	items, err := uc.itemRepo.GetAll(filters)
	if err != nil {
		uc.logger.Error("Failed to get items: %v", err)
		return nil, fmt.Errorf("failed to get items: %w", err)
	}

	responses := make([]*dto.ItemResponse, len(items))
	for i, item := range items {
		responses[i] = toItemResponse(item)
	}

	uc.logger.Debug("Retrieved %d items", len(responses))
	return responses, nil
}

// Update updates an existing item
func (uc *ItemUseCase) Update(id int64, req *dto.UpdateItemRequest) (*dto.ItemResponse, error) {
	uc.logger.Debug("Updating item: ID=%d", id)
	
	// Parse date
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		uc.logger.Warn("Invalid date format: %s, error: %v", req.Date, err)
		return nil, fmt.Errorf("invalid date format: %w", err)
	}

	// Create domain entity
	item := &entity.Item{
		Type:     entity.ItemType(req.Type),
		Amount:   req.Amount,
		Date:     date,
		Category: req.Category,
		Notes:    req.Notes,
	}

	// Validate entity
	if err := item.Validate(); err != nil {
		uc.logger.Warn("Item validation failed: %v", err)
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Update via repository
	updatedItem, err := uc.itemRepo.Update(id, item)
	if err != nil {
		uc.logger.Error("Failed to update item in repository: %v", err)
		return nil, fmt.Errorf("failed to update item: %w", err)
	}

	uc.logger.Info("Item updated successfully: ID=%d", id)
	return toItemResponse(updatedItem), nil
}

// Delete deletes an item by ID
func (uc *ItemUseCase) Delete(id int64) error {
	uc.logger.Debug("Deleting item: ID=%d", id)
	
	if err := uc.itemRepo.Delete(id); err != nil {
		uc.logger.Error("Failed to delete item in repository: %v", err)
		return fmt.Errorf("failed to delete item: %w", err)
	}

	uc.logger.Info("Item deleted successfully: ID=%d", id)
	return nil
}

// toItemResponse converts domain entity to DTO
func toItemResponse(item *entity.Item) *dto.ItemResponse {
	return &dto.ItemResponse{
		ID:        item.ID,
		Type:      string(item.Type),
		Amount:    item.Amount,
		Date:      item.Date,
		Category:  item.Category,
		Notes:     item.Notes,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}


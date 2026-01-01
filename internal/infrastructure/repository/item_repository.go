package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/oziev02/SalesTracker/internal/domain/entity"
	domainerrors "github.com/oziev02/SalesTracker/internal/domain/errors"
	"github.com/oziev02/SalesTracker/internal/domain/repository"
)

// itemRepository implements ItemRepository interface
type itemRepository struct {
	db *sqlx.DB
}

// NewItemRepository creates a new item repository
func NewItemRepository(db *sqlx.DB) repository.ItemRepository {
	return &itemRepository{db: db}
}

// Create creates a new item
func (r *itemRepository) Create(item *entity.Item) (*entity.Item, error) {
	query := `
		INSERT INTO items (type, amount, date, category, notes)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		string(item.Type),
		item.Amount,
		item.Date,
		item.Category,
		item.Notes,
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create item: %w", err)
	}

	return item, nil
}

// GetByID retrieves an item by ID
func (r *itemRepository) GetByID(id int64) (*entity.Item, error) {
	var itemType string
	item := &entity.Item{}
	query := `SELECT id, type, amount, date, category, notes, created_at, updated_at
			  FROM items WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.ID,
		&itemType,
		&item.Amount,
		&item.Date,
		&item.Category,
		&item.Notes,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w", domainerrors.ErrItemNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get item: %w", err)
	}

	item.Type = entity.ItemType(itemType)
	return item, nil
}

// GetAll retrieves all items with optional filters
func (r *itemRepository) GetAll(filters repository.FilterParams) ([]*entity.Item, error) {
	var items []*entity.Item
	query := `SELECT id, type, amount, date, category, notes, created_at, updated_at
			  FROM items WHERE 1=1`
	args := []interface{}{}
	argPos := 1

	// Apply filters safely
	if filters.Type != "" {
		if filters.Type == "income" || filters.Type == "expense" {
			query += fmt.Sprintf(" AND type = $%d", argPos)
			args = append(args, filters.Type)
			argPos++
		}
	}

	if filters.Category != "" {
		query += fmt.Sprintf(" AND category = $%d", argPos)
		args = append(args, filters.Category)
		argPos++
	}

	if filters.FromDate != "" {
		query += fmt.Sprintf(" AND date >= $%d", argPos)
		args = append(args, filters.FromDate)
		argPos++
	}

	if filters.ToDate != "" {
		query += fmt.Sprintf(" AND date <= $%d", argPos)
		args = append(args, filters.ToDate)
		argPos++
	}

	// Sorting
	sortBy := filters.SortBy
	if sortBy == "" {
		sortBy = "date"
	}
	allowedSortFields := map[string]bool{
		"date": true, "amount": true, "category": true, "created_at": true,
	}
	if !allowedSortFields[sortBy] {
		sortBy = "date"
	}

	sortOrder := filters.SortOrder
	if sortOrder != "ASC" && sortOrder != "DESC" {
		sortOrder = "DESC"
	}

	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var itemType string
		item := &entity.Item{}
		err := rows.Scan(
			&item.ID,
			&itemType,
			&item.Amount,
			&item.Date,
			&item.Category,
			&item.Notes,
			&item.CreatedAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan item: %w", err)
		}
		item.Type = entity.ItemType(itemType)
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return items, nil
}

// Update updates an existing item
func (r *itemRepository) Update(id int64, item *entity.Item) (*entity.Item, error) {
	var itemType string
	query := `
		UPDATE items
		SET type = $1, amount = $2, date = $3, category = $4, notes = $5
		WHERE id = $6
		RETURNING id, type, amount, date, category, notes, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		string(item.Type),
		item.Amount,
		item.Date,
		item.Category,
		item.Notes,
		id,
	).Scan(
		&item.ID,
		&itemType,
		&item.Amount,
		&item.Date,
		&item.Category,
		&item.Notes,
		&item.CreatedAt,
		&item.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w", domainerrors.ErrItemNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update item: %w", err)
	}

	item.Type = entity.ItemType(itemType)
	return item, nil
}

// Delete deletes an item by ID
func (r *itemRepository) Delete(id int64) error {
	query := `DELETE FROM items WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete item: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w", domainerrors.ErrItemNotFound)
	}

	return nil
}


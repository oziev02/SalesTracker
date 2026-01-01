package repository

import (
	"github.com/oziev02/SalesTracker/internal/domain/entity"
)

// ItemRepository defines the interface for item persistence (Repository Pattern)
type ItemRepository interface {
	Create(item *entity.Item) (*entity.Item, error)
	GetByID(id int64) (*entity.Item, error)
	GetAll(filters FilterParams) ([]*entity.Item, error)
	Update(id int64, item *entity.Item) (*entity.Item, error)
	Delete(id int64) error
}

// FilterParams represents filtering parameters
type FilterParams struct {
	Type     string
	Category string
	FromDate string
	ToDate   string
	SortBy   string
	SortOrder string
}


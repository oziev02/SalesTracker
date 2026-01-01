package entity

import "time"

// ItemType represents the type of transaction
type ItemType string

const (
	ItemTypeIncome  ItemType = "income"
	ItemTypeExpense ItemType = "expense"
)

// Item represents a sales transaction entity (Domain Entity)
type Item struct {
	ID        int64
	Type      ItemType
	Amount    float64
	Date      time.Time
	Category  string
	Notes     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// IsValidType checks if the item type is valid
func (t ItemType) IsValid() bool {
	return t == ItemTypeIncome || t == ItemTypeExpense
}

// Validate validates the item entity
func (i *Item) Validate() error {
	if !i.Type.IsValid() {
		return ErrInvalidItemType
	}
	if i.Amount < 0 {
		return ErrNegativeAmount
	}
	if i.Category == "" {
		return ErrEmptyCategory
	}
	if len(i.Category) > 100 {
		return ErrCategoryTooLong
	}
	return nil
}


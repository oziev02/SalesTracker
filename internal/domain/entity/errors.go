package entity

import "errors"

var (
	ErrInvalidItemType = errors.New("invalid item type, must be 'income' or 'expense'")
	ErrNegativeAmount  = errors.New("amount cannot be negative")
	ErrEmptyCategory   = errors.New("category cannot be empty")
	ErrCategoryTooLong = errors.New("category must be 100 characters or less")
)


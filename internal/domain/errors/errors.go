package errors

import "errors"

var (
	// ErrItemNotFound indicates that an item was not found
	ErrItemNotFound = errors.New("item not found")
)


package validator

import (
	"fmt"
	"regexp"
	"time"

	"github.com/oziev02/SalesTracker/internal/domain/entity"
)

// ValidateItemRequest validates item request data
func ValidateItemRequest(itemType, date, category string, amount float64) error {
	// Validate type
	if itemType != string(entity.ItemTypeIncome) && itemType != string(entity.ItemTypeExpense) {
		return fmt.Errorf("type must be 'income' or 'expense'")
	}

	// Validate amount
	if amount < 0 {
		return fmt.Errorf("amount cannot be negative")
	}

	// Validate date
	if date == "" {
		return fmt.Errorf("date is required")
	}
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return fmt.Errorf("invalid date format, expected YYYY-MM-DD: %w", err)
	}

	// Validate category
	if category == "" {
		return fmt.Errorf("category is required")
	}
	if len(category) > 100 {
		return fmt.Errorf("category must be 100 characters or less")
	}

	// Validate category contains only safe characters
	categoryRegex := regexp.MustCompile(`^[a-zA-Z0-9\s\-_]+$`)
	if !categoryRegex.MatchString(category) {
		return fmt.Errorf("category contains invalid characters")
	}

	return nil
}

// ValidateDateRange validates a date range
func ValidateDateRange(from, to string) error {
	if from == "" || to == "" {
		return fmt.Errorf("both 'from' and 'to' dates are required")
	}

	fromDate, err := time.Parse("2006-01-02", from)
	if err != nil {
		return fmt.Errorf("invalid 'from' date format: %w", err)
	}

	toDate, err := time.Parse("2006-01-02", to)
	if err != nil {
		return fmt.Errorf("invalid 'to' date format: %w", err)
	}

	if fromDate.After(toDate) {
		return fmt.Errorf("'from' date must be before or equal to 'to' date")
	}

	return nil
}


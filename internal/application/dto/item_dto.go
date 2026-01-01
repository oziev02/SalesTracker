package dto

import "time"

// CreateItemRequest represents the request for creating an item
type CreateItemRequest struct {
	Type     string
	Amount   float64
	Date     string
	Category string
	Notes    string
}

// UpdateItemRequest represents the request for updating an item
type UpdateItemRequest struct {
	Type     string
	Amount   float64
	Date     string
	Category string
	Notes    string
}

// ItemResponse represents the item response
type ItemResponse struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Amount    float64   `json:"amount"`
	Date      time.Time `json:"date"`
	Category  string    `json:"category"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AnalyticsResponse represents analytics response
type AnalyticsResponse struct {
	Sum         float64 `json:"sum"`
	Avg         float64 `json:"avg"`
	Count       int64   `json:"count"`
	Median      float64 `json:"median"`
	Percentile90 float64 `json:"percentile90"`
}


package repository

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/oziev02/SalesTracker/internal/domain/repository"
	"github.com/oziev02/SalesTracker/internal/domain/valueobject"
)

// analyticsRepository implements AnalyticsRepository interface
type analyticsRepository struct {
	db *sqlx.DB
}

// NewAnalyticsRepository creates a new analytics repository
func NewAnalyticsRepository(db *sqlx.DB) repository.AnalyticsRepository {
	return &analyticsRepository{db: db}
}

// GetAnalytics calculates aggregated analytics for a date range
func (r *analyticsRepository) GetAnalytics(filters repository.FilterParams) (*valueobject.Analytics, error) {
	// Build WHERE clause safely
	whereClause := "WHERE date >= $1 AND date <= $2"
	args := []interface{}{filters.FromDate, filters.ToDate}
	argPos := 3

	if filters.Type != "" {
		if filters.Type == "income" || filters.Type == "expense" {
			whereClause += fmt.Sprintf(" AND type = $%d", argPos)
			args = append(args, filters.Type)
			argPos++
		}
	}

	if filters.Category != "" {
		whereClause += fmt.Sprintf(" AND category = $%d", argPos)
		args = append(args, filters.Category)
		argPos++
	}

	// Calculate sum, avg, count
	var sum, avg float64
	var count int64

	query := fmt.Sprintf(`
		SELECT 
			COALESCE(SUM(amount), 0) as sum,
			COALESCE(AVG(amount), 0) as avg,
			COUNT(*) as count
		FROM items
		%s
	`, whereClause)

	err := r.db.QueryRow(query, args...).Scan(&sum, &avg, &count)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate basic analytics: %w", err)
	}

	// Calculate median using percentile_cont
	var median float64
	medianQuery := fmt.Sprintf(`
		SELECT COALESCE(
			(SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount)
			 FROM items
			 %s),
			0
		) as median
	`, whereClause)

	err = r.db.QueryRow(medianQuery, args...).Scan(&median)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate median: %w", err)
	}

	// Calculate 90th percentile
	var percentile90 float64
	percentileQuery := fmt.Sprintf(`
		SELECT COALESCE(
			(SELECT PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount)
			 FROM items
			 %s),
			0
		) as percentile90
	`, whereClause)

	err = r.db.QueryRow(percentileQuery, args...).Scan(&percentile90)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate 90th percentile: %w", err)
	}

	return &valueobject.Analytics{
		Sum:         sum,
		Avg:         avg,
		Count:       count,
		Median:      median,
		Percentile90: percentile90,
	}, nil
}


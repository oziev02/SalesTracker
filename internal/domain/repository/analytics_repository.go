package repository

import "github.com/oziev02/SalesTracker/internal/domain/valueobject"

// AnalyticsRepository defines the interface for analytics calculations
type AnalyticsRepository interface {
	GetAnalytics(filters FilterParams) (*valueobject.Analytics, error)
}


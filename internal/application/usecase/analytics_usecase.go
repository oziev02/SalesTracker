package usecase

import (
	"fmt"

	"github.com/oziev02/SalesTracker/internal/application/dto"
	"github.com/oziev02/SalesTracker/internal/domain/repository"
)

// AnalyticsUseCase handles analytics business logic
type AnalyticsUseCase struct {
	analyticsRepo repository.AnalyticsRepository
}

// NewAnalyticsUseCase creates a new analytics use case
func NewAnalyticsUseCase(analyticsRepo repository.AnalyticsRepository) *AnalyticsUseCase {
	return &AnalyticsUseCase{
		analyticsRepo: analyticsRepo,
	}
}

// GetAnalytics calculates analytics for a date range
func (uc *AnalyticsUseCase) GetAnalytics(filters repository.FilterParams) (*dto.AnalyticsResponse, error) {
	analytics, err := uc.analyticsRepo.GetAnalytics(filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get analytics: %w", err)
	}

	return &dto.AnalyticsResponse{
		Sum:         analytics.Sum,
		Avg:         analytics.Avg,
		Count:       analytics.Count,
		Median:      analytics.Median,
		Percentile90: analytics.Percentile90,
	}, nil
}


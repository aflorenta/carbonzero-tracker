package ports

import (
	"context"
	"carbonzero-tracker/backend/internal/core/domain"
)

// ActivityRepository defines storage operations for activities
type ActivityRepository interface {
	Save(ctx context.Context, activity *domain.CarbonActivity) error
	FindByID(ctx context.Context, id string) (*domain.CarbonActivity, error)
	FindAllByUser(ctx context.Context, userID string) ([]*domain.CarbonActivity, error)
}

// CarbonCalculator defines the logic for calculating CO2 emissions
type CarbonCalculator interface {
	Calculate(activityType domain.ActivityType, distance float64) (float64, error)
}

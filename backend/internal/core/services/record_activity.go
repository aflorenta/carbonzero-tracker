package services

import (
	"carbonzero-tracker/backend/internal/core/domain"
	"carbonzero-tracker/backend/internal/core/ports"
	"context"
	"fmt"
)

type RecordActivityUseCase struct {
	repo       ports.ActivityRepository
	calculator ports.CarbonCalculator
	eventBus   ports.EventBus
	cache      ports.CacheRepository
}

func NewRecordActivityUseCase(
	repo ports.ActivityRepository,
	calculator ports.CarbonCalculator,
	eventBus ports.EventBus,
	cache ports.CacheRepository,
) *RecordActivityUseCase {
	return &RecordActivityUseCase{
		repo:       repo,
		calculator: calculator,
		eventBus:   eventBus,
		cache:      cache,
	}
}

type RecordActivityCommand struct {
	UserID       string
	ActivityType domain.ActivityType
	Distance     float64
}

func (uc *RecordActivityUseCase) Execute(ctx context.Context, cmd RecordActivityCommand) error {
	// 1. Calculate CO2 emissions
	co2, err := uc.calculator.Calculate(cmd.ActivityType, cmd.Distance)
	if err != nil {
		return fmt.Errorf("failed to calculate emissions: %w", err)
	}

	// 2. Create Domain Entity
	activity, err := domain.NewCarbonActivity(cmd.UserID, cmd.ActivityType, cmd.Distance, co2)
	if err != nil {
		return fmt.Errorf("failed to create activity entity: %w", err)
	}

	// 3. Save to Repository
	if err := uc.repo.Save(ctx, activity); err != nil {
		return fmt.Errorf("failed to save activity: %w", err)
	}

	// 4. Publish Event (fire and forget or ensure delivery depending on requirements, here we just log error if fails)
	if err := uc.eventBus.Publish(ctx, "activity.recorded", activity); err != nil {
		// Log error but don't fail the transaction? Or return error?
		// For now, let's treat it as non-critical or return error as per generic clean arch strictness.
		// The canvas example ignores the return of Publish in the snippet but the interface returns error.
		// I will wrap it.
		return fmt.Errorf("failed to publish event: %w", err)
	}

	// 5. Invalidate Cache
	cacheKey := fmt.Sprintf("activities:%s", cmd.UserID)
	_ = uc.cache.Delete(ctx, cacheKey)

	return nil
}

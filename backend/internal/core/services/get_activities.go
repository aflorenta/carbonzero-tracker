package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"carbonzero-tracker/backend/internal/core/domain"
	"carbonzero-tracker/backend/internal/core/ports"
)

type GetActivitiesUseCase struct {
	repo     ports.ActivityRepository
	cache    ports.CacheRepository
	cacheTTL time.Duration
}

func NewGetActivitiesUseCase(
	repo ports.ActivityRepository,
	cache ports.CacheRepository,
) *GetActivitiesUseCase {
	return &GetActivitiesUseCase{
		repo:     repo,
		cache:    cache,
		cacheTTL: 10 * time.Minute, // Default TTL
	}
}

func (uc *GetActivitiesUseCase) Execute(ctx context.Context, userID string) ([]*domain.CarbonActivity, error) {
	cacheKey := fmt.Sprintf("activities:%s", userID)

	// 1. Check Cache
	cachedVal, err := uc.cache.Get(ctx, cacheKey)
	if err == nil && cachedVal != "" {
		var activities []*domain.CarbonActivity
		if err := json.Unmarshal([]byte(cachedVal), &activities); err == nil {
			return activities, nil
		}
		// If unmarshal fails, log and proceed to DB (or just ignore)
	}

	// 2. Fetch from DB
	activities, err := uc.repo.FindAllByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch activities: %w", err)
	}

	// 3. Set Cache
	data, err := json.Marshal(activities)
	if err == nil {
		_ = uc.cache.Set(ctx, cacheKey, string(data), uc.cacheTTL)
	}

	return activities, nil
}

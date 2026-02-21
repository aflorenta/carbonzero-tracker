package services_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"carbonzero-tracker/backend/internal/core/domain"
	"carbonzero-tracker/backend/internal/core/services"
)

// Mocks
type MockActivityRepo struct {
	mock.Mock
}

func (m *MockActivityRepo) Save(ctx context.Context, activity *domain.CarbonActivity) error {
	args := m.Called(ctx, activity)
	return args.Error(0)
}

func (m *MockActivityRepo) FindByID(ctx context.Context, id string) (*domain.CarbonActivity, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*domain.CarbonActivity), args.Error(1)
}

func (m *MockActivityRepo) FindAllByUser(ctx context.Context, userID string) ([]*domain.CarbonActivity, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]*domain.CarbonActivity), args.Error(1)
}

type MockCacheRepo struct {
	mock.Mock
}

func (m *MockCacheRepo) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	args := m.Called(ctx, key, value, expiration)
	return args.Error(0)
}

func (m *MockCacheRepo) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *MockCacheRepo) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func TestGetActivities_CacheMiss_ThenHit(t *testing.T) {
	repo := new(MockActivityRepo)
	cache := new(MockCacheRepo)
	uc := services.NewGetActivitiesUseCase(repo, cache)
	ctx := context.Background()
	userID := "user123"

	expectedActivities := []*domain.CarbonActivity{
		{ID: "1", UserID: userID, Distance: 100},
	}

	// 1. First Call: Cache Miss
	cache.On("Get", ctx, "activities:user123").Return("", assert.AnError).Once() // Simulate miss or error
	repo.On("FindAllByUser", ctx, userID).Return(expectedActivities, nil).Once()

	// Expect Set to be called
	jsonBytes, _ := json.Marshal(expectedActivities)
	cache.On("Set", ctx, "activities:user123", string(jsonBytes), mock.AnythingOfType("time.Duration")).Return(nil).Once()

	res, err := uc.Execute(ctx, userID)
	assert.NoError(t, err)
	assert.Equal(t, expectedActivities, res)

	// 2. Second Call: Cache Hit
	cache.On("Get", ctx, "activities:user123").Return(string(jsonBytes), nil).Once()
	// Repo should NOT be called

	res2, err := uc.Execute(ctx, userID)
	assert.NoError(t, err)
	assert.Equal(t, expectedActivities, res2)

	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestGetActivities_RepositoryError(t *testing.T) {
	repo := new(MockActivityRepo)
	cache := new(MockCacheRepo)
	uc := services.NewGetActivitiesUseCase(repo, cache)
	ctx := context.Background()
	userID := "user-err"

	cache.On("Get", ctx, "activities:user-err").Return("", assert.AnError).Once()
	repo.On("FindAllByUser", ctx, userID).Return(([]*domain.CarbonActivity)(nil), assert.AnError).Once()

	res, err := uc.Execute(ctx, userID)
	assert.Error(t, err)
	assert.Nil(t, res)
	assert.Contains(t, err.Error(), "failed to fetch activities")

	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestGetActivities_CacheSetError(t *testing.T) {
	repo := new(MockActivityRepo)
	cache := new(MockCacheRepo)
	uc := services.NewGetActivitiesUseCase(repo, cache)
	ctx := context.Background()
	userID := "user-cache-err"

	expectedActivities := []*domain.CarbonActivity{
		{ID: "2", UserID: userID, Distance: 50},
	}

	cache.On("Get", ctx, "activities:user-cache-err").Return("", assert.AnError).Once()
	repo.On("FindAllByUser", ctx, userID).Return(expectedActivities, nil).Once()

	// Simulate cache set error, execute should still succeed and return activities
	jsonBytes, _ := json.Marshal(expectedActivities)
	cache.On("Set", ctx, "activities:user-cache-err", string(jsonBytes), mock.AnythingOfType("time.Duration")).Return(assert.AnError).Once()

	res, err := uc.Execute(ctx, userID)
	assert.NoError(t, err)
	assert.Equal(t, expectedActivities, res)

	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}

package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"carbonzero-tracker/backend/internal/adapters/handler"
	"carbonzero-tracker/backend/internal/core/domain"
	"carbonzero-tracker/backend/internal/core/services"
)

// --- Mocks ---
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

type MockCarbonCalculator struct {
	mock.Mock
}

func (m *MockCarbonCalculator) Calculate(activityType domain.ActivityType, distance float64) (float64, error) {
	args := m.Called(activityType, distance)
	return args.Get(0).(float64), args.Error(1)
}

type MockEventBus struct {
	mock.Mock
}

func (m *MockEventBus) Publish(ctx context.Context, topic string, event interface{}) error {
	args := m.Called(ctx, topic, event)
	return args.Error(0)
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

// --- Setup ---
func setupRouter() (*gin.Engine, *MockActivityRepo, *MockCacheRepo) {
	gin.SetMode(gin.TestMode)

	repo := new(MockActivityRepo)
	calc := new(MockCarbonCalculator)
	bus := new(MockEventBus)
	cache := new(MockCacheRepo)

	// Mock default behaviors
	calc.On("Calculate", mock.Anything, mock.Anything).Return(10.0, nil)
	bus.On("Publish", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	recordUC := services.NewRecordActivityUseCase(repo, calc, bus)
	getUC := services.NewGetActivitiesUseCase(repo, cache)
	activityHandler := handler.NewActivityHandler(recordUC, getUC)

	r := gin.Default()
	activityHandler.RegisterRoutes(r)

	return r, repo, cache
}

func TestCreateActivity_Success(t *testing.T) {
	r, repo, _ := setupRouter()

	repo.On("Save", mock.Anything, mock.Anything).Return(nil)

	reqBody := []byte(`{
		"user_id": "user1",
		"type": "car_travel",
		"distance": 100
	}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/activities", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestGetActivities_Success(t *testing.T) {
	r, repo, cache := setupRouter()

	// Simulate cache miss
	cache.On("Get", mock.Anything, "activities:user1").Return("", assert.AnError)

	repo.On("FindAllByUser", mock.Anything, "user1").Return([]*domain.CarbonActivity{
		{ID: "act1", UserID: "user1", ActivityType: "car_travel", Distance: 100},
	}, nil)

	cache.On("Set", mock.Anything, "activities:user1", mock.Anything, mock.Anything).Return(nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/activities?user_id=user1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var activities []domain.CarbonActivity
	err := json.Unmarshal(w.Body.Bytes(), &activities)
	assert.NoError(t, err)
	assert.Len(t, activities, 1)
	assert.Equal(t, "user1", activities[0].UserID)
}

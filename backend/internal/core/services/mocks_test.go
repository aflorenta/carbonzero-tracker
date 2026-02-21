package services_test

import (
	"context"
	"carbonzero-tracker/backend/internal/core/domain"
	"github.com/stretchr/testify/mock"
)

type MockActivityRepository struct {
	mock.Mock
}

func (m *MockActivityRepository) Save(ctx context.Context, activity *domain.CarbonActivity) error {
	args := m.Called(ctx, activity)
	return args.Error(0)
}

func (m *MockActivityRepository) FindByID(ctx context.Context, id string) (*domain.CarbonActivity, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*domain.CarbonActivity), args.Error(1)
}

func (m *MockActivityRepository) FindAllByUser(ctx context.Context, userID string) ([]*domain.CarbonActivity, error) {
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

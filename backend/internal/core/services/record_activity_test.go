package services_test

import (
	"carbonzero-tracker/backend/internal/core/domain"
	"carbonzero-tracker/backend/internal/core/services"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRecordActivityUseCase_Execute(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockActivityRepository)
		mockCalculator := new(MockCarbonCalculator)
		mockEventBus := new(MockEventBus)
		mockCache := new(MockCacheRepo)

		useCase := services.NewRecordActivityUseCase(mockRepo, mockCalculator, mockEventBus, mockCache)

		cmd := services.RecordActivityCommand{
			UserID:       "user-1",
			ActivityType: domain.ActivityTypeCarTransport,
			Distance:     100.0,
		}

		mockCalculator.On("Calculate", cmd.ActivityType, cmd.Distance).Return(15.5, nil)
		mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.CarbonActivity")).Return(nil)
		mockEventBus.On("Publish", mock.Anything, "activity.recorded", mock.AnythingOfType("*domain.CarbonActivity")).Return(nil)
		mockCache.On("Delete", mock.Anything, "activities:user-1").Return(nil)

		err := useCase.Execute(context.Background(), cmd)

		assert.NoError(t, err)
		mockCalculator.AssertExpectations(t)
		mockRepo.AssertExpectations(t)
		mockEventBus.AssertExpectations(t)
		mockCache.AssertExpectations(t)
	})

	t.Run("calculation error", func(t *testing.T) {
		mockRepo := new(MockActivityRepository)
		mockCalculator := new(MockCarbonCalculator)
		mockEventBus := new(MockEventBus)
		mockCache := new(MockCacheRepo)

		useCase := services.NewRecordActivityUseCase(mockRepo, mockCalculator, mockEventBus, mockCache)

		cmd := services.RecordActivityCommand{
			UserID:       "user-1",
			ActivityType: domain.ActivityTypeFlight,
			Distance:     5000.0,
		}

		mockCalculator.On("Calculate", cmd.ActivityType, cmd.Distance).Return(0.0, errors.New("calc error"))

		err := useCase.Execute(context.Background(), cmd)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to calculate emissions")
		mockRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
		mockCache.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	})

	t.Run("repository save error", func(t *testing.T) {
		mockRepo := new(MockActivityRepository)
		mockCalculator := new(MockCarbonCalculator)
		mockEventBus := new(MockEventBus)
		mockCache := new(MockCacheRepo)

		useCase := services.NewRecordActivityUseCase(mockRepo, mockCalculator, mockEventBus, mockCache)

		cmd := services.RecordActivityCommand{
			UserID:       "user-1",
			ActivityType: domain.ActivityTypeCarTransport,
			Distance:     100.0,
		}

		mockCalculator.On("Calculate", cmd.ActivityType, cmd.Distance).Return(15.5, nil)
		mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.CarbonActivity")).Return(errors.New("db error"))

		err := useCase.Execute(context.Background(), cmd)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to save activity")
		mockEventBus.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything, mock.Anything)
		mockCache.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	})

	t.Run("event bus publish error", func(t *testing.T) {
		mockRepo := new(MockActivityRepository)
		mockCalculator := new(MockCarbonCalculator)
		mockEventBus := new(MockEventBus)
		mockCache := new(MockCacheRepo)

		useCase := services.NewRecordActivityUseCase(mockRepo, mockCalculator, mockEventBus, mockCache)

		cmd := services.RecordActivityCommand{
			UserID:       "user-1",
			ActivityType: domain.ActivityTypePublicTransport,
			Distance:     50.0,
		}

		mockCalculator.On("Calculate", cmd.ActivityType, cmd.Distance).Return(5.5, nil)
		mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.CarbonActivity")).Return(nil)
		mockEventBus.On("Publish", mock.Anything, "activity.recorded", mock.AnythingOfType("*domain.CarbonActivity")).Return(errors.New("event bus error"))

		err := useCase.Execute(context.Background(), cmd)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to publish event")
		mockCache.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	})
}

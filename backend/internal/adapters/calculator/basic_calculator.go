package adapters

import (
	"carbonzero-tracker/backend/internal/core/domain"
	"errors"
)

type BasicCarbonCalculator struct{}

func NewBasicCarbonCalculator() *BasicCarbonCalculator {
	return &BasicCarbonCalculator{}
}

func (c *BasicCarbonCalculator) Calculate(activityType domain.ActivityType, distance float64) (float64, error) {
	var factor float64
	switch activityType {
	case domain.ActivityTypeCarTransport:
		factor = 0.12 // kg CO2 per km (approx)
	case domain.ActivityTypeFlight:
		factor = 0.25 // kg CO2 per km (approx)
	case domain.ActivityTypePublicTransport:
		factor = 0.04 // kg CO2 per km (approx)
	case domain.ActivityTypeBoat:
		factor = 0.25 // kg CO2 per km for a cruise ship (approx)
	case domain.ActivityTypeBike:
		factor = 0.00 // kg CO2 per km for a bicycle
	default:
		return 0, errors.New("unknown activity type")
	}
	return distance * factor, nil
}

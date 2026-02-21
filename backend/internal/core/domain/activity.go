package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidActivityType = errors.New("invalid activity type")
	ErrInvalidDistance     = errors.New("distance must be positive")
	ErrInvalidCO2          = errors.New("co2 emissions must be positive")
)

type ActivityType string

const (
	ActivityTypeCarTransport    ActivityType = "car_travel"
	ActivityTypeFlight          ActivityType = "flight"
	ActivityTypePublicTransport ActivityType = "public_transport"
	ActivityTypeBoat            ActivityType = "boat"
	ActivityTypeBike            ActivityType = "bike"
)

// CarbonActivity represents a recorded carbon footprint activity
type CarbonActivity struct {
	ID           string       `json:"id"`
	UserID       string       `json:"user_id"`
	ActivityType ActivityType `json:"type"`
	Distance     float64      `json:"distance"`
	CO2Emissions float64      `json:"co2_emissions"`
	Timestamp    time.Time    `json:"timestamp"`
}

// NewCarbonActivity creates a new CarbonActivity with validation
func NewCarbonActivity(userID string, activityType ActivityType, distance float64, co2 float64) (*CarbonActivity, error) {
	if activityType == "" {
		return nil, ErrInvalidActivityType
	}
	if distance < 0 {
		return nil, ErrInvalidDistance
	}
	if co2 < 0 {
		return nil, ErrInvalidCO2
	}

	return &CarbonActivity{
		ID:           uuid.New().String(),
		UserID:       userID,
		ActivityType: activityType,
		Distance:     distance,
		CO2Emissions: co2,
		Timestamp:    time.Now(),
	}, nil
}

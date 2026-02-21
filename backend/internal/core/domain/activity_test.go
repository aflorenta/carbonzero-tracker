package domain_test

import (
	"testing"
	"carbonzero-tracker/backend/internal/core/domain"
)

func TestNewCarbonActivity(t *testing.T) {
	type args struct {
		userID       string
		activityType domain.ActivityType
		distance     float64
		co2          float64
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "valid activity",
			args: args{
				userID:       "user-1",
				activityType: domain.ActivityTypeCarTransport,
				distance:     10.5,
				co2:          2.3,
			},
			wantErr: false,
		},
		{
			name: "invalid negative distance",
			args: args{
				userID:       "user-1",
				activityType: domain.ActivityTypeCarTransport,
				distance:     -5.0,
				co2:          2.3,
			},
			wantErr: true,
		},
		{
			name: "invalid negative co2",
			args: args{
				userID:       "user-1",
				activityType: domain.ActivityTypeCarTransport,
				distance:     10.0,
				co2:          -1.0,
			},
			wantErr: true,
		},
		{
			name: "empty activity type",
			args: args{
				userID:       "user-1",
				activityType: "",
				distance:     10.0,
				co2:          5.0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.NewCarbonActivity(tt.args.userID, tt.args.activityType, tt.args.distance, tt.args.co2)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewCarbonActivity() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got == nil {
				t.Error("NewCarbonActivity() returned nil but expected success")
			}
			if !tt.wantErr && got.ID == "" {
				t.Error("NewCarbonActivity() did not generate an ID")
			}
		})
	}
}

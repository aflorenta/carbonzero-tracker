package repository

import (
	"context"
	"database/sql"
	"fmt"
	"carbonzero-tracker/backend/internal/core/domain"
)

type PostgresActivityRepository struct {
	db *sql.DB
}

func NewPostgresActivityRepository(db *sql.DB) *PostgresActivityRepository {
	return &PostgresActivityRepository{db: db}
}

func (r *PostgresActivityRepository) Save(ctx context.Context, activity *domain.CarbonActivity) error {
	query := `
		INSERT INTO activities (id, user_id, activity_type, distance, co2_emissions, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, query,
		activity.ID,
		activity.UserID,
		activity.ActivityType,
		activity.Distance,
		activity.CO2Emissions,
		activity.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("failed to insert activity: %w", err)
	}
	return nil
}

func (r *PostgresActivityRepository) FindByID(ctx context.Context, id string) (*domain.CarbonActivity, error) {
	query := `
		SELECT id, user_id, activity_type, distance, co2_emissions, timestamp
		FROM activities
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)

	var activity domain.CarbonActivity
	var typeStr string
	err := row.Scan(
		&activity.ID,
		&activity.UserID,
		&typeStr,
		&activity.Distance,
		&activity.CO2Emissions,
		&activity.Timestamp,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("activity not found")
		}
		return nil, fmt.Errorf("failed to query activity: %w", err)
	}
	activity.ActivityType = domain.ActivityType(typeStr)
	return &activity, nil
}

func (r *PostgresActivityRepository) FindAllByUser(ctx context.Context, userID string) ([]*domain.CarbonActivity, error) {
	query := `
		SELECT id, user_id, activity_type, distance, co2_emissions, timestamp
		FROM activities
		WHERE user_id = $1
		ORDER BY timestamp DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query activities: %w", err)
	}
	defer rows.Close()

	var activities []*domain.CarbonActivity
	for rows.Next() {
		var activity domain.CarbonActivity
		var typeStr string
		err := rows.Scan(
			&activity.ID,
			&activity.UserID,
			&typeStr,
			&activity.Distance,
			&activity.CO2Emissions,
			&activity.Timestamp,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan activity row: %w", err)
		}
		activity.ActivityType = domain.ActivityType(typeStr)
		activities = append(activities, &activity)
	}
	return activities, nil
}

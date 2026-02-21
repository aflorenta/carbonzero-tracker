package integration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"carbonzero-tracker/backend/internal/adapters/repository"
	"carbonzero-tracker/backend/internal/core/domain"
)

func openDB(t *testing.T) *sql.DB {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "postgres"
	}
	pass := os.Getenv("DB_PASSWORD")
	if pass == "" {
		pass = "postgres"
	}
	name := os.Getenv("DB_NAME")
	if name == "" {
		name = "carbonzero"
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pass, name)

	db, err := sql.Open("postgres", connStr)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		t.Skipf("Skipping postgres integration test: %v", err)
	}

	return db
}

func TestPostgresActivityRepository(t *testing.T) {
	db := openDB(t)
	defer db.Close()

	repo := repository.NewPostgresActivityRepository(db)
	ctx := context.Background()

	// Cleanup
	_, err := db.Exec("DELETE FROM activities WHERE user_id = 'test_integration_user'")
	require.NoError(t, err)

	activity, err := domain.NewCarbonActivity(
		"test_integration_user",
		domain.ActivityTypeCarTransport,
		100.0,
		12.0,
	)
	require.NoError(t, err)

	// Test Save
	err = repo.Save(ctx, activity)
	assert.NoError(t, err)

	// Test FindByID
	found, err := repo.FindByID(ctx, activity.ID)
	assert.NoError(t, err)
	assert.Equal(t, activity.ID, found.ID)
	assert.Equal(t, activity.CO2Emissions, found.CO2Emissions)

	// Test FindAllByUser
	list, err := repo.FindAllByUser(ctx, "test_integration_user")
	assert.NoError(t, err)
	assert.NotEmpty(t, list)
	assert.Equal(t, activity.ID, list[0].ID)
}

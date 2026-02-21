package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"carbonzero-tracker/backend/internal/adapters/cache"
)

func TestRedisCacheAdapter(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	pass := os.Getenv("REDIS_PASSWORD")

	adapter, err := cache.NewRedisCacheAdapter(addr, pass)
	if err != nil {
		t.Skipf("Skipping redis integration test: %v", err)
	}

	ctx := context.Background()
	key := "test_key"
	value := "test_value"

	// Test Set
	err = adapter.Set(ctx, key, value, 1*time.Minute)
	assert.NoError(t, err)

	// Test Get
	got, err := adapter.Get(ctx, key)
	assert.NoError(t, err)
	assert.Equal(t, value, got)

	// Test Delete
	err = adapter.Delete(ctx, key)
	assert.NoError(t, err)

	// Test Get after Delete (should fail or return empty depending on impl, go-redis returns error on miss)
	_, err = adapter.Get(ctx, key)
	assert.Error(t, err)
}

package ports

import (
	"context"
	"time"
)

// CacheRepository defines operations for a caching mechanism
type CacheRepository interface {
	// Set stores a value in the cache with an expiration time
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error

	// Get retrieves a value from the cache.
	// specific implementation should handle unmarshalling into the dest object if needed,
	// but standard redis clients often return string or bytes.
	// For simplicity with go-redis, we might return string or error.
	Get(ctx context.Context, key string) (string, error)

	// Delete removes a value from the cache
	Delete(ctx context.Context, key string) error
}

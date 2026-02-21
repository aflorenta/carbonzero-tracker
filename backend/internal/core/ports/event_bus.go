package ports

import "context"

// EventBus defines the interface for publishing domain events
type EventBus interface {
	Publish(ctx context.Context, topic string, event interface{}) error
}

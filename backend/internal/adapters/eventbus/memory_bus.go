package adapters

import (
	"context"
	"log"
)

type InMemoryEventBus struct{}

func NewInMemoryEventBus() *InMemoryEventBus {
	return &InMemoryEventBus{}
}

func (b *InMemoryEventBus) Publish(ctx context.Context, topic string, event interface{}) error {
	log.Printf("[EventBus] Topic: %s, Event: %+v", topic, event)
	return nil
}

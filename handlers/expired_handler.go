package handlers

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type ExpiredEventHandler struct {
	client *redis.Client
	ctx    context.Context
}

type ExpiredEvent struct {
	Key       string
	Timestamp time.Time
	Database  int
}

type EventCallback func(event ExpiredEvent)

func NewExpiredEventHandler(client *redis.Client, ctx context.Context) *ExpiredEventHandler {
	return &ExpiredEventHandler{
		client: client,
		ctx:    ctx,
	}
}

func (h *ExpiredEventHandler) StartListening(callback EventCallback) error {
	// Subscribe to keyspace notifications for expired events
	// Pattern: __keyevent@<db>__:expired
	pattern := "__keyevent@*__:expired"
	
	pubsub := h.client.PSubscribe(h.ctx, pattern)
	defer pubsub.Close()

	log.Printf("Started listening for expired events with pattern: %s", pattern)

	// Listen for messages
	ch := pubsub.Channel()
	for msg := range ch {
		event := h.parseExpiredEvent(msg)
		if event != nil {
			log.Printf("Received expired event: Key=%s, DB=%d, Time=%s", 
				event.Key, event.Database, event.Timestamp.Format(time.RFC3339))
			
			// Call the user-defined callback
			if callback != nil {
				callback(*event)
			}
		}
	}

	return nil
}

func (h *ExpiredEventHandler) parseExpiredEvent(msg *redis.Message) *ExpiredEvent {
	// Channel format: __keyevent@<db>__:expired
	// Payload: the expired key name
	
	if !strings.Contains(msg.Channel, ":expired") {
		return nil
	}

	// Extract database number from channel name
	db := 0
	if strings.Contains(msg.Channel, "@") && strings.Contains(msg.Channel, "__") {
		parts := strings.Split(msg.Channel, "@")
		if len(parts) > 1 {
			dbPart := strings.Split(parts[1], "__")[0]
			fmt.Sscanf(dbPart, "%d", &db)
		}
	}

	return &ExpiredEvent{
		Key:       msg.Payload,
		Timestamp: time.Now(),
		Database:  db,
	}
}

// Helper method to set a key with expiration for testing
func (h *ExpiredEventHandler) SetKeyWithExpiration(key string, value interface{}, expiration time.Duration) error {
	return h.client.Set(h.ctx, key, value, expiration).Err()
}

// Helper method to get key value
func (h *ExpiredEventHandler) GetKey(key string) (string, error) {
	return h.client.Get(h.ctx, key).Result()
}

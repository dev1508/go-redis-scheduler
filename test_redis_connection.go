//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"log"
	"testing"
	"time"

	"redis-keyspace-notifications/config"
)

// Simple test to check Redis connectivity
// Run with: go run test_redis_connection.go
func TestRedisConnection(t *testing.T) {
	fmt.Println("Testing Redis connection...")

	redisConfig := config.NewRedisConfig()
	defer redisConfig.Close()

	// Test basic operations
	key := "test:connection"
	value := "Hello Redis!"

	// Set a key
	err := redisConfig.Client.Set(redisConfig.Ctx, key, value, 5*time.Second).Err()
	if err != nil {
		log.Fatalf("Failed to set key: %v", err)
	}
	fmt.Printf("✅ Set key '%s' with value '%s'\n", key, value)

	// Get the key
	result, err := redisConfig.Client.Get(redisConfig.Ctx, key).Result()
	if err != nil {
		log.Fatalf("Failed to get key: %v", err)
	}
	fmt.Printf("✅ Retrieved key '%s' with value '%s'\n", key, result)

	// Test keyspace notifications
	err = redisConfig.EnableKeyspaceNotifications()
	if err != nil {
		log.Fatalf("Failed to enable keyspace notifications: %v", err)
	}
	fmt.Println("✅ Keyspace notifications enabled successfully")

	fmt.Println("🎉 Redis connection test passed!")
	fmt.Println("You can now run the main application with: go run main.go")
}

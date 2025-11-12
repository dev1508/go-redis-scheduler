package config

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Client *redis.Client
	Ctx    context.Context
}

func NewRedisConfig() *RedisConfig {
	ctx := context.Background()
	
	// Get Redis connection details from environment variables or use defaults
	addr := getEnv("REDIS_ADDR", "localhost:6379")
	password := getEnv("REDIS_PASSWORD", "")
	db := 0

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	// Test the connection
	_, err := client.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Println("Successfully connected to Redis")

	return &RedisConfig{
		Client: client,
		Ctx:    ctx,
	}
}

func (r *RedisConfig) EnableKeyspaceNotifications() error {
	// Enable keyspace notifications for expired events
	// Ex = expired events, K = keyspace events
	_, err := r.Client.ConfigSet(r.Ctx, "notify-keyspace-events", "Ex").Result()
	if err != nil {
		return fmt.Errorf("failed to enable keyspace notifications: %v", err)
	}
	
	log.Println("Keyspace notifications enabled for expired events")
	return nil
}

func (r *RedisConfig) Close() error {
	return r.Client.Close()
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

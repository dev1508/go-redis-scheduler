package main

import (
	"fmt"
	"log"
	"time"

	"redis-keyspace-notifications/config"
	"redis-keyspace-notifications/handlers"
)

// Example showing how to use the Redis keyspace notifications
func runExample() {
	fmt.Println("=== Redis Keyspace Notifications Example ===")

	// Initialize Redis configuration
	redisConfig := config.NewRedisConfig()
	defer redisConfig.Close()

	// Enable keyspace notifications
	if err := redisConfig.EnableKeyspaceNotifications(); err != nil {
		log.Fatalf("Failed to enable keyspace notifications: %v", err)
	}

	// Create expired event handler
	expiredHandler := handlers.NewExpiredEventHandler(redisConfig.Client, redisConfig.Ctx)

	// Define callback function for expired events
	expiredCallback := func(event handlers.ExpiredEvent) {
		fmt.Printf("🔔 EXPIRED: Key '%s' expired at %s (Database: %d)\n",
			event.Key, event.Timestamp.Format("15:04:05"), event.Database)

		// Handle different types of keys
		handleExpiredKey(event.Key)
	}

	// Start listening for expired events in a goroutine
	go func() {
		fmt.Println("👂 Started listening for expired events...")
		if err := expiredHandler.StartListening(expiredCallback); err != nil {
			log.Fatalf("Failed to start listening: %v", err)
		}
	}()

	// Wait a moment for the listener to start
	time.Sleep(1 * time.Second)

	// Set some example keys with different expiration times
	fmt.Println("📝 Setting keys with expiration...")

	examples := []struct {
		key        string
		value      string
		expiration time.Duration
		desc       string
	}{
		{"user:session:alice", "alice_session_data", 3 * time.Second, "User session (3s)"},
		{"cache:product:123", "product_data", 5 * time.Second, "Product cache (5s)"},
		{"temp:upload:456", "file_data", 7 * time.Second, "Temporary upload (7s)"},
		{"rate_limit:user:bob", "5", 10 * time.Second, "Rate limit counter (10s)"},
	}

	for _, example := range examples {
		err := expiredHandler.SetKeyWithExpiration(example.key, example.value, example.expiration)
		if err != nil {
			fmt.Printf("❌ Failed to set key %s: %v\n", example.key, err)
		} else {
			fmt.Printf("✅ Set %s -> expires in %v\n", example.desc, example.expiration)
		}
	}

	fmt.Println("\n⏰ Waiting for keys to expire...")
	fmt.Println("   (Press Ctrl+C to exit)")

	// Keep the example running
	time.Sleep(15 * time.Second)
	fmt.Println("\n🏁 Example completed!")
}

func handleExpiredKey(key string) {
	switch {
	case contains(key, "user:session:"):
		fmt.Printf("   → Cleaning up user session: %s\n", extractUserFromKey(key))

	case contains(key, "cache:"):
		fmt.Printf("   → Invalidating cache entry: %s\n", key)

	case contains(key, "temp:"):
		fmt.Printf("   → Removing temporary data: %s\n", key)

	case contains(key, "rate_limit:"):
		fmt.Printf("   → Resetting rate limit for: %s\n", extractUserFromKey(key))

	default:
		fmt.Printf("   → Unknown key type: %s\n", key)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr
}

func extractUserFromKey(key string) string {
	parts := splitString(key, ":")
	if len(parts) >= 3 {
		return parts[2]
	}
	return "unknown"
}

func splitString(s, sep string) []string {
	var result []string
	start := 0
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	result = append(result, s[start:])
	return result
}

// Uncomment the following to run this example instead of main.go
// func main() {
//     runExample()
// }

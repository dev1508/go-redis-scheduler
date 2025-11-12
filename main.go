package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"redis-keyspace-notifications/config"
	"redis-keyspace-notifications/handlers"
	"redis-keyspace-notifications/utils"
)

func main() {
	// Setup logger
	utils.SetupLogger()
	
	log.Println("Starting Redis Keyspace Notifications Demo...")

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
		utils.LogInfo("Key expired: %s (DB: %d) at %s", 
			event.Key, event.Database, event.Timestamp.Format(time.RFC3339))
		
		// Add your custom logic here
		handleExpiredKeyMain(event)
	}

	// Start listening for expired events in a goroutine
	go func() {
		if err := expiredHandler.StartListening(expiredCallback); err != nil {
			log.Fatalf("Failed to start listening for expired events: %v", err)
		}
	}()

	// Demo: Set some keys with expiration
	go func() {
		time.Sleep(2 * time.Second) // Wait for listener to start
		
		log.Println("Setting demo keys with expiration...")
		
		// Set keys that will expire
		expiredHandler.SetKeyWithExpiration("demo:key1", "value1", 5*time.Second)
		expiredHandler.SetKeyWithExpiration("demo:key2", "value2", 10*time.Second)
		expiredHandler.SetKeyWithExpiration("user:session:123", "session_data", 15*time.Second)
		expiredHandler.SetKeyWithExpiration("cache:data:456", "cached_value", 20*time.Second)
		
		log.Println("Demo keys set. They will expire in 5, 10, 15, and 20 seconds respectively.")
	}()

	// Wait for interrupt signal to gracefully shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	log.Println("Application is running. Press Ctrl+C to exit.")
	<-c

	log.Println("Shutting down gracefully...")
}

func handleExpiredKeyMain(event handlers.ExpiredEvent) {
	// Custom logic for handling expired keys
	switch {
	case containsMain(event.Key, "user:session:"):
		utils.LogInfo("User session expired: %s", event.Key)
		// Handle session cleanup
		
	case containsMain(event.Key, "cache:"):
		utils.LogInfo("Cache entry expired: %s", event.Key)
		// Handle cache invalidation
		
	case containsMain(event.Key, "demo:"):
		utils.LogInfo("Demo key expired: %s", event.Key)
		// Handle demo cleanup
		
	default:
		utils.LogInfo("Unknown key type expired: %s", event.Key)
	}
}

func containsMain(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr
}

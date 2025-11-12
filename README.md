# Redis Keyspace Notifications - Expired Events

A Go application that demonstrates how to use Redis Keyspace Notifications to listen for expired key events in real-time.

## Features

- **Real-time Expired Event Monitoring**: Listen for Redis key expiration events as they happen
- **Configurable Redis Connection**: Support for custom Redis configurations via environment variables
- **Event Handling**: Custom callback functions to handle different types of expired keys
- **Structured Logging**: Clean logging with timestamps and severity levels
- **Graceful Shutdown**: Proper cleanup on application termination

## Project Structure

```
redis-keyspace-notifications/
├── config/
│   └── redis.go          # Redis client configuration and keyspace notifications setup
├── handlers/
│   └── expired_handler.go # Expired event handler and callback management
├── utils/
│   └── logger.go         # Logging utilities
├── main.go               # Main application entry point
├── go.mod                # Go module dependencies
└── README.md             # This file
```

## Prerequisites

- Go 1.19 or later
- Redis server (local or remote)
- Redis server must have keyspace notifications enabled

## Installation

1. Clone or download this project
2. Navigate to the project directory:
   ```bash
   cd redis-keyspace-notifications
   ```
3. Install dependencies:
   ```bash
   go mod tidy
   ```

## Configuration

### Environment Variables

- `REDIS_ADDR`: Redis server address (default: `localhost:6379`)
- `REDIS_PASSWORD`: Redis password (default: empty)

### Redis Configuration

The application automatically enables keyspace notifications for expired events by setting:
```
notify-keyspace-events Ex
```

If you're running Redis manually, you can also enable this by:
```bash
redis-cli CONFIG SET notify-keyspace-events Ex
```

## Usage

### Running the Application

```bash
go run main.go
```

### Example Output

```
2024/11/06 13:39:00 Starting Redis Keyspace Notifications Demo...
2024/11/06 13:39:00 Successfully connected to Redis
2024/11/06 13:39:00 Keyspace notifications enabled for expired events
2024/11/06 13:39:00 Started listening for expired events with pattern: __keyevent@*__:expired
2024/11/06 13:39:00 Application is running. Press Ctrl+C to exit.
2024/11/06 13:39:02 Setting demo keys with expiration...
2024/11/06 13:39:02 Demo keys set. They will expire in 5, 10, 15, and 20 seconds respectively.
2024/11/06 13:39:07 Received expired event: Key=demo:key1, DB=0, Time=2024-11-06T13:39:07+05:30
2024/11/06 13:39:07 [INFO] Key expired: demo:key1 (DB: 0) at 2024-11-06T13:39:07+05:30
2024/11/06 13:39:07 [INFO] Demo key expired: demo:key1
```

## Code Examples

### Basic Usage

```go
package main

import (
    "redis-keyspace-notifications/config"
    "redis-keyspace-notifications/handlers"
)

func main() {
    // Initialize Redis
    redisConfig := config.NewRedisConfig()
    defer redisConfig.Close()
    
    // Enable keyspace notifications
    redisConfig.EnableKeyspaceNotifications()
    
    // Create handler
    handler := handlers.NewExpiredEventHandler(redisConfig.Client, redisConfig.Ctx)
    
    // Define callback
    callback := func(event handlers.ExpiredEvent) {
        fmt.Printf("Key %s expired!\n", event.Key)
    }
    
    // Start listening
    handler.StartListening(callback)
}
```

### Custom Event Handling

```go
func handleExpiredKey(event handlers.ExpiredEvent) {
    switch {
    case strings.HasPrefix(event.Key, "user:session:"):
        // Handle session expiration
        cleanupUserSession(event.Key)
        
    case strings.HasPrefix(event.Key, "cache:"):
        // Handle cache expiration
        invalidateCache(event.Key)
        
    case strings.HasPrefix(event.Key, "temp:"):
        // Handle temporary data expiration
        cleanupTempData(event.Key)
    }
}
```

### Setting Keys with Expiration

```go
handler := handlers.NewExpiredEventHandler(client, ctx)

// Set a key that expires in 30 seconds
handler.SetKeyWithExpiration("user:session:123", "session_data", 30*time.Second)

// Set a cache entry that expires in 5 minutes
handler.SetKeyWithExpiration("cache:user:456", userData, 5*time.Minute)
```

## Use Cases

- **Session Management**: Automatically clean up expired user sessions
- **Cache Invalidation**: Handle cache entry expiration
- **Temporary Data Cleanup**: Remove temporary files or data when keys expire
- **Rate Limiting**: Reset rate limit counters when time windows expire
- **Job Scheduling**: Trigger actions when scheduled tasks expire
- **Monitoring**: Track and log key expiration patterns

## Performance Considerations

- Keyspace notifications are fire-and-forget; Redis doesn't guarantee delivery
- High-frequency expirations may impact Redis performance
- Consider using Redis Streams for guaranteed message delivery if needed
- The application uses pattern subscription which may receive many events

## Troubleshooting

### Common Issues

1. **No events received**: Ensure keyspace notifications are enabled in Redis
2. **Connection errors**: Check Redis server address and credentials
3. **Permission errors**: Ensure Redis user has CONFIG permissions

### Debugging

Enable verbose logging by modifying the logger configuration in `utils/logger.go`.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is open source and available under the MIT License.

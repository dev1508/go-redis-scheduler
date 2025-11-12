# Makefile for Redis Keyspace Notifications project

.PHONY: build run clean test deps help

# Default target
help:
	@echo "Available targets:"
	@echo "  build    - Build the application"
	@echo "  run      - Run the application"
	@echo "  clean    - Clean build artifacts"
	@echo "  test     - Run tests"
	@echo "  deps     - Download dependencies"
	@echo "  help     - Show this help message"

# Build the application
build:
	@echo "Building redis-keyspace-notifications..."
	go build -o redis-keyspace-notifications .

# Run the application
run:
	@echo "Running redis-keyspace-notifications..."
	go run .

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f redis-keyspace-notifications

# Run tests
test:
	@echo "Running tests..."
	go test ./...

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Install development dependencies
dev-deps: deps
	@echo "Installing development dependencies..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Lint the code
lint:
	@echo "Running linter..."
	golangci-lint run

# Format the code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Check for security issues
sec:
	@echo "Running security check..."
	go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	gosec ./...

# Run the example
example:
	@echo "Note: Uncomment the main function in example.go to run the example"
	@echo "Then run: go run example.go"

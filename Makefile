# Makefile for Recipes API

.PHONY: build run dev docs clean help

# Build the application
build:
	@echo "Building the application..."
	@go build -o bin/server cmd/server/main.go

# Run the application
run: build
	@echo "Starting the server..."
	@./bin/server

# Run in development mode with live reload (requires air)
dev:
	@echo "Starting development server..."
	@air

# Generate Swagger documentation
docs:
	@echo "Generating Swagger documentation..."
	@~/go/bin/swag init -g cmd/server/main.go -o docs

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -rf docs/

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Install development tools
tools:
	@echo "Installing development tools..."
	@go install github.com/swaggo/swag/cmd/swag@latest
	@go install github.com/air-verse/air@latest

# Run tests
test:
	@echo "Running tests..."
	@go test ./...

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Check for security issues
security:
	@echo "Checking for security issues..."
	@gosec ./...

# Display help
help:
	@echo "Available commands:"
	@echo "  build     - Build the application"
	@echo "  run       - Build and run the application"
	@echo "  dev       - Run in development mode with live reload"
	@echo "  docs      - Generate Swagger documentation"
	@echo "  clean     - Clean build artifacts"
	@echo "  deps      - Install dependencies"
	@echo "  tools     - Install development tools"
	@echo "  test      - Run tests"
	@echo "  fmt       - Format code"
	@echo "  security  - Check for security issues"
	@echo "  help      - Display this help message"

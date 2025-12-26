# Makefile for LinkedIn Automation Tool

.PHONY: build run test clean install help

APP_NAME := linkedin-automation
BUILD_DIR := bin
CMD_DIR := cmd/linkedin-automation

# Default target
all: build

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) ./$(CMD_DIR)
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)"

# Build for multiple platforms
build-all:
	@echo "Building for all platforms..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 ./$(CMD_DIR)
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-darwin-amd64 ./$(CMD_DIR)
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe ./$(CMD_DIR)
	@echo "Multi-platform build complete"

# Run the application
run:
	@go run ./$(CMD_DIR) $(ARGS)

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Install dependencies
install:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@rm -rf data/*.db logs/*.log
	@echo "Clean complete"

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run || echo "Note: golangci-lint not installed"

# Create required directories
setup:
	@echo "Setting up project directories..."
	@mkdir -p data logs bin
	@cp .env.example .env || true
	@echo "Setup complete. Edit .env with your credentials."

# Display help
help:
	@echo "LinkedIn Automation Tool - Makefile Commands"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  build         Build the application"
	@echo "  build-all     Build for multiple platforms"
	@echo "  run           Run the application (use ARGS='...' for arguments)"
	@echo "  test          Run tests"
	@echo "  test-coverage Run tests with coverage report"
	@echo "  install       Install dependencies"
	@echo "  clean         Remove build artifacts and data"
	@echo "  fmt           Format code"
	@echo "  lint          Run linter"
	@echo "  setup         Create required directories and files"
	@echo "  help          Display this help message"
	@echo ""
	@echo "Examples:"
	@echo "  make build"
	@echo "  make run ARGS='-action search -keyword \"Engineer\"'"
	@echo "  make test-coverage"

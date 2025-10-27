.PHONY: help build test clean run migrate-up migrate-down lint fmt docker-build docker-run docker-stop

# Variables
APP_NAME = projectguide-go
BUILD_DIR = bin
MAIN_FILE = cmd/server/main.go

# Default target
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Build targets
build: ## Build the application
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_FILE)
	@echo "Build completed: $(BUILD_DIR)/$(APP_NAME)"

build-linux: ## Build for Linux
	@echo "Building $(APP_NAME) for Linux..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-linux $(MAIN_FILE)
	@echo "Build completed: $(BUILD_DIR)/$(APP_NAME)-linux"

# Development targets
run: ## Run the application in development mode
	@echo "Running $(APP_NAME)..."
	@go run $(MAIN_FILE)

run-dev: ## Run with debug logging
	@LOG_LEVEL=debug go run $(MAIN_FILE)

# Test targets
test: ## Run all tests
	@echo "Running tests..."
	@go test ./...

test-verbose: ## Run tests with verbose output
	@echo "Running tests (verbose)..."
	@go test -v ./...

test-race: ## Run tests with race detection
	@echo "Running tests with race detection..."
	@go test -race ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Code quality targets
lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@goimports -w .

fmt-check: ## Check if code is formatted
	@echo "Checking code formatting..."
	@test -z $$(gofmt -l .) || (echo "Code is not formatted. Run 'make fmt'" && exit 1)

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...

# Database targets
migrate-up: ## Run database migrations
	@echo "Running database migrations..."
	@go run cmd/migrate/main.go up

migrate-down: ## Rollback database migrations
	@echo "Rolling back database migrations..."
	@go run cmd/migrate/main.go down

migrate-create: ## Create new migration (usage: make migrate-create name=create_users_table)
	@if [ -z "$(name)" ]; then \
		echo "Error: name parameter is required. Usage: make migrate-create name=migration_name"; \
		exit 1; \
	fi
	@echo "Creating migration: $(name)"
	@migrate create -ext sql -dir migrations -seq $(name)

# Database management
db-reset: ## Reset database (drop and recreate)
	@echo "Resetting database..."
	@dropdb --if-exists projectguide_go
	@createdb projectguide_go
	@make migrate-up

db-seed: ## Seed database with test data
	@echo "Seeding database..."
	@go run cmd/seed/main.go

# Docker targets
docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME) .

docker-run: ## Run application with Docker Compose
	@echo "Starting application with Docker Compose..."
	@docker-compose up -d

docker-stop: ## Stop Docker Compose
	@echo "Stopping Docker Compose..."
	@docker-compose down

docker-logs: ## Show Docker logs
	@docker-compose logs -f

docker-clean: ## Clean Docker containers and images
	@echo "Cleaning Docker resources..."
	@docker-compose down -v --rmi all

# Dependencies
deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download

deps-update: ## Update dependencies
	@echo "Updating dependencies..."
	@go get -u ./...
	@go mod tidy

deps-verify: ## Verify dependencies
	@echo "Verifying dependencies..."
	@go mod verify

# Development tools
dev-setup: ## Set up development environment
	@echo "Setting up development environment..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@go install github.com/swaggo/swag/cmd/swag@latest
	@echo "Development tools installed successfully"

# Cleanup targets
clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@go clean -cache

clean-deps: ## Clean dependency cache
	@echo "Cleaning dependency cache..."
	@go clean -modcache

# Production targets
prod-build: ## Build for production
	@echo "Building for production..."
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=0 go build -ldflags="-w -s" -o $(BUILD_DIR)/$(APP_NAME)-prod $(MAIN_FILE)
	@echo "Production build completed: $(BUILD_DIR)/$(APP_NAME)-prod"

# Utilities
install: ## Install the application locally
	@echo "Installing $(APP_NAME)..."
	@go install $(MAIN_FILE)

uninstall: ## Uninstall the application
	@echo "Uninstalling $(APP_NAME)..."
	@go clean -i

# Security
security-scan: ## Run security scan
	@echo "Running security scan..."
	@gosec ./...

# Performance
benchmark: ## Run benchmarks
	@echo "Running benchmarks..."
	@go test -bench=. ./...

profile-cpu: ## Generate CPU profile
	@echo "Generating CPU profile..."
	@go run $(MAIN_FILE) -cpuprofile=cpu.prof

profile-mem: ## Generate memory profile
	@echo "Generating memory profile..."
	@go run $(MAIN_FILE) -memprofile=mem.prof
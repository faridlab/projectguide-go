# Development Environment Setup

This guide helps you set up your development environment for working on this Go project.

## 📋 Prerequisites

### Required Software

1. **Go** (version 1.21 or later)
   ```bash
   # macOS
   brew install go

   # Ubuntu/Debian
   sudo apt-get install golang-go

   # Download from official site for other platforms
   # https://golang.org/dl/
   ```

2. **PostgreSQL** (version 14+)
   - **macOS**: `brew install postgresql@14`
   - **Ubuntu**: `sudo apt-get install postgresql-14`
   - **Windows**: Download from [postgresql.org](https://www.postgresql.org/download/)

3. **Redis** (for caching)
   - **macOS**: `brew install redis`
   - **Ubuntu**: `sudo apt-get install redis-server`
   - **Windows**: Download from [redis.io](https://redis.io/download)

4. **Git**
   ```bash
   # macOS
   brew install git

   # Ubuntu
   sudo apt-get install git

   # Windows: Download from git-scm.com
   ```

### Recommended Tools

1. **Visual Studio Code** with extensions:
   - Go
   - GoLand (JetBrains IDE alternative)
   - Database Client (PostgreSQL, Redis)
   - REST Client (Thunder Client, Postman)
   - Docker

2. **Database Client**:
   - DBeaver (cross-platform)
   - pgAdmin (web-based)
   - TablePlus (macOS)
   - Redis Desktop Manager

3. **API Testing**:
   - Postman
   - Insomnia
   - `curl` (command line)

4. **Development Tools**:
   - Docker & Docker Compose
   - Make

## 🚀 Quick Setup

### 1. Clone the Repository

```bash
git clone <repository-url>
cd projectguide-go
```

### 2. Install Go Dependencies

```bash
# Download and install dependencies
go mod download

# Verify dependencies
go mod verify

# Tidy dependencies (remove unused ones)
go mod tidy
```

### 3. Set Up Database

```bash
# Start PostgreSQL service
brew services start postgresql@14  # macOS
sudo systemctl start postgresql    # Linux

# Start Redis service
brew services start redis          # macOS
sudo systemctl start redis-server  # Linux

# Create database
createdb projectguide_go

# Set up environment variables
cp .env.example .env
# Edit .env with your database credentials
```

### 4. Run Database Migrations

```bash
# Install golang-migrate if not already installed
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
migrate -path migrations -database "postgresql://username:password@localhost/projectguide_go?sslmode=disable" up

# Or using the application binary
go run cmd/migrate/main.go up
```

### 5. Run the Application

```bash
# Development mode
go run cmd/server/main.go

# Or build and run
go build -o bin/server cmd/server/main.go
./bin/server
```

## 🔧 Detailed Configuration

### Environment Variables

Create a `.env` file in the project root:

```env
# Database Configuration
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=your_password
DATABASE_NAME=projectguide_go
DATABASE_SSL_MODE=disable
DATABASE_MAX_CONNECTIONS=25
DATABASE_MAX_IDLE_CONNECTIONS=5
DATABASE_MAX_CONNECTION_LIFETIME=5m

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# Server Configuration
SERVER_HOST=localhost
SERVER_PORT=8080
SERVER_READ_TIMEOUT=15s
SERVER_WRITE_TIMEOUT=15s
SERVER_IDLE_TIMEOUT=60s

# Authentication
JWT_SECRET=your-super-secret-jwt-key-here
JWT_EXPIRATION=24h
PASSWORD_MIN_LENGTH=8

# Logging
LOG_LEVEL=info
LOG_FORMAT=json

# CORS (if needed)
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8080
CORS_ALLOWED_METHODS=GET,POST,PUT,DELETE,OPTIONS
CORS_ALLOWED_HEADERS=Content-Type,Authorization

# Application
APP_ENV=development
APP_DEBUG=true
```

### Database Setup

#### PostgreSQL Configuration

1. **Create Database User** (optional, dedicated user):
   ```sql
   CREATE USER projectguide_user WITH PASSWORD 'your_password';
   GRANT ALL PRIVILEGES ON DATABASE projectguide_go TO projectguide_user;
   ```

2. **Enable Required Extensions**:
   ```sql
   \c projectguide_go
   CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
   CREATE EXTENSION IF NOT EXISTS "pgcrypto";
   ```

3. **Verify Connection**:
   ```bash
   psql -U username -h localhost -d projectguide_go
   ```

#### Redis Configuration

1. **Test Redis Connection**:
   ```bash
   redis-cli ping
   ```

2. **Configure Redis** (optional):
   Edit `/usr/local/etc/redis.conf` (macOS) or `/etc/redis/redis.conf` (Linux):
   ```
   maxmemory 256mb
   maxmemory-policy allkeys-lru
   ```

### Development Tools Setup

#### VS Code Configuration

Create `.vscode/settings.json`:

```json
{
  "go.useLanguageServer": true,
  "go.toolsManagement.autoUpdate": true,
  "go.lintTool": "golangci-lint",
  "go.lintFlags": ["--fast"],
  "go.buildTags": "",
  "go.testFlags": ["-v", "-race"],
  "go.coverOnSave": true,
  "go.coverageDecorator": {
    "type": "gutter",
    "coveredHighlightColor": "rgba(64,128,64,0.5)",
    "uncoveredHighlightColor": "rgba(128,64,64,0.25)"
  },
  "files.watcherExclude": {
    "**/vendor/**": true,
    "**/node_modules/**": true
  },
  "editor.formatOnSave": true,
  "editor.codeActionsOnSave": {
    "source.organizeImports": true
  }
}
```

Create `.vscode/launch.json`:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Launch Package",
      "type": "go",
      "request": "launch",
      "mode": "auto",
      "program": "${workspaceFolder}/cmd/server/main.go",
      "env": {
        "APP_ENV": "development",
        "LOG_LEVEL": "debug"
      },
      "args": [],
      "console": "integratedTerminal"
    },
    {
      "name": "Launch Tests",
      "type": "go",
      "request": "launch",
      "mode": "test",
      "program": "${workspaceFolder}",
      "env": {
        "APP_ENV": "test"
      },
      "args": ["-test.v", "-test.race"]
    }
  ]
}
```

Create `.vscode/tasks.json`:

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "go: build",
      "type": "shell",
      "command": "go",
      "args": ["build", "./..."],
      "group": {
        "kind": "build",
        "isDefault": true
      }
    },
    {
      "label": "go: test",
      "type": "shell",
      "command": "go",
      "args": ["test", "./...", "-v"],
      "group": "test"
    },
    {
      "label": "go: tidy",
      "type": "shell",
      "command": "go",
      "args": ["mod", "tidy"],
      "group": "build"
    }
  ]
}
```

### Makefile (Optional)

Create a `Makefile` for common commands:

```makefile
.PHONY: help build test clean run migrate lint fmt docker-build

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	go build -o bin/server cmd/server/main.go

test: ## Run tests
	go test ./... -v -race

test-coverage: ## Run tests with coverage
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

run: ## Run the application in development mode
	go run cmd/server/main.go

migrate-up: ## Run database migrations
	go run cmd/migrate/main.go up

migrate-down: ## Rollback database migrations
	go run cmd/migrate/main.go down

migrate-create: ## Create new migration (usage: make migrate-create name=migration_name)
	go run cmd/migrate/main.go create $(name)

lint: ## Run linter
	golangci-lint run

fmt: ## Format code
	go fmt ./...
	goimports -w .

clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out coverage.html

docker-build: ## Build Docker image
	docker build -t projectguide-go .

docker-run: ## Run Docker container
	docker-compose up -d

docker-stop: ## Stop Docker container
	docker-compose down

deps: ## Download dependencies
	go mod download
	go mod tidy

dev-setup: ## Set up development environment
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

## 🧪 Running Tests

### Unit Tests

```bash
# Run all unit tests
go test ./...

# Run tests with output
go test -v ./...

# Run tests with race detection
go test -race ./...

# Run specific test
go test -run TestCreateUser ./internal/application/usecase

# Run tests in specific package
go test ./internal/domain/entity
```

### Integration Tests

```bash
# Run integration tests
go test ./test/integration/...

# Run specific integration test
go test -run TestUserAPI ./test/integration
```

### Test with Database

```bash
# Setup test database
createdb projectguide_go_test

# Run tests with test database
export DATABASE_URL=postgresql://username:password@localhost/projectguide_go_test
export REDIS_URL=redis://localhost:6379/1
go test ./...
```

### Benchmark Tests

```bash
# Run benchmarks
go test -bench=. ./...

# Run benchmarks with memory allocation
go test -bench=. -benchmem ./...
```

## 📝 Development Workflow

### 1. Feature Development

```bash
# Create feature branch
git checkout -b feature/your-feature-name

# Make changes...

# Run tests
go test ./...
go run cmd/server/main.go

# Run linting
golangci-lint run

# Format code
go fmt ./...
goimports -w .

# Commit changes
git add .
git commit -m "feat: implement your feature"
```

### 2. Code Quality Checks

```bash
# Format code
go fmt ./...
goimports -w .

# Lint code
golangci-lint run

# Run security audit
go list -json -m all | nancy sleuth

# Check for outdated dependencies
go list -u -m -json all | jq -r 'select(.Indirect != true) | "\(.Path)@\(.Version) -> \(.Time)"'

# Update dependencies
go get -u ./...
go mod tidy
```

### 3. Database Operations

```bash
# Create new migration
migrate create -ext sql -dir migrations -seq create_users_table

# Run migrations
migrate -path migrations -database "$DATABASE_URL" up

# Revert migration
migrate -path migrations -database "$DATABASE_URL" down 1

# Check migration status
migrate -path migrations -database "$DATABASE_URL" version
```

## 🐛 Common Issues & Solutions

### Database Connection Issues

**Problem**: `Connection refused` error
```bash
# Solution: Check PostgreSQL is running
brew services list | grep postgresql
brew services start postgresql@14
```

**Problem**: Permission denied
```bash
# Solution: Check database permissions
psql -U postgres
\l  # List databases
\du  # List users
```

### Go Module Issues

**Problem**: Module checksum mismatch
```bash
# Solution: Verify and update modules
go mod verify
go mod download
go mod tidy
```

**Problem**: Proxy issues
```bash
# Solution: Set proxy or use direct download
export GOPROXY=direct
export GOSUMDB=off
go mod download
```

### Redis Connection Issues

**Problem**: Redis connection refused
```bash
# Solution: Check Redis is running
brew services list | grep redis
brew services start redis

# Test connection
redis-cli ping
```

### Performance Issues

**Problem**: Slow compilation
```bash
# Solution: Use build cache
go build -a ./...

# Or use parallel build
go build -p 4 ./...
```

**Problem**: Slow tests
```bash
# Solution: Run tests in parallel
go test -parallel 4 ./...

# Use test cache
go test -count=1 ./...
```

## 📚 Useful Commands

### Development Commands

```bash
# Watch for changes and auto-restart
go install github.com/cosmtrek/air@latest
air

# Run with debug logs
LOG_LEVEL=debug go run cmd/server/main.go

# Run on different port
SERVER_PORT=3000 go run cmd/server/main.go

# Generate mocks
go install github.com/golang/mock/mockgen@latest
mockgen -source=internal/domain/repository/user_repository.go -destination=internal/infrastructure/persistence/mock_user_repository.go

# Generate protocol buffer files
protoc --go_out=. --go-grpc_out=. api/proto/*.proto
```

### Database Commands

```bash
# Connect to database
psql -U username -h localhost -d projectguide_go

# Show tables
\dt

# Show table structure
\d users

# Run SQL file
psql -U username -h localhost -d projectguide_go -f schema.sql

# Connect to Redis
redis-cli -h localhost -p 6379
```

### Testing Commands

```bash
# Run tests with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run specific test file
go test -v ./internal/domain/entity/user_test.go

# Run tests with timeout
go test -timeout 30s ./...
```

## 🔍 Debugging

### Using Delve Debugger

```bash
# Install delve
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug application
dlv debug cmd/server/main.go

# Debug tests
dlv test ./internal/domain/entity

# Debug running process
dlv attach <pid>
```

### Profiling

```bash
# Enable profiling
go run cmd/server/main.go -cpuprofile=cpu.prof -memprofile=mem.prof

# Analyze CPU profile
go tool pprof cpu.prof

# Analyze memory profile
go tool pprof mem.prof

# Generate flame graph
go install github.com/uber/go-torch@latest
go-torch -b cpu.prof
```

### Logging

```bash
# Enable debug logging
LOG_LEVEL=debug go run cmd/server/main.go

# Enable structured JSON logging
LOG_FORMAT=json go run cmd/server/main.go

# Enable database query logging
DATABASE_DEBUG=true go run cmd/server/main.go
```

---

*For more detailed information, refer to [Architecture Documentation](../architecture/README.md) and [Testing Guide](testing.md).*
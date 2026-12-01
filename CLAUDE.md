# Project Guidelines for AI Agents (Cursor, Claude, etc.) for Go Project

This document contains specific instructions for Claude Code on how to develop this Go project following established architectural patterns and best practices.

## Core Architectural Principles

### 1. Clean Architecture Implementation
- **Always maintain clear layer separation**:
  - Domain Layer: Core business logic, entities, value objects, domain services
  - Application Layer: Use cases, application services, DTOs, interfaces
  - Infrastructure Layer: External concerns, databases, APIs, frameworks
  - Presentation Layer: Controllers, UI components, API endpoints
- **Follow the dependency rule**: Dependencies must point inward toward the domain
- **Ensure layer independence**: Layers should be independent of frameworks, databases, and external agencies

### 2. Domain-Driven Design (DDD) Patterns
- **Define bounded contexts** clearly for each domain
- **Implement entities** as structs with identity that change over time
- **Create value objects** as immutable structs defined by their attributes
- **Build aggregates** as consistency boundaries that encapsulate entities and value objects
- **Use domain services** for business logic that doesn't belong to entities or value objects
- **Define repositories** as abstract data access patterns using interfaces
- **Implement domain events** to capture important business occurrences
- **Use ubiquitous language** consistently throughout code

### 3. SOLID Principles Compliance
- **S - Single Responsibility**: Each struct/function should have one reason to change
- **O - Open/Closed**: Open for extension, closed for modification
- **L - Liskov Substitution**: Derived types must be substitutable for base types
- **I - Interface Segregation**: Clients shouldn't depend on interfaces they don't use
- **D - Dependency Inversion**: Depend on abstractions (interfaces), not concretions

### 4. Hexagonal Architecture (Ports & Adapters)
- **Define ports** as interfaces for external interactions
- **Implement adapters** for specific technologies that implement ports
- **Create primary adapters** for incoming requests (controllers, CLI)
- **Build secondary adapters** for outgoing requests (databases, external APIs)
- **Maintain application core** with business logic and port definitions

### 5. CQRS (Command Query Responsibility Segregation)
- **Commands**: Modify state, return error or minimal response
- **Queries**: Read data, return DTOs, no side effects
- **Command Handlers**: Process commands and update aggregates
- **Query Handlers**: Retrieve and project data for read operations
- **Consider event sourcing**: Store events instead of current state when applicable

## Technology Stack & Implementation Guidelines

### 6. Core Technology Stack
This project uses the following technology stack:

#### 6.1 Web Framework & Server
- **Gin 1.9+** - Primary web framework for HTTP REST APIs (high performance)
- **Gorilla Mux** - Alternative router for complex routing needs
- **Use middleware** for cross-cutting concerns (logging, CORS, authentication)
- **Implement proper error handling** with custom error types
- **Use struct binding** for request validation and data binding

#### 6.2 gRPC Support
- **gRPC v1.58+** - Google's high-performance RPC framework
- **Protocol Buffers v3.21+** - Protocol buffer implementation
- **gRPC Gateway** - Generate HTTP+JSON endpoints from gRPC services
- **Connect** - Modern gRPC replacement with better Go integration
- **Generate protobuf code** using protoc-gen-go and protoc-gen-go-grpc

#### 6.3 Database & Persistence
- **GORM 1.25+** - ORM with comprehensive features and good community support
- **SQLx 1.6+** - Type-safe SQL builder with compile-time validation (alternative to GORM)
- **pgx 5.4+** - PostgreSQL driver with full feature support
- **Redis 9.3+** - For caching and session management
- **Connection pooling** - Use database/sql's built-in connection pooling
- **Migrations** - Use GORM AutoMigrate or golang-migrate for version control
- **Transactions** - Proper transaction management for data consistency

#### 6.4 Concurrent Programming
- **Goroutines** - Lightweight threads for concurrent operations
- **Channels** - For communication between goroutines
- **sync package** - Mutexes, WaitGroups, and other synchronization primitives
- **context package** - For cancellation and timeouts
- **Implement proper graceful shutdown** for service termination

#### 6.5 Serialization & Data Transfer
- **encoding/json** - Standard JSON package with custom Marshal/Unmarshal
- **go-vader** - Alternative JSON library with better performance
- **mapstructure** - For decoding map values to structs
- **validation tags** - Use struct tags for input validation

#### 6.6 Error Handling Strategy
- **Custom error types** implementing error interface
- **pkg/errors** - For error wrapping and stack traces (legacy)
- **fmt.Errorf with %w** - For error wrapping (Go 1.13+)
- **Create domain-specific error types** with custom error types
- **Use error packages** like zerolog for structured error logging

#### 6.7 Logging & Observability
- **Zap 1.26+** - High-performance structured logging
- **Logrus** - Alternative structured logging library
- **OpenTelemetry** - For distributed tracing and metrics
- **Prometheus** - For metrics collection and monitoring
- **Jaeger** - For distributed tracing
- **JSON logging** - For production environments
- **Include correlation IDs** for request tracing

#### 6.8 Data Types & Utilities
- **Google UUID** - Universally unique identifiers
- **Time package** - Date/time handling with proper formatting
- **go-playground/validator** - Input validation with struct tags
- **Regexp package** - Regular expression support
- **crypto/rand** - Cryptographically secure random number generation
- **decimal** - Precise decimal arithmetic for financial calculations

#### 6.9 Authentication & Security
- **golang-jwt/jwt** - JWT implementation for authentication
- **golang.org/x/crypto/bcrypt** - Password hashing with bcrypt
- **Use secure defaults** for password hashing
- **Implement JWT middleware** for route protection
- **Store passwords securely** - never store plain text passwords
- **Use TLS** for all network communications

### 7. Project Structure & Architecture

#### 7.1 Directory Structure
```
project-name/
├── cmd/                   # Application entry points
│   ├── server/           # HTTP server application
│   │   └── main.go
│   ├── cli/              # CLI application
│   │   └── main.go
│   └── worker/           # Background worker
│       └── main.go
├── internal/             # Private application code
│   ├── domain/           # Domain layer - core business logic
│   │   ├── entity/       # Domain entities
│   │   │   ├── user.go
│   │   │   └── ...
│   │   ├── valueobject/  # Value objects
│   │   │   ├── email.go
│   │   │   └── ...
│   │   ├── aggregate/    # Aggregate roots
│   │   │   └── ...
│   │   ├── service/      # Domain services
│   │   │   └── ...
│   │   ├── event/        # Domain events
│   │   │   └── ...
│   │   └── repository/   # Repository interfaces
│   │       ├── user_repository.go
│   │       └── ...
│   ├── application/      # Application layer
│   │   ├── usecase/      # Use case implementations
│   │   │   ├── create_user.go
│   │   │   └── ...
│   │   ├── service/      # Application services
│   │   │   └── ...
│   │   ├── dto/          # Data transfer objects
│   │   │   ├── user_dto.go
│   │   │   └── ...
│   │   ├── command/      # Command objects
│   │   │   └── ...
│   │   ├── query/        # Query objects
│   │   │   └── ...
│   │   └── handler/      # Command/Query handlers
│   │       └── ...
│   ├── infrastructure/   # Infrastructure layer
│   │   ├── persistence/  # Database implementations
│   │   │   ├── postgres/
│   │   │   │   ├── user_repository.go
│   │   │   │   └── connection.go
│   │   │   └── migrations/
│   │   ├── external/     # External API clients
│   │   │   └── ...
│   │   ├── messaging/    # Message queues, events
│   │   │   └── ...
│   │   └── config/       # Configuration
│   │       ├── app_config.go
│   │       └── config.go
│   └── presentation/     # Presentation layer
│       ├── http/         # HTTP controllers
│       │   ├── handler/
│       │   │   ├── user_handler.go
│       │   │   └── ...
│       │   ├── middleware/
│       │   │   ├── auth.go
│       │   │   ├── logging.go
│       │   │   └── ...
│       │   └── router.go
│       ├── grpc/         # gRPC services
│       │   ├── user_service.go
│       │   └── ...
│       └── model/        # Request/response models
│           ├── user_request.go
│           ├── user_response.go
│           └── ...
├── pkg/                  # Public library code
│   ├── errors/           # Shared error types
│   ├── validation/       # Validation utilities
│   └── utils/            # General utilities
├── api/                  # API definitions
│   ├── proto/            # Protocol buffer definitions
│   │   └── user.proto
│   └── openapi/          # OpenAPI specifications
│       └── user.yaml
├── configs/              # Configuration files
│   ├── config.yaml
│   ├── config-local.yaml
│   └── config-prod.yaml
├── migrations/           # Database migration files
│   ├── 001_create_users_table.up.sql
│   └── 001_create_users_table.down.sql
├── scripts/              # Build and deployment scripts
│   ├── build.sh
│   └── deploy.sh
├── test/                 # Additional test files
│   ├── integration/
│   │   ├── user_test.go
│   │   └── ...
│   └── testdata/
├── go.mod                # Go module definition
├── go.sum                # Go module checksums
├── Makefile              # Build commands
├── Dockerfile            # Docker configuration
├── docker-compose.yml    # Local development environment
├── README.md             # Project documentation
└── .env.example          # Environment variables template
```

#### 7.2 Module Organization Rules
- **Use lowercase package names** following Go conventions
- **Keep packages focused** - single responsibility per package
- **Internal packages** (internal/) are not importable by other modules
- **Public packages** (pkg/) can be imported by external projects
- **Use clear package names** that describe their purpose

### 8. Coding Patterns & Best Practices

#### 8.1 Error Handling Patterns
```go
// Domain-specific errors
package domain

import "errors"

var (
    ErrUserNotFound    = errors.New("user not found")
    ErrInvalidEmail    = errors.New("invalid email format")
    ErrPermissionDenied = errors.New("permission denied")
    ErrUserAlreadyExists = errors.New("user already exists")
)

// Custom error type with more context
type DomainError struct {
    Code    string
    Message string
    Cause   error
}

func (e *DomainError) Error() string {
    if e.Cause != nil {
        return fmt.Sprintf("%s: %s (caused by: %v)", e.Code, e.Message, e.Cause)
    }
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *DomainError) Unwrap() error {
    return e.Cause
}

// Application-level error handling
type AppError struct {
    Type    string
    Message string
    Code    int
    Cause   error
}

func (e *AppError) Error() string {
    return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

func (e *AppError) Unwrap() error {
    return e.Cause
}
```

#### 8.2 Repository Pattern Implementation
```go
// Domain layer - interface definition
package repository

import (
    "context"
    "github.com/google/uuid"
)

type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id uuid.UUID) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id uuid.UUID) error
}

// Infrastructure layer - PostgreSQL implementation
package postgres

import (
    "context"
    "database/sql"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type UserRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
    return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *User) error {
    if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
        return fmt.Errorf("failed to create user: %w", err)
    }
    return nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
    var user User
    if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, domain.ErrUserNotFound
        }
        return nil, fmt.Errorf("failed to find user by ID: %w", err)
    }
    return &user, nil
}

// ... other implementations
```

#### 8.3 Use Case Pattern
```go
// Application layer - use case
package usecase

import (
    "context"
    "github.com/google/uuid"
    "golang.org/x/crypto/bcrypt"
)

type CreateUserUseCase struct {
    userRepo   repository.UserRepository
    hasher    PasswordHasher
}

type CreateUserCommand struct {
    Email    string `json:"email" validate:"required,email"`
    Name     string `json:"name" validate:"required,min=2,max=100"`
    Password string `json:"password" validate:"required,min=8"`
}

type CreateUserResponse struct {
    ID    uuid.UUID `json:"id"`
    Email string    `json:"email"`
    Name  string    `json:"name"`
}

func NewCreateUserUseCase(userRepo repository.UserRepository, hasher PasswordHasher) *CreateUserUseCase {
    return &CreateUserUseCase{
        userRepo: userRepo,
        hasher:   hasher,
    }
}

func (uc *CreateUserUseCase) Execute(ctx context.Context, cmd CreateUserCommand) (*CreateUserResponse, error) {
    // Validate input
    if err := validator.New().Struct(cmd); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }

    // Check if user already exists
    existingUser, err := uc.userRepo.FindByEmail(ctx, cmd.Email)
    if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
        return nil, fmt.Errorf("failed to check existing user: %w", err)
    }
    if existingUser != nil {
        return nil, domain.ErrUserAlreadyExists
    }

    // Create domain entity
    hashedPassword, err := uc.hasher.Hash(cmd.Password)
    if err != nil {
        return nil, fmt.Errorf("failed to hash password: %w", err)
    }

    user := &User{
        ID:        uuid.New(),
        Email:     cmd.Email,
        Name:      cmd.Name,
        Password:  hashedPassword,
        CreatedAt: time.Now(),
    }

    // Save to repository
    if err := uc.userRepo.Create(ctx, user); err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }

    // Return response
    return &CreateUserResponse{
        ID:    user.ID,
        Email: user.Email,
        Name:  user.Name,
    }, nil
}
```

#### 8.4 HTTP Handler Pattern
```go
// Presentation layer - HTTP handler
package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

type UserHandler struct {
    createUserUseCase *usecase.CreateUserUseCase
}

func NewUserHandler(createUserUseCase *usecase.CreateUserUseCase) *UserHandler {
    return &UserHandler{
        createUserUseCase: createUserUseCase,
    }
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user with the provided information
// @Tags users
// @Accept json
// @Produce json
// @Param request body usecase.CreateUserCommand true "User creation request"
// @Success 201 {object} usecase.CreateUserResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /api/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
    var cmd usecase.CreateUserCommand
    if err := c.ShouldBindJSON(&cmd); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    response, err := h.createUserUseCase.Execute(c.Request.Context(), cmd)
    if err != nil {
        switch {
        case errors.Is(err, domain.ErrUserAlreadyExists):
            c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
        case errors.Is(err, domain.ErrInvalidEmail):
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email format"})
        default:
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
        }
        return
    }

    c.JSON(http.StatusCreated, response)
}
```

#### 8.5 Configuration Management
```go
// Infrastructure layer - configuration
package config

import (
    "fmt"
    "os"
    "time"

    "github.com/spf13/viper"
)

type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Auth     AuthConfig     `mapstructure:"auth"`
    Logging  LoggingConfig  `mapstructure:"logging"`
}

type ServerConfig struct {
    Host         string        `mapstructure:"host"`
    Port         int           `mapstructure:"port"`
    ReadTimeout  time.Duration `mapstructure:"read_timeout"`
    WriteTimeout time.Duration `mapstructure:"write_timeout"`
    IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

type DatabaseConfig struct {
    Host            string `mapstructure:"host"`
    Port            int    `mapstructure:"port"`
    User            string `mapstructure:"user"`
    Password        string `mapstructure:"password"`
    DBName          string `mapstructure:"dbname"`
    SSLMode         string `mapstructure:"sslmode"`
    MaxOpenConns    int    `mapstructure:"max_open_conns"`
    MaxIdleConns    int    `mapstructure:"max_idle_conns"`
    ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

type AuthConfig struct {
    JWTSecret        string        `mapstructure:"jwt_secret"`
    JWTExpiration    time.Duration `mapstructure:"jwt_expiration"`
    PasswordMinLength int          `mapstructure:"password_min_length"`
}

func LoadConfig(configPath string) (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath(configPath)
    viper.AddConfigPath("./configs")
    viper.AddConfigPath(".")

    // Environment variables override
    viper.AutomaticEnv()
    viper.SetEnvPrefix("APP")

    // Set defaults
    viper.SetDefault("server.host", "localhost")
    viper.SetDefault("server.port", 8080)
    viper.SetDefault("server.read_timeout", "15s")
    viper.SetDefault("server.write_timeout", "15s")
    viper.SetDefault("server.idle_timeout", "60s")

    viper.SetDefault("database.host", "localhost")
    viper.SetDefault("database.port", 5432)
    viper.SetDefault("database.sslmode", "disable")
    viper.SetDefault("database.max_open_conns", 25)
    viper.SetDefault("database.max_idle_conns", 5)
    viper.SetDefault("database.conn_max_lifetime", "5m")

    viper.SetDefault("auth.jwt_expiration", "24h")
    viper.SetDefault("auth.password_min_length", 8)

    var config Config
    if err := viper.ReadInConfig(); err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    if err := viper.Unmarshal(&config); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }

    return &config, nil
}
```

### 9. Development Workflow & Tooling

#### 9.1 Build System & Dependencies
- **Go Modules** for dependency management and versioning
- **Makefile** for common build and development commands
- **Build tags** for optional features (e.g., `!production`)
- **ldflags** for build-time variable injection
- **CGO** disabled for static binaries when possible

#### 9.2 Code Generation
- **protoc-gen-go** for generating Go code from .proto files
- **protoc-gen-go-grpc** for generating gRPC server/client code
- **mockgen** for generating mocks for interfaces
- **swagger** for generating API documentation
- **go generate** commands in source files

#### 9.3 Testing Strategy
- **Unit tests** in same package with `_test.go` suffix
- **Integration tests** in separate test packages
- **Testify** for assertions and test suites
- **Mock generation** using mockgen for interface testing
- **Test database** separate from production database
- **Table-driven tests** for multiple test cases

#### 9.4 Development Commands
```bash
# Development
go run cmd/server/main.go                    # Run the application
go test ./...                                # Run all tests
go test -v ./...                            # Run tests with verbose output
go test -race ./...                         # Run tests with race detection
go vet ./...                                # Static analysis
go fmt ./...                                # Format code
gofmt -s -w .                              # Format and simplify code
go mod tidy                                 # Clean up dependencies
go mod download                             # Download dependencies
go build -o bin/server cmd/server/main.go  # Build binary

# Linting and quality
golangci-lint run                          # Run linter
staticcheck ./...                          # Static analysis
ineffassign ./...                          # Find ineffectual assignments
misspell ./...                             # Find misspellings

# Database
go run cmd/migrate/main.go up              # Run migrations
go run cmd/migrate/main.go down            # Rollback migrations
go run cmd/migrate/main.go create add_field  # Create new migration

# gRPC development
protoc --go_out=. --go-grpc_out=. api/proto/*.proto  # Generate gRPC code
grpcurl -plaintext localhost:50051 list              # List gRPC services

# Testing
go test -cover ./...                        # Run tests with coverage
go test -coverprofile=coverage.out ./...     # Generate coverage profile
go tool cover -html=coverage.out            # View coverage report
go test -bench=. ./...                      # Run benchmarks
```

#### 9.5 Environment Configuration
- **.env files** for local development
- **Environment variables** for production
- **Viper** for configuration management
- **Configuration structs** for type-safe configuration
- **Default values** for optional configuration

### 10. Performance & Security Guidelines

#### 10.1 Database Performance
- **Use connection pooling** with appropriate pool size
- **Prepared statements** for repeated queries
- **Use indexes** appropriately for query optimization
- **Batch operations** for bulk data operations
- **Read replicas** for read-heavy workloads
- **Query optimization** using EXPLAIN ANALYZE

#### 10.2 Caching Strategy
- **In-memory caching** for frequently accessed data using sync.Map
- **Redis** for distributed caching and session storage
- **Cache invalidation** strategy for data consistency
- **Cache-aside pattern** for database caching
- **TTL management** for cache entries

#### 10.3 Security Best Practices
- **JWT token expiration** and refresh mechanism
- **Rate limiting** on API endpoints using token bucket
- **Input validation** at multiple layers using validator
- **SQL injection prevention** through parameterized queries
- **CORS configuration** for web APIs
- **HTTPS enforcement** in production
- **Security headers** (X-Frame-Options, CSP, etc.)
- **Dependency scanning** for known vulnerabilities

#### 10.4 Monitoring & Observability
- **Structured logging** with correlation IDs using Zap
- **Metrics collection** using Prometheus and custom metrics
- **Health check endpoints** for service monitoring
- **Distributed tracing** using OpenTelemetry
- **Performance profiling** using pprof
- **Graceful shutdown** with context cancellation

## Go-Specific Implementation Rules

### 11. Memory Management and Performance
- **Prefer pass-by-value** for small structs (< 64 bytes)
- **Use pointers** for large structs or when mutation is needed
- **Avoid memory leaks** by properly closing resources
- **Use sync.Pool** for object pooling when appropriate
- **Minimize allocations** in hot paths

### 12. Interface Design and Implementation
- **Define small, focused interfaces** following Go conventions
- **Accept interfaces, return structs** for flexibility
- **Use interfaces** for dependency injection and testing
- **Implement interfaces consistently** across the codebase
- **Prefer composition over inheritance**

### 13. Package Organization
- **Follow the directory structure** defined in section 7.1
- **Use lowercase package names** with one or two words
- **Keep packages focused** - single responsibility per package
- **Internal packages** in internal/ are private to the module
- **Public packages** in pkg/ can be imported by external modules

### 14. Concurrent Programming Patterns
- **Use goroutines** for concurrent operations
- **Handle panic recovery** in goroutines
- **Use channels** for communication and synchronization
- **Implement proper cancellation** using context
- **Use sync primitives** (Mutex, WaitGroup, Once) appropriately
- **Avoid data races** with proper synchronization

### 15. Testing Strategy
- **Write table-driven tests** for multiple scenarios
- **Use testify** for assertions and test suites
- **Mock external dependencies** using generated mocks
- **Integration tests** in separate test packages
- **Follow AAA pattern**: Arrange, Act, Assert
- **Name tests descriptively**: Test<FunctionName>_<Scenario>_<ExpectedResult>

## Code Quality Standards

### 16. Clean Code Principles
- **Use meaningful, intention-revealing names** following Go conventions
- **Write small functions** that do one thing and do it well
- **Prefer self-documenting code**; use comments to explain "why" not "what"
- **Follow gofmt formatting** consistently
- **Implement explicit error handling** with meaningful messages
- **Eliminate code duplication** (DRY principle)
- **Use idiomatic Go** patterns and conventions

### 17. Error Handling
- **Handle errors explicitly** where they occur
- **Define custom error types** for domain errors
- **Use fmt.Errorf with %w** for error wrapping
- **Provide clear, actionable error messages**
- **Handle errors at appropriate boundaries**
- **Log errors with context** for debugging

### 18. Documentation Standards
- **Use godoc comments** for public API documentation
- **Document all exported types and functions**
- **Include examples** in documentation
- **Explain complex business logic** in code comments
- **Maintain README** with project overview and setup instructions
- **Generate API documentation** using swagger

## Development Workflow

### 19. Code Generation Guidelines
- **Always follow the architectural patterns** defined above
- **Generate tests** for all new functionality
- **Use meaningful names** that reflect domain concepts
- **Implement proper error handling** and validation
- **Follow the established directory structure**
- **Add appropriate documentation** and comments
- **Consider performance implications** of generated code

### 20. Refactoring Guidelines
- **Maintain architectural boundaries** during refactoring
- **Preserve existing interface contracts** unless explicitly changing them
- **Update tests** when refactoring functionality
- **Document breaking changes** in commit messages
- **Ensure backward compatibility** when possible
- **Run full test suite** after refactoring

### 21. Security and Performance
- **Validate all inputs** at boundaries
- **Implement proper authentication** and authorization
- **Use secure defaults** for all configurations
- **Consider resource limits** and timeouts
- **Implement appropriate caching** strategies
- **Use proper database indexing** for performance

## AI Agent Specific Instructions

### 22. Development Rules for Claude Code
- **Always prioritize** architectural integrity over quick fixes
- **Ask clarifying questions** when requirements are ambiguous
- **Suggest improvements** when you see opportunities
- **Maintain consistency** with existing code patterns
- **Consider long-term maintainability** in all decisions
- **Follow the principle of least surprise** in API design
- **Use Go idioms** and follow community best practices
- **Prefer standard library** packages when possible

### 23. Code Review Checklist
Before completing any task, verify:
- [ ] Follows clean architecture principles
- [ ] Implements proper DDD patterns
- [ ] Adheres to SOLID principles
- [ ] Has appropriate tests with good coverage
- [ ] Uses meaningful names and clear structure
- [ ] Handles errors appropriately with explicit checks
- [ ] Includes necessary documentation with godoc comments
- [ ] Follows Go naming conventions and idioms
- [ ] Maintains architectural boundaries
- [ ] Implements proper logging where needed
- [ ] Uses interfaces for abstractions
- [ ] Handles concurrent operations safely

### 24. Project-Specific Requirements
- **Use Go Modules** for dependency management
- **Follow semantic versioning** for releases
- **Implement structured logging** with Zap
- **Use GORM or SQLx** for database operations
- **Implement proper configuration** management with Viper
- **Use Gin** for HTTP web framework
- **Implement proper error wrapping** with fmt.Errorf
- **Write table-driven tests** for comprehensive coverage

## Continuous Integration

### 25. CI/CD Requirements
- **Run go test ./...** in CI pipeline
- **Use golangci-lint** for comprehensive linting
- **Run go fmt** for formatting checks
- **Security scanning** for dependencies with gosec
- **Performance benchmarks** where applicable
- **Documentation generation** and deployment
- **Docker image building** and pushing

### 26. Commit Message Standards
- **Use conventional commit format**: type(scope): description
- **Types**: feat, fix, docs, style, refactor, test, chore
- **Scope**: domain, application, infrastructure, presentation
- **Description**: concise and imperative
- **Body**: explain what and why, not how
- **Footer**: breaking changes, issues, etc.

## Final Instructions

### 27. Daily Development Practices
- **Run the tests of the touched packages and of the packages that import a changed exported API** (one step out, never `./...`) before committing (full suite and integration tests in the weekly run)
- **Use go build** frequently during development
- **Apply golangci-lint suggestions** for code quality
- **Format code** with gofmt
- **Review changes** for architectural compliance
- **Update documentation** when changing APIs
- **Run integration tests** in the weekly run, and before a release

### 28. Long-term Maintainability
- **Prefer explicit over implicit** code
- **Keep dependencies** minimal and updated
- **Use build tags** for experimental features
- **Monitor performance** and optimize bottlenecks
- **Plan for scalability** in architectural decisions
- **Maintain backward compatibility** when possible
- **Use Go modules** for version management

Remember: These guidelines are principles to help create maintainable, scalable, and robust Go software systems. When in doubt, prioritize clarity, simplicity, and architectural integrity over cleverness or convenience.
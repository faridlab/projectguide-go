# Go Project Guide Template

A comprehensive Go project template implementing clean architecture, domain-driven design, and modern Go best practices.

## 🚀 Features

- **Clean Architecture**: Layered architecture with clear separation of concerns
- **Domain-Driven Design**: DDD patterns for business logic organization
- **Modern Go Stack**: Gin, GORM, PostgreSQL, Redis, gRPC
- **API Documentation**: OpenAPI/Swagger specifications
- **Testing Strategy**: Comprehensive testing with unit, integration, and E2E tests
- **Configuration Management**: Environment-based configuration with Viper
- **Logging & Monitoring**: Structured logging with Zap and OpenTelemetry
- **Authentication**: JWT-based authentication and authorization
- **Docker Support**: Multi-stage Docker builds and docker-compose
- **CI/CD Ready**: GitHub Actions workflow configuration

## 📁 Project Structure

```
project-name/
├── cmd/                      # Application entry points
│   ├── server/               # HTTP server application
│   ├── cli/                  # CLI application
│   └── worker/               # Background worker
├── internal/                 # Private application code
│   ├── domain/              # Domain layer - core business logic
│   ├── application/         # Application layer - use cases
│   ├── infrastructure/     # Infrastructure layer - external concerns
│   └── presentation/      # Presentation layer - HTTP/gRPC handlers
├── pkg/                    # Public library code
├── api/                    # API definitions (proto, OpenAPI)
├── configs/                # Configuration files
├── migrations/             # Database migration files
├── test/                   # Integration and E2E tests
├── scripts/                # Build and deployment scripts
├── docs/                   # Project documentation
├── go.mod                  # Go module definition
├── Makefile                # Build commands
├── Dockerfile              # Docker configuration
└── docker-compose.yml      # Local development environment
```

## 🛠️ Technology Stack

### Core Frameworks & Libraries

| Category | Library | Version | Purpose |
|----------|---------|---------|---------|
| **Web Framework** | [Gin](https://github.com/gin-gonic/gin) | 1.9+ | HTTP web framework |
| **Database ORM** | [GORM](https://gorm.io/) | 1.25+ | Database operations |
| **Database Drivers** | [pgx](https://github.com/jackc/pgx) | 5.4+ | PostgreSQL driver |
| **Caching** | [Redis](https://github.com/redis/go-redis) | 9.3+ | Caching and session storage |
| **gRPC** | [gRPC-go](https://grpc.io/docs/languages/go/) | 1.58+ | High-performance RPC |
| **Configuration** | [Viper](https://github.com/spf13/viper) | 1.17+ | Configuration management |
| **Logging** | [Zap](https://github.com/uber-go/zap) | 1.26+ | Structured logging |
| **Authentication** | [golang-jwt](https://github.com/golang-jwt/jwt) | 5.0+ | JWT token handling |
| **Validation** | [validator](https://github.com/go-playground/validator) | 10.16+ | Input validation |
| **Testing** | [testify](https://github.com/stretchr/testify) | 1.8+ | Testing framework |
| **Mocking** | [mockgen](https://github.com/golang/mock) | 1.6+ | Mock generation |

### Development & DevOps Tools

| Category | Library | Purpose |
|----------|---------|---------|
| **Code Generation** | protoc-gen-go | Protocol buffer code generation |
| **Migration Tool** | golang-migrate | Database migrations |
| **Linting** | golangci-lint | Go linting and static analysis |
| **API Documentation** | swaggo | OpenAPI/Swagger generation |
| **Docker** | Multi-stage builds | Containerization |
| **Makefile** | Build automation | Common development commands |

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or later
- PostgreSQL 14+
- Redis 6+
- Docker (optional, for containerized development)

### 1. Clone and Setup

```bash
git clone <repository-url>
cd projectguide-go

# Copy environment configuration
cp .env.example .env
# Edit .env with your configuration

# Install dependencies
go mod download

# Run database migrations
go run cmd/migrate/main.go up
```

### 2. Run the Application

```bash
# Development server
go run cmd/server/main.go

# Or with make
make run

# Build and run
make build
./bin/server
```

### 3. Verify Installation

```bash
# Health check
curl http://localhost:8080/health

# API documentation
open http://localhost:8080/swagger/index.html
```

## 📚 Documentation

- **[Development Setup](docs/development/setup.md)** - Environment setup and getting started
- **[Architecture Guide](docs/architecture/README.md)** - Technical architecture and design decisions
- **[API Documentation](docs/architecture/api-specification.md)** - REST API endpoints and contracts
- **[Testing Strategy](docs/development/testing.md)** - Testing guidelines and practices
- **[Deployment Guide](docs/architecture/deployment-guide.md)** - Production deployment instructions

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run integration tests
go test ./test/integration/...

# Run tests with race detection
go test -race ./...

# Run benchmarks
go test -bench=. ./...
```

## 🔧 Development Workflow

### Common Commands

```bash
# Build the application
make build

# Run tests
make test

# Format code
make fmt

# Run linter
make lint

# Run database migrations
make migrate-up

# Create new migration
make migrate-create name=create_users_table

# Run with Docker
make docker-run

# Stop Docker containers
make docker-stop
```

### Feature Development

1. Create feature branch: `git checkout -b feature/your-feature-name`
2. Make changes following the established patterns
3. Add tests for new functionality
4. Run tests and linting: `make test lint`
5. Commit changes: `git commit -m "feat: add your feature"`
6. Push and create pull request

## 🏗️ Architecture Overview

This project follows Clean Architecture principles with clear separation between layers:

- **Domain Layer**: Core business logic, entities, and domain services
- **Application Layer**: Use cases, application services, and DTOs
- **Infrastructure Layer**: Database, external APIs, and framework integration
- **Presentation Layer**: HTTP handlers, gRPC services, and models

### Key Patterns

- **Repository Pattern**: Abstract data access using interfaces
- **CQRS**: Separate command and query responsibilities
- **Dependency Injection**: Constructor-based dependency injection
- **Event-Driven**: Domain events for loose coupling
- **SOLID Principles**: Single responsibility, open/closed, Liskov, interface segregation, dependency inversion

## 🔐 Security Features

- **JWT Authentication**: Token-based authentication with expiration
- **Password Hashing**: bcrypt for secure password storage
- **Input Validation**: Comprehensive validation using struct tags
- **SQL Injection Prevention**: Parameterized queries via GORM
- **CORS Configuration**: Configurable cross-origin resource sharing
- **Rate Limiting**: Token bucket rate limiting
- **Security Headers**: X-Frame-Options, CSP, and other security headers

## 📊 Monitoring & Observability

- **Structured Logging**: JSON-formatted logs with correlation IDs
- **Health Checks**: Endpoint for service health monitoring
- **Metrics**: Prometheus-compatible metrics
- **Distributed Tracing**: OpenTelemetry support
- **Performance Profiling**: pprof integration for performance analysis

## 🚀 Deployment

### Docker Deployment

```bash
# Build Docker image
make docker-build

# Run with Docker Compose
make docker-run

# Stop containers
make docker-stop
```

### Environment Configuration

The application supports multiple environments through configuration files:

- `configs/config.yaml` - Base configuration
- `configs/config-local.yaml` - Local development overrides
- `configs/config-prod.yaml` - Production overrides

Environment variables can be used to override configuration values:

```bash
export DATABASE_HOST=localhost
export DATABASE_PORT=5432
export JWT_SECRET=your-secret-key
export LOG_LEVEL=debug
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes following the coding standards
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

### Code Quality Standards

- Follow Go conventions and idioms
- Write clear, self-documenting code
- Include comprehensive tests
- Update documentation as needed
- Use proper error handling
- Follow the established architecture patterns

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

- **Documentation**: Check the [docs](docs/) directory for detailed guides
- **Issues**: Report bugs and request features via GitHub Issues
- **Discussions**: Use GitHub Discussions for questions and ideas

## 🎯 Project Goals

- Provide a solid foundation for Go web applications
- Demonstrate clean architecture and DDD patterns
- Include modern Go development best practices
- Support scalable and maintainable codebases
- Enable rapid development with production-ready features

---

*Built with ❤️ for the Go community*
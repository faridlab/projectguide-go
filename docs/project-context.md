# Project Context Summary

This file provides a quick overview of the project for AI assistants and developers.

## Project Overview

**Project Name**: [YOUR PROJECT NAME HERE]

**Project Type**: Rust-based web application following Clean Architecture principles

**Key Technologies**:
- Rust with Actix Web
- PostgreSQL database
- Clean Architecture + DDD patterns
- JWT authentication
- gRPC support

## Current Status

This is a **framework/template project** that demonstrates best practices for building production-ready Rust applications.

## Architecture

The project follows **Clean Architecture** with clear layer separation:

```
src/
├── domain/          # Core business logic (no framework dependencies)
├── application/     # Use cases and application services
├── infrastructure/  # Database, external APIs, config
├── presentation/    # HTTP controllers, gRPC services
└── shared/          # Common utilities and error handling
```

## Key Features Implemented

- ✅ Clean Architecture structure
- ✅ Domain-driven design patterns
- ✅ HTTP REST API with Actix Web
- ✅ gRPC service support
- ✅ JWT authentication middleware
- ✅ PostgreSQL integration with SQLx
- ✅ Comprehensive error handling
- ✅ Structured logging with tracing
- ✅ CORS middleware
- ✅ Health check endpoints

## Development Guidelines

When working on this project:

1. **Always follow the architectural patterns** defined in `CLAUDE.md`
2. **Check the BRD** (`docs/BRD.md`) for business requirements
3. **Maintain layer separation** - domain layer should not depend on frameworks
4. **Use Result types** for error handling
5. **Write tests** for all functionality
6. **Follow Rust naming conventions** and idioms

## Important Files to Reference

- `CLAUDE.md` - Development guidelines and architectural rules
- `docs/BRD.md` - Business requirements document template
- `Cargo.toml` - Dependencies and project configuration
- `README.md` - Project setup and usage instructions

## Getting Started

For new development tasks:

1. Read the relevant sections in `docs/BRD.md` for requirements
2. Check `CLAUDE.md` for architectural patterns
3. Identify which layer(s) your changes affect
4. Follow the established coding patterns
5. Add appropriate tests

## Business Context

**[FILL THIS SECTION based on your specific project]**
- What problem does this project solve?
- Who are the users?
- What are the key business goals?
- What are the success criteria?

---
*This file should be updated as the project evolves. It serves as a quick reference for anyone working on the codebase.*
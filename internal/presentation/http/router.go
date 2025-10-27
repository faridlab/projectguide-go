package http

import (
	"github.com/gin-gonic/gin"

	"github.com/projectguide/go/internal/application/usecase"
	"github.com/projectguide/go/internal/infrastructure/security"
	"github.com/projectguide/go/internal/presentation/http/handler"
	"github.com/projectguide/go/internal/presentation/http/middleware"
	"go.uber.org/zap"
)

// Router configures the HTTP routes
type Router struct {
	engine *gin.Engine
}

// NewRouter creates a new router with all routes configured
func NewRouter(
	logger *zap.Logger,
	jwtManager *security.JWTManager,
	createUserUseCase *usecase.CreateUserUseCase,
	getUserUseCase *usecase.GetUserUseCase,
	listUsersUseCase *usecase.ListUsersUseCase,
) *Router {
	gin.SetMode(gin.ReleaseMode)
	if logger.Core().Enabled(zap.DebugLevel) {
		gin.SetMode(gin.DebugMode)
	}

	engine := gin.New()

	// Add middleware
	engine.Use(middleware.RecoveryMiddleware(logger))
	engine.Use(middleware.LoggingMiddleware(logger))
	engine.Use(middleware.RequestIDMiddleware())
	engine.Use(middleware.CORSMiddleware())

	// Create handlers
	userHandler := handler.NewUserHandler(
		createUserUseCase,
		getUserUseCase,
		listUsersUseCase,
	)

	// Setup routes
	setupRoutes(engine, userHandler, jwtManager)

	return &Router{
		engine: engine,
	}
}

// setupRoutes configures all application routes
func setupRoutes(
	engine *gin.Engine,
	userHandler *handler.UserHandler,
	jwtManager *security.JWTManager,
) {
	// Health check routes
	engine.GET("/health", healthCheck)
	engine.GET("/health/detailed", detailedHealthCheck)
	engine.GET("/ready", readinessCheck)
	engine.GET("/live", livenessCheck)

	// API routes
	v1 := engine.Group("/api/v1")
	{
		// Public routes
		public := v1.Group("/")
		{
			// User routes (public for now, can be made private with auth middleware)
			public.POST("/users", userHandler.CreateUser)
			public.GET("/users", userHandler.ListUsers)
			public.GET("/users/:id", userHandler.GetUser)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		{
			// Add protected routes here
			// Example: protected.PUT("/users/:id", userHandler.UpdateUser)
			// Example: protected.DELETE("/users/:id", userHandler.DeleteUser)
		}
	}

	// Swagger documentation (if available)
	// engine.Static("/swagger", "./docs/swagger")
	// engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

// GetEngine returns the Gin engine
func (r *Router) GetEngine() *gin.Engine {
	return r.engine
}

// Health check handlers
func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
		"service": "projectguide-go",
	})
}

func detailedHealthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
		"service": "projectguide-go",
		"version": "1.0.0",
		"details": gin.H{
			"database": "ok",
			"redis":    "ok",
		},
	})
}

func readinessCheck(c *gin.Context) {
	// Add readiness checks here (database connectivity, etc.)
	c.JSON(200, gin.H{
		"status": "ready",
	})
}

func livenessCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "alive",
	})
}
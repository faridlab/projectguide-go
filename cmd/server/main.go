package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/projectguide/go/internal/application/usecase"
	"github.com/projectguide/go/internal/infrastructure/config"
	"github.com/projectguide/go/internal/infrastructure/persistence/postgres"
	"github.com/projectguide/go/internal/infrastructure/security"
	httppresentation "github.com/projectguide/go/internal/presentation/http"
)

// @title ProjectGuide Go API
// @version 1.0
// @description A comprehensive Go project template implementing clean architecture
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("./configs")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger := initLogger(cfg.Logging, cfg.App.Debug)
	defer logger.Sync()

	logger.Info("Starting ProjectGuide Go server",
		zap.String("version", "1.0.0"),
		zap.String("environment", cfg.App.Env),
		zap.Int("port", cfg.Server.Port),
	)

	// Initialize database
	db, err := postgres.NewConnection(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Run auto migrations
	if err := postgres.AutoMigrate(db); err != nil {
		logger.Fatal("Failed to run database migrations", zap.Error(err))
	}

	// Initialize repositories
	userRepo := postgres.NewUserRepository(db)

	// Initialize security components
	passwordHasher := security.NewBcryptPasswordHasher(bcrypt.DefaultCost)
	jwtManager := security.NewJWTManager(cfg.Auth.JWTSecret, cfg.Auth.JWTExpiration)

	// Initialize use cases
	createUserUseCase := usecase.NewCreateUserUseCase(userRepo, passwordHasher)
	getUserUseCase := usecase.NewGetUserUseCase(userRepo)
	listUsersUseCase := usecase.NewListUsersUseCase(userRepo)

	// Initialize HTTP router
	router := httppresentation.NewRouter(
		logger,
		jwtManager,
		createUserUseCase,
		getUserUseCase,
		listUsersUseCase,
	)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router.GetEngine(),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Starting HTTP server",
			zap.String("address", server.Addr),
		)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Create a deadline for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}

// initLogger initializes the zap logger
func initLogger(cfg config.LoggingConfig, debug bool) *zap.Logger {
	var logger *zap.Logger
	var err error

	// Determine log level
	level := zap.InfoLevel
	switch cfg.Level {
	case "debug":
		level = zap.DebugLevel
	case "info":
		level = zap.InfoLevel
	case "warn":
		level = zap.WarnLevel
	case "error":
		level = zap.ErrorLevel
	}

	// Build zap config
	var zapConfig zap.Config
	if cfg.Format == "json" || !debug {
		zapConfig = zap.NewProductionConfig()
	} else {
		zapConfig = zap.NewDevelopmentConfig()
	}
	zapConfig.Level = zap.NewAtomicLevelAt(level)

	logger, err = zapConfig.Build()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	return logger
}
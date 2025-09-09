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

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"go.uber.org/zap"

	"github.com/user-service/internal/api/graphql"
	"github.com/user-service/internal/api/rest"
	"github.com/user-service/internal/application"
	"github.com/user-service/internal/infrastructure/auth"
	"github.com/user-service/internal/infrastructure/cache"
	"github.com/user-service/internal/infrastructure/persistence"
	"github.com/user-service/pkg/logger"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize logger
	loggerInstance, err := logger.NewLogger("info")
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer loggerInstance.Sync()

	// Get port from environment variable or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize database connection
	db, err := persistence.NewPostgresDB()
	if err != nil {
		loggerInstance.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Run database migrations
	if err := persistence.RunMigrations(); err != nil {
		loggerInstance.Fatal("Failed to run database migrations", zap.Error(err))
	}

	// Initialize repositories
	userRepo := persistence.NewUserRepository(db)

	// Initialize Redis cache
	redisClient, err := cache.NewRedisClient()
	if err != nil {
		loggerInstance.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()

	// Initialize auth service
	authService := auth.NewJWTService()

	// Initialize application services
	userService := application.NewUserService(userRepo, redisClient, authService, loggerInstance)

	// Initialize router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Initialize REST API handlers
	restHandler := rest.NewHandler(userService, authService, loggerInstance)
	restHandler.RegisterRoutes(r)

	// Initialize GraphQL server
	gqlServer := graphql.NewServer(userService, authService, loggerInstance)
	r.Mount("/graphql", gqlServer.Handler())

	// Create HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: r,
	}

	// Start server in a goroutine
	go func() {
		loggerInstance.Info("Starting server", zap.String("port", port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			loggerInstance.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	loggerInstance.Info("Shutting down server...")

	// Create context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown server
	if err := srv.Shutdown(ctx); err != nil {
		loggerInstance.Fatal("Server forced to shutdown", zap.Error(err))
	}

	loggerInstance.Info("Server exited properly")
}
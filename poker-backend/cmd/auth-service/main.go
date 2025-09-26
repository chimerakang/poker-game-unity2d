package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"poker-backend/internal/auth/repository"
	"poker-backend/internal/auth/service"
	"poker-backend/internal/common/config"
	"poker-backend/internal/common/database"
	"poker-backend/pkg/jwt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize databases
	postgres, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer postgres.Close()

	redis, err := database.NewRedisDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redis.Close()

	// Initialize JWT manager
	jwtManager := jwt.NewManager(
		cfg.JWT.Secret,
		time.Duration(cfg.JWT.AccessTokenExpire)*time.Second,
		time.Duration(cfg.JWT.RefreshTokenExpire)*time.Second,
	)

	// Initialize repositories
	userRepo := repository.NewUserRepository(postgres)
	sessionRepo := repository.NewSessionRepository(postgres)

	// Initialize services
	_ = service.NewAuthService(userRepo, sessionRepo, jwtManager, redis, cfg)

	// Create gRPC server
	server := grpc.NewServer()

	// Register health check service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)

	// Enable reflection for development
	if cfg.Environment == "development" {
		reflection.Register(server)
	}

	// Create listener
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Server.AuthServicePort))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("🔐 Auth Service starting on port %s", cfg.Server.AuthServicePort)
	log.Printf("🗄️  Connected to PostgreSQL at %s:%s", cfg.Database.Host, cfg.Database.Port)
	log.Printf("🔥 Connected to Redis at %s:%s", cfg.Redis.Host, cfg.Redis.Port)

	// Start session cleanup worker
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start session cleanup in a goroutine
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := sessionRepo.DeleteExpired(ctx); err != nil {
					log.Printf("Failed to cleanup expired sessions: %v", err)
				}
			}
		}
	}()

	// Start server in a goroutine
	go func() {
		if err := server.Serve(listener); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// Set health status to serving
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Wait for interrupt signal to gracefully shutdown the server
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("🛑 Shutting down auth service...")

	// Set health status to not serving
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)

	// Graceful shutdown
	server.GracefulStop()
	log.Println("✅ Auth service stopped")
}

// Note: This is a basic main file. In the next steps, we'll add:
// 1. gRPC handler registration
// 2. Proper error handling and logging
// 3. Metrics and monitoring
// 4. More sophisticated middleware
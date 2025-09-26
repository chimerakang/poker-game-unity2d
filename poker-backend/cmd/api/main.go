package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"poker-backend/api/proto/game"
	gameService "poker-backend/internal/game/service"
	"poker-backend/internal/table/handler"
	"poker-backend/internal/table/repository"
	"poker-backend/internal/table/service"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

func main() {
	// 創建表格repository（這裡使用mock，生產環境應該使用PostgreSQL）
	tableRepo := repository.NewMockTableRepository()

	// 創建表格服務
	tableService := service.NewTableService(tableRepo)

	// 創建HTTP處理器
	httpHandler := handler.NewTableHandler(tableService)

	// 創建gRPC服務
	grpcGameService := gameService.NewGameServiceServer(tableService)

	// 啟動HTTP服務器
	go startHTTPServer(httpHandler)

	// 啟動gRPC服務器
	go startGRPCServer(grpcGameService)

	// 等待中斷信號
	waitForShutdown()
}

func startHTTPServer(handler *handler.TableHandler) {
	router := gin.Default()

	// 添加CORS中間件
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// 健康檢查端點
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now(),
			"service":   "poker-game-backend",
		})
	})

	// API版本路由
	v1 := router.Group("/api/v1")
	{
		// 註冊表格路由
		handler.RegisterRoutes(v1)

		// 測試端點
		v1.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Poker Game API is running!",
				"version": "v1.0.0",
				"features": []string{
					"Table Management",
					"Player Actions",
					"Real-time Game Events",
					"Texas Hold'em Rules Engine",
				},
			})
		})
	}

	// 啟動HTTP服務器
	port := getEnv("HTTP_PORT", "8080")
	log.Printf("Starting HTTP server on port %s", port)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}

func startGRPCServer(gameService *gameService.GameServiceServer) {
	port := getEnv("GRPC_PORT", "50051")
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen on gRPC port %s: %v", port, err)
	}

	s := grpc.NewServer()
	game.RegisterGameServiceServer(s, gameService)

	log.Printf("Starting gRPC server on port %s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}

func waitForShutdown() {
	// 創建一個通道來接收系統信號
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// 阻塞等待信號
	<-quit
	log.Println("Shutting down servers...")

	// 這裡可以添加優雅關閉的邏輯
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 等待所有操作完成
	select {
	case <-ctx.Done():
		log.Println("Timeout reached, forcing shutdown")
	default:
		log.Println("Servers stopped gracefully")
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
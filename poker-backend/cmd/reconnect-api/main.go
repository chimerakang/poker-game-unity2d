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

	reconnectHandler "poker-backend/internal/reconnect/handler"
	reconnectService "poker-backend/internal/reconnect/service"

	"github.com/gin-gonic/gin"
	"github.com/rs/cors"
)

func main() {
	// 創建 Gin 路由器
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// 添加健康檢查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"service":   "reconnect-api",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	// 創建重連服務
	reconnectSvc := reconnectService.NewReconnectService()

	// 啟動清理 worker
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reconnectSvc.StartCleanupWorker(ctx)

	// 創建 handler
	reconnectHdl := reconnectHandler.NewReconnectHandler(reconnectSvc)

	// 註冊路由
	api := router.Group("/api/v1")
	reconnectHdl.RegisterRoutes(api)

	// 添加 CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handler := c.Handler(router)

	// 創建 HTTP 伺服器
	port := os.Getenv("RECONNECT_API_PORT")
	if port == "" {
		port = "8081"
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("🔄 Reconnect API starting on port %s", port)

	// 啟動伺服器
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中斷信號
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("🛑 Shutting down Reconnect API...")

	// 優雅關閉
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("✅ Reconnect API stopped")
}

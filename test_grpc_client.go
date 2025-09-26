package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	log.Println("🧪 Starting gRPC Connection Test...")

	// Test Auth Service
	log.Println("📌 Testing Auth Service (localhost:8001)")
	testGRPCHealthCheck("localhost:8001", "auth-service")

	// Test User Service
	log.Println("📌 Testing User Service (localhost:8002)")
	testGRPCHealthCheck("localhost:8002", "user-service")

	// Test Game Service
	log.Println("📌 Testing Game Service (localhost:8003)")
	testGRPCHealthCheck("localhost:8003", "game-service")

	log.Println("✅ gRPC Connection Tests Completed")
}

func testGRPCHealthCheck(address, serviceName string) {
	// Create gRPC connection
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("❌ Failed to connect to %s: %v", serviceName, err)
		return
	}
	defer conn.Close()

	// Create health check client
	client := grpc_health_v1.NewHealthClient(conn)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Check health
	resp, err := client.Check(ctx, &grpc_health_v1.HealthCheckRequest{
		Service: "",
	})

	if err != nil {
		log.Printf("❌ Health check failed for %s: %v", serviceName, err)
		return
	}

	if resp.Status == grpc_health_v1.HealthCheckResponse_SERVING {
		log.Printf("✅ %s is healthy and serving", serviceName)
	} else {
		log.Printf("⚠️ %s status: %v", serviceName, resp.Status)
	}
}
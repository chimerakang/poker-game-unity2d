package main

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func checkService(port string, serviceName string) {
	// Create connection
	conn, err := grpc.NewClient(
		fmt.Sprintf("localhost:%s", port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		fmt.Printf("❌ %s (Port %s): Failed to connect - %v\n", serviceName, port, err)
		return
	}
	defer conn.Close()

	// Create health client
	client := grpc_health_v1.NewHealthClient(conn)

	// Check health with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	resp, err := client.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("❌ %s (Port %s): Health check failed - %v\n", serviceName, port, err)
		return
	}

	status := "UNKNOWN"
	switch resp.Status {
	case grpc_health_v1.HealthCheckResponse_SERVING:
		status = "SERVING"
		fmt.Printf("✅ %s (Port %s): %s - Response time: %v\n", serviceName, port, status, duration.Round(time.Millisecond))
	case grpc_health_v1.HealthCheckResponse_NOT_SERVING:
		status = "NOT_SERVING"
		fmt.Printf("⚠️  %s (Port %s): %s - Response time: %v\n", serviceName, port, status, duration.Round(time.Millisecond))
	default:
		fmt.Printf("❓ %s (Port %s): %s - Response time: %v\n", serviceName, port, status, duration.Round(time.Millisecond))
	}
}

func main() {
	fmt.Println("🔍 Performing gRPC Health Checks...")
	fmt.Println("=====================================")

	// Check all gRPC services
	services := map[string]string{
		"8001": "Auth Service",
		"8002": "User Service",
		"8003": "Game Service",
		"8004": "Table Service",
	}

	for port, name := range services {
		checkService(port, name)
	}
}
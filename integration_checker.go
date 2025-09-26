// Test file renamed to avoid Go test runner conflicts
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
)

type TestResults struct {
	ServiceHealth    []ServiceHealthResult
	NetworkLatency   []LatencyResult
	ConnectionStress []StressResult
	Summary          TestSummary
}

type ServiceHealthResult struct {
	ServiceName string
	Address     string
	Healthy     bool
	ResponseTime time.Duration
	Error       string
}

type LatencyResult struct {
	ServiceName string
	Address     string
	MinLatency  time.Duration
	MaxLatency  time.Duration
	AvgLatency  time.Duration
	Requests    int
}

type StressResult struct {
	ServiceName      string
	ConcurrentConns  int
	SuccessfulConns  int
	FailedConns      int
	AvgResponseTime  time.Duration
}

type TestSummary struct {
	TotalServices   int
	HealthyServices int
	TotalTests      int
	PassedTests     int
	ExecutionTime   time.Duration
}

func main() {
	log.Println("🧪 Starting Phase 2 Integration Test Suite")
	log.Println(strings.Repeat("=", 60))

	startTime := time.Now()
	results := TestResults{}

	// Test service health
	log.Println("🔍 Phase 1: Service Health Checks")
	results.ServiceHealth = testServiceHealth()

	// Test network latency
	log.Println("\n⚡ Phase 2: Network Latency Tests")
	results.NetworkLatency = testNetworkLatency()

	// Test connection stress
	log.Println("\n💪 Phase 3: Connection Stress Tests")
	results.ConnectionStress = testConnectionStress()

	// Generate summary
	results.Summary = TestSummary{
		TotalServices:   len(results.ServiceHealth),
		HealthyServices: countHealthyServices(results.ServiceHealth),
		ExecutionTime:   time.Since(startTime),
	}

	// Calculate total tests
	results.Summary.TotalTests = len(results.ServiceHealth) + len(results.NetworkLatency) + len(results.ConnectionStress)
	results.Summary.PassedTests = results.Summary.HealthyServices +
		countSuccessfulLatencyTests(results.NetworkLatency) +
		countSuccessfulStressTests(results.ConnectionStress)

	// Generate comprehensive report
	generateDetailedReport(results)

	// Test API Gateway if available
	testAPIGateway()

	log.Println("\n🎯 Phase 2 Integration Test Suite Completed!")
	log.Printf("⏱️  Total execution time: %.2f seconds", results.Summary.ExecutionTime.Seconds())
}

func testServiceHealth() []ServiceHealthResult {
	services := []struct {
		name    string
		address string
	}{
		{"Auth Service", "localhost:8001"},
		{"User Service", "localhost:8002"},
		{"Game Service", "localhost:8003"},
		{"Table Service", "localhost:8004"},
		{"API Gateway", "localhost:8000"},
	}

	var results []ServiceHealthResult

	for _, service := range services {
		result := ServiceHealthResult{
			ServiceName: service.name,
			Address:     service.address,
		}

		if service.name == "API Gateway" {
			// Test HTTP health check for API Gateway
			result = testHTTPHealth(service.name, service.address)
		} else {
			// Test gRPC health check for microservices
			result = testGRPCHealth(service.name, service.address)
		}

		results = append(results, result)

		status := "❌"
		if result.Healthy {
			status = "✅"
		}
		log.Printf("%s %s (%s) - %.2fms", status, result.ServiceName, result.Address,
			float64(result.ResponseTime.Nanoseconds())/1000000)

		if result.Error != "" {
			log.Printf("   Error: %s", result.Error)
		}
	}

	return results
}

func testGRPCHealth(serviceName, address string) ServiceHealthResult {
	start := time.Now()
	result := ServiceHealthResult{
		ServiceName: serviceName,
		Address:     address,
	}

	conn, err := grpc.Dial(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithTimeout(5*time.Second))
	if err != nil {
		result.Error = fmt.Sprintf("Connection failed: %v", err)
		result.ResponseTime = time.Since(start)
		return result
	}
	defer conn.Close()

	client := grpc_health_v1.NewHealthClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resp, err := client.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	result.ResponseTime = time.Since(start)

	if err != nil {
		result.Error = fmt.Sprintf("Health check failed: %v", err)
		return result
	}

	result.Healthy = resp.Status == grpc_health_v1.HealthCheckResponse_SERVING
	if !result.Healthy {
		result.Error = fmt.Sprintf("Service not serving, status: %v", resp.Status)
	}

	return result
}

func testHTTPHealth(serviceName, address string) ServiceHealthResult {
	start := time.Now()
	result := ServiceHealthResult{
		ServiceName: serviceName,
		Address:     address,
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://%s/health", address))
	result.ResponseTime = time.Since(start)

	if err != nil {
		result.Error = fmt.Sprintf("HTTP request failed: %v", err)
		return result
	}
	defer resp.Body.Close()

	result.Healthy = resp.StatusCode == http.StatusOK
	if !result.Healthy {
		result.Error = fmt.Sprintf("HTTP status: %d", resp.StatusCode)
	}

	return result
}

func testNetworkLatency() []LatencyResult {
	services := []struct {
		name    string
		address string
	}{
		{"Auth Service", "localhost:8001"},
		{"User Service", "localhost:8002"},
		{"Game Service", "localhost:8003"},
		{"API Gateway", "localhost:8000"},
	}

	var results []LatencyResult

	for _, service := range services {
		result := LatencyResult{
			ServiceName: service.name,
			Address:     service.address,
			Requests:    10,
		}

		var latencies []time.Duration

		for i := 0; i < result.Requests; i++ {
			var latency time.Duration

			if service.name == "API Gateway" {
				latency = measureHTTPLatency(service.address)
			} else {
				latency = measureGRPCLatency(service.address)
			}

			if latency > 0 {
				latencies = append(latencies, latency)
			}
		}

		if len(latencies) > 0 {
			result.MinLatency = latencies[0]
			result.MaxLatency = latencies[0]
			total := time.Duration(0)

			for _, lat := range latencies {
				total += lat
				if lat < result.MinLatency {
					result.MinLatency = lat
				}
				if lat > result.MaxLatency {
					result.MaxLatency = lat
				}
			}

			result.AvgLatency = total / time.Duration(len(latencies))
		}

		results = append(results, result)

		log.Printf("📊 %s: Min=%.2fms, Max=%.2fms, Avg=%.2fms (%d requests)",
			result.ServiceName,
			float64(result.MinLatency.Nanoseconds())/1000000,
			float64(result.MaxLatency.Nanoseconds())/1000000,
			float64(result.AvgLatency.Nanoseconds())/1000000,
			len(latencies))
	}

	return results
}

func measureGRPCLatency(address string) time.Duration {
	start := time.Now()

	conn, err := grpc.Dial(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithTimeout(2*time.Second))
	if err != nil {
		return 0
	}
	defer conn.Close()

	client := grpc_health_v1.NewHealthClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	_, err = client.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	if err != nil {
		return 0
	}

	return time.Since(start)
}

func measureHTTPLatency(address string) time.Duration {
	start := time.Now()

	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://%s/health", address))
	if err != nil {
		return 0
	}
	defer resp.Body.Close()

	return time.Since(start)
}

func testConnectionStress() []StressResult {
	services := []struct {
		name    string
		address string
	}{
		{"Auth Service", "localhost:8001"},
		{"Game Service", "localhost:8003"},
	}

	var results []StressResult
	concurrentConns := 20

	for _, service := range services {
		result := StressResult{
			ServiceName:     service.name,
			ConcurrentConns: concurrentConns,
		}

		// Channel to collect results
		resultChan := make(chan bool, concurrentConns)
		doneChan := make(chan time.Duration, concurrentConns)

		// Start concurrent connections
		for i := 0; i < concurrentConns; i++ {
			go func() {
				start := time.Now()
				success := testSingleConnection(service.address)
				resultChan <- success
				doneChan <- time.Since(start)
			}()
		}

		// Collect results
		var totalTime time.Duration
		for i := 0; i < concurrentConns; i++ {
			success := <-resultChan
			duration := <-doneChan

			totalTime += duration
			if success {
				result.SuccessfulConns++
			} else {
				result.FailedConns++
			}
		}

		if result.SuccessfulConns > 0 {
			result.AvgResponseTime = totalTime / time.Duration(result.SuccessfulConns)
		}

		results = append(results, result)

		log.Printf("💪 %s: %d/%d successful (%.1f%%) - Avg: %.2fms",
			result.ServiceName,
			result.SuccessfulConns, result.ConcurrentConns,
			float64(result.SuccessfulConns)/float64(result.ConcurrentConns)*100,
			float64(result.AvgResponseTime.Nanoseconds())/1000000)
	}

	return results
}

func testSingleConnection(address string) bool {
	conn, err := grpc.Dial(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithTimeout(3*time.Second))
	if err != nil {
		return false
	}
	defer conn.Close()

	client := grpc_health_v1.NewHealthClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err = client.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	return err == nil
}

func testAPIGateway() {
	log.Println("\n🌐 Testing API Gateway Functionality")

	// Test health endpoint
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://localhost:8000/health")
	if err != nil {
		log.Printf("❌ API Gateway health check failed: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		log.Printf("✅ API Gateway health check passed")

		// Read response body
		var healthData map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&healthData)

		if status, ok := healthData["status"]; ok && status == "healthy" {
			log.Printf("✅ API Gateway reports healthy status")
		}

		if service, ok := healthData["service"]; ok {
			log.Printf("✅ Service identifier: %v", service)
		}
	} else {
		log.Printf("❌ API Gateway health check returned status: %d", resp.StatusCode)
	}
}

// Helper functions
func countHealthyServices(results []ServiceHealthResult) int {
	count := 0
	for _, result := range results {
		if result.Healthy {
			count++
		}
	}
	return count
}

func countSuccessfulLatencyTests(results []LatencyResult) int {
	count := 0
	for _, result := range results {
		if result.AvgLatency > 0 {
			count++
		}
	}
	return count
}

func countSuccessfulStressTests(results []StressResult) int {
	count := 0
	for _, result := range results {
		if result.SuccessfulConns > result.ConcurrentConns/2 { // 50% threshold
			count++
		}
	}
	return count
}

func generateDetailedReport(results TestResults) {
	log.Println("\n" + strings.Repeat("=", 80))
	log.Println("📊 COMPREHENSIVE INTEGRATION TEST REPORT")
	log.Println(strings.Repeat("=", 80))

	// Service Health Summary
	log.Println("\n🔍 SERVICE HEALTH ANALYSIS:")
	for _, result := range results.ServiceHealth {
		status := "❌ DOWN"
		if result.Healthy {
			status = "✅ UP"
		}
		log.Printf("  %s %s (%s) - %.2fms response time",
			status, result.ServiceName, result.Address,
			float64(result.ResponseTime.Nanoseconds())/1000000)
	}

	// Latency Analysis
	log.Println("\n⚡ LATENCY PERFORMANCE ANALYSIS:")
	for _, result := range results.NetworkLatency {
		if result.AvgLatency > 0 {
			performance := "🟢 EXCELLENT"
			if result.AvgLatency > 100*time.Millisecond {
				performance = "🟡 GOOD"
			}
			if result.AvgLatency > 500*time.Millisecond {
				performance = "🔴 POOR"
			}

			log.Printf("  %s %s: %.2fms avg (%.2fms min, %.2fms max)",
				performance, result.ServiceName,
				float64(result.AvgLatency.Nanoseconds())/1000000,
				float64(result.MinLatency.Nanoseconds())/1000000,
				float64(result.MaxLatency.Nanoseconds())/1000000)
		}
	}

	// Stress Test Analysis
	log.Println("\n💪 STRESS TEST ANALYSIS:")
	for _, result := range results.ConnectionStress {
		successRate := float64(result.SuccessfulConns) / float64(result.ConcurrentConns) * 100
		performance := "🟢 EXCELLENT"
		if successRate < 90 {
			performance = "🟡 GOOD"
		}
		if successRate < 70 {
			performance = "🔴 POOR"
		}

		log.Printf("  %s %s: %.1f%% success rate (%d/%d connections)",
			performance, result.ServiceName, successRate,
			result.SuccessfulConns, result.ConcurrentConns)
	}

	// Overall Assessment
	log.Println("\n" + strings.Repeat("=", 80))
	log.Println("🎯 OVERALL SYSTEM ASSESSMENT:")
	log.Printf("   🔧 Services: %d/%d healthy (%.1f%%)",
		results.Summary.HealthyServices, results.Summary.TotalServices,
		float64(results.Summary.HealthyServices)/float64(results.Summary.TotalServices)*100)
	log.Printf("   ✅ Tests: %d/%d passed (%.1f%%)",
		results.Summary.PassedTests, results.Summary.TotalTests,
		float64(results.Summary.PassedTests)/float64(results.Summary.TotalTests)*100)
	log.Printf("   ⏱️  Execution Time: %.2f seconds", results.Summary.ExecutionTime.Seconds())

	// Readiness Assessment
	if results.Summary.HealthyServices == results.Summary.TotalServices {
		log.Println("\n🎉 SYSTEM STATUS: READY FOR DEPLOYMENT")
		log.Println("   All services are healthy and performing well.")
		log.Println("   The poker game backend is ready for Unity client integration.")
	} else {
		log.Println("\n⚠️  SYSTEM STATUS: NEEDS ATTENTION")
		log.Printf("   %d service(s) require attention before deployment.",
			results.Summary.TotalServices-results.Summary.HealthyServices)
	}

	// Recommendations
	log.Println("\n📋 RECOMMENDATIONS:")
	if results.Summary.HealthyServices < results.Summary.TotalServices {
		log.Println("   • Fix unhealthy services before proceeding")
	}

	// Check for high latency
	hasHighLatency := false
	for _, result := range results.NetworkLatency {
		if result.AvgLatency > 200*time.Millisecond {
			hasHighLatency = true
			break
		}
	}
	if hasHighLatency {
		log.Println("   • Investigate high latency services for optimization")
	}

	log.Println("   • Proceed with Unity client integration testing")
	log.Println("   • Implement end-to-end game flow testing")
	log.Println("   • Set up monitoring and alerting for production")

	log.Println(strings.Repeat("=", 80))
}
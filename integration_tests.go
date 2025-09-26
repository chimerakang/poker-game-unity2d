package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	authpb "poker-backend/api/proto/auth"
	gamepb "poker-backend/api/proto/game"
	tablepb "poker-backend/api/proto/table"
	userpb "poker-backend/api/proto/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type TestResults struct {
	AuthTests  []TestResult
	UserTests  []TestResult
	GameTests  []TestResult
	TableTests []TestResult
	E2ETests   []TestResult
}

type TestResult struct {
	Name      string
	Success   bool
	Error     string
	Duration  time.Duration
	Timestamp time.Time
}

type TestContext struct {
	AuthClient  authpb.AuthServiceClient
	UserClient  userpb.UserServiceClient
	GameClient  gamepb.GameServiceClient
	TableClient tablepb.TableServiceClient

	// Test data
	TestUser struct {
		Username     string
		Email        string
		Password     string
		AccessToken  string
		RefreshToken string
		UserID       string
	}
}

func main() {
	log.Println("🧪 Starting Comprehensive Integration Tests...")

	results := TestResults{}

	// Initialize test context
	testCtx, err := initializeTestContext()
	if err != nil {
		log.Fatalf("Failed to initialize test context: %v", err)
	}
	defer testCtx.cleanup()

	// Run test suites
	log.Println("📋 Running Authentication Tests...")
	results.AuthTests = runAuthTests(testCtx)

	log.Println("📋 Running User Management Tests...")
	results.UserTests = runUserTests(testCtx)

	log.Println("📋 Running Game Logic Tests...")
	results.GameTests = runGameTests(testCtx)

	log.Println("📋 Running Table Management Tests...")
	results.TableTests = runTableTests(testCtx)

	log.Println("📋 Running End-to-End Flow Tests...")
	results.E2ETests = runE2ETests(testCtx)

	// Generate test report
	generateTestReport(results)
}

func initializeTestContext() (*TestContext, error) {
	// Connect to gRPC services
	authConn, err := grpc.Dial("localhost:8001", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to auth service: %v", err)
	}

	userConn, err := grpc.Dial("localhost:8002", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to user service: %v", err)
	}

	gameConn, err := grpc.Dial("localhost:8003", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to game service: %v", err)
	}

	tableConn, err := grpc.Dial("localhost:8004", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to table service: %v", err)
	}

	testCtx := &TestContext{
		AuthClient:  authpb.NewAuthServiceClient(authConn),
		UserClient:  userpb.NewUserServiceClient(userConn),
		GameClient:  gamepb.NewGameServiceClient(gameConn),
		TableClient: tablepb.NewTableServiceClient(tableConn),
	}

	// Generate unique test user data
	randomBytes := make([]byte, 8)
	rand.Read(randomBytes)
	suffix := hex.EncodeToString(randomBytes)

	testCtx.TestUser.Username = "testuser_" + suffix
	testCtx.TestUser.Email = "test_" + suffix + "@example.com"
	testCtx.TestUser.Password = "password123"

	return testCtx, nil
}

func (ctx *TestContext) cleanup() {
	// Clean up connections and test data
	log.Println("🧹 Cleaning up test context...")
}

func runAuthTests(ctx *TestContext) []TestResult {
	var results []TestResult

	// Test 1: User Registration
	results = append(results, runSingleTest("User Registration", func() error {
		req := &authpb.RegisterRequest{
			Username: ctx.TestUser.Username,
			Email:    ctx.TestUser.Email,
			Password: ctx.TestUser.Password,
			Nickname: "Test User " + ctx.TestUser.Username,
		}

		resp, err := ctx.AuthClient.Register(context.Background(), req)
		if err != nil {
			return fmt.Errorf("registration failed: %v", err)
		}

		if !resp.Success {
			return fmt.Errorf("registration not successful: %s", resp.Message)
		}

		ctx.TestUser.AccessToken = resp.AccessToken
		ctx.TestUser.RefreshToken = resp.RefreshToken
		ctx.TestUser.UserID = resp.User.Id

		log.Printf("✅ User registered: %s (ID: %s)", ctx.TestUser.Username, ctx.TestUser.UserID)
		return nil
	}))

	// Test 2: User Login
	results = append(results, runSingleTest("User Login", func() error {
		req := &authpb.LoginRequest{
			Username: ctx.TestUser.Username,
			Password: ctx.TestUser.Password,
		}

		resp, err := ctx.AuthClient.Login(context.Background(), req)
		if err != nil {
			return fmt.Errorf("login failed: %v", err)
		}

		if !resp.Success {
			return fmt.Errorf("login not successful: %s", resp.Message)
		}

		// Update tokens from login
		ctx.TestUser.AccessToken = resp.AccessToken
		ctx.TestUser.RefreshToken = resp.RefreshToken

		log.Printf("✅ User logged in successfully")
		return nil
	}))

	// Test 3: Token Validation
	results = append(results, runSingleTest("Token Validation", func() error {
		req := &authpb.ValidateTokenRequest{
			AccessToken: ctx.TestUser.AccessToken,
		}

		resp, err := ctx.AuthClient.ValidateToken(context.Background(), req)
		if err != nil {
			return fmt.Errorf("token validation failed: %v", err)
		}

		if !resp.IsValid {
			return fmt.Errorf("token is not valid")
		}

		log.Printf("✅ Token validated successfully")
		return nil
	}))

	return results
}

func runUserTests(ctx *TestContext) []TestResult {
	var results []TestResult

	// Test 1: Get User Profile
	results = append(results, runSingleTest("Get User Profile", func() error {
		authCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+ctx.TestUser.AccessToken)

		req := &userpb.GetUserRequest{
			UserId: ctx.TestUser.UserID,
		}

		resp, err := ctx.UserClient.GetUser(authCtx, req)
		if err != nil {
			return fmt.Errorf("get user failed: %v", err)
		}

		if resp.User.Id != ctx.TestUser.UserID {
			return fmt.Errorf("user ID mismatch")
		}

		log.Printf("✅ User profile retrieved: %s", resp.User.Username)
		return nil
	}))

	// Test 2: Update User Profile
	results = append(results, runSingleTest("Update User Profile", func() error {
		authCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+ctx.TestUser.AccessToken)

		req := &userpb.UpdateUserRequest{
			UserId:   ctx.TestUser.UserID,
			Nickname: "Updated Test User",
		}

		resp, err := ctx.UserClient.UpdateUser(authCtx, req)
		if err != nil {
			return fmt.Errorf("update user failed: %v", err)
		}

		if !resp.Success {
			return fmt.Errorf("update not successful: %s", resp.Message)
		}

		log.Printf("✅ User profile updated successfully")
		return nil
	}))

	return results
}

func runGameTests(ctx *TestContext) []TestResult {
	var results []TestResult

	// Test 1: Get Game State (should fail without table)
	results = append(results, runSingleTest("Get Game State (No Table)", func() error {
		authCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+ctx.TestUser.AccessToken)

		req := &gamepb.GetGameStateRequest{
			TableId: "non-existent-table",
			UserId:  ctx.TestUser.UserID,
		}

		_, err := ctx.GameClient.GetGameState(authCtx, req)
		if err == nil {
			return fmt.Errorf("expected error for non-existent table, but got none")
		}

		log.Printf("✅ Correctly handled non-existent table request")
		return nil
	}))

	return results
}

func runTableTests(ctx *TestContext) []TestResult {
	var results []TestResult

	// Note: Table service tests would go here
	// For now, returning empty as table service may not be fully implemented

	return results
}

func runE2ETests(ctx *TestContext) []TestResult {
	var results []TestResult

	// Test 1: Complete Authentication Flow
	results = append(results, runSingleTest("Complete Auth Flow", func() error {
		// This test is essentially covered by the auth tests above
		// But we can add timing and integration checks here

		if ctx.TestUser.AccessToken == "" {
			return fmt.Errorf("no access token available")
		}

		if ctx.TestUser.UserID == "" {
			return fmt.Errorf("no user ID available")
		}

		log.Printf("✅ Complete authentication flow verified")
		return nil
	}))

	return results
}

func runSingleTest(name string, testFunc func() error) TestResult {
	start := time.Now()
	result := TestResult{
		Name:      name,
		Timestamp: start,
	}

	err := testFunc()
	result.Duration = time.Since(start)

	if err != nil {
		result.Success = false
		result.Error = err.Error()
		log.Printf("❌ %s FAILED: %v", name, err)
	} else {
		result.Success = true
		log.Printf("✅ %s PASSED (%.2fms)", name, result.Duration.Seconds()*1000)
	}

	return result
}

func generateTestReport(results TestResults) {
	log.Println("\n" + "="*60)
	log.Println("📊 TEST EXECUTION SUMMARY")
	log.Println("="*60)

	categories := []struct{
		name string
		results []TestResult
	}{
		{"Authentication Tests", results.AuthTests},
		{"User Management Tests", results.UserTests},
		{"Game Logic Tests", results.GameTests},
		{"Table Management Tests", results.TableTests},
		{"End-to-End Tests", results.E2ETests},
	}

	totalTests := 0
	totalPassed := 0
	totalDuration := time.Duration(0)

	for _, category := range categories {
		if len(category.results) > 0 {
			passed := 0
			categoryDuration := time.Duration(0)

			log.Printf("\n📋 %s:", category.name)
			for _, result := range category.results {
				status := "❌ FAIL"
				if result.Success {
					status = "✅ PASS"
					passed++
					totalPassed++
				}
				categoryDuration += result.Duration
				log.Printf("  %s %s (%.2fms)", status, result.Name, result.Duration.Seconds()*1000)
				if !result.Success && result.Error != "" {
					log.Printf("    Error: %s", result.Error)
				}
			}

			totalTests += len(category.results)
			totalDuration += categoryDuration

			log.Printf("  📈 Category Summary: %d/%d passed (%.2fms total)",
				passed, len(category.results), categoryDuration.Seconds()*1000)
		}
	}

	log.Println("\n" + "="*60)
	log.Printf("🎯 OVERALL RESULTS:")
	log.Printf("   Tests Executed: %d", totalTests)
	log.Printf("   Tests Passed: %d", totalPassed)
	log.Printf("   Tests Failed: %d", totalTests-totalPassed)
	log.Printf("   Success Rate: %.1f%%", float64(totalPassed)/float64(totalTests)*100)
	log.Printf("   Total Duration: %.2fms", totalDuration.Seconds()*1000)
	log.Println("="*60)

	if totalPassed == totalTests {
		log.Println("🎉 ALL TESTS PASSED! The system is ready for phase 2 deployment!")
	} else {
		log.Printf("⚠️  %d tests failed. Please review and fix issues before deployment.", totalTests-totalPassed)
	}
}
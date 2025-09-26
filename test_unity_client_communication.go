package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Test Unity client communication patterns
func main() {
	fmt.Println("🎮 Testing Unity Client Communication Patterns")
	fmt.Println("=============================================")

	baseURL := "http://localhost:9999"
	client := &http.Client{Timeout: 10 * time.Second}

	// Test 1: Health Check (mimics Unity's basic connectivity test)
	fmt.Println("1. Testing Health Check...")
	testHealthCheck(client, baseURL)

	// Test 2: User Registration (mimics Unity's AuthServiceClient)
	fmt.Println("\n2. Testing User Registration...")
	token := testRegistration(client, baseURL)

	// Test 3: User Login (mimics Unity's AuthServiceClient)
	fmt.Println("\n3. Testing User Login...")
	if token == "" {
		token = testLogin(client, baseURL)
	}

	// Test 4: Game Operations with Authentication
	fmt.Println("\n4. Testing Authenticated Game Operations...")
	if token != "" {
		testGameOperations(client, baseURL, token)
	} else {
		fmt.Println("❌ Skipping game operations - no auth token available")
	}

	fmt.Println("\n🎉 Unity Client Communication Test Complete!")
}

func testHealthCheck(client *http.Client, baseURL string) {
	resp, err := client.Get(baseURL + "/health")
	if err != nil {
		fmt.Printf("❌ Health check failed: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var healthResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&healthResp)
		fmt.Printf("✅ Health check passed: %s\n", healthResp["status"])
	} else {
		fmt.Printf("❌ Health check failed with status: %d\n", resp.StatusCode)
	}
}

func testRegistration(client *http.Client, baseURL string) string {
	regData := map[string]string{
		"username": "unity_test_user",
		"nickname": "Unity Test Player",
		"email":    "unity@test.com",
		"password": "TestPass123!",
	}

	jsonData, _ := json.Marshal(regData)
	resp, err := client.Post(baseURL+"/auth/v1/register", "application/json", bytes.NewBuffer(jsonData))

	if err != nil {
		fmt.Printf("❌ Registration failed: %v\n", err)
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var authResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&authResp)

		token := authResp["access_token"].(string)
		user := authResp["user"].(map[string]interface{})

		fmt.Printf("✅ Registration successful: %s (tokens: %.0f)\n",
			user["nickname"], user["tokens"])
		return token
	} else {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("❌ Registration failed: %d - %s\n", resp.StatusCode, body)
		return ""
	}
}

func testLogin(client *http.Client, baseURL string) string {
	loginData := map[string]string{
		"username": "unity_test_user",
		"password": "TestPass123!",
	}

	jsonData, _ := json.Marshal(loginData)
	resp, err := client.Post(baseURL+"/auth/v1/login", "application/json", bytes.NewBuffer(jsonData))

	if err != nil {
		fmt.Printf("❌ Login failed: %v\n", err)
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var authResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&authResp)

		token := authResp["access_token"].(string)
		user := authResp["user"].(map[string]interface{})

		fmt.Printf("✅ Login successful: %s (tokens: %.0f)\n",
			user["nickname"], user["tokens"])
		return token
	} else {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("❌ Login failed: %d - %s\n", resp.StatusCode, body)
		return ""
	}
}

func testGameOperations(client *http.Client, baseURL string, token string) {
	// Test joining a table
	fmt.Println("   a) Testing Table Join...")

	joinData := map[string]interface{}{
		"user_id":  "unity_test_user",
		"table_id": "test_poker_table",
		"buy_in":   1000,
	}

	jsonData, _ := json.Marshal(joinData)
	req, _ := http.NewRequest("POST", baseURL+"/game/v1/join", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("❌ Table join failed: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var joinResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&joinResp)

		if joinResp["success"].(bool) {
			gameState := joinResp["game_state"].(map[string]interface{})
			players := gameState["players"].([]interface{})

			fmt.Printf("✅ Table join successful: %s (players: %d)\n",
				gameState["table_id"], len(players))

			// Test getting game state
			fmt.Println("   b) Testing Game State Retrieval...")
			testGameState(client, baseURL, token)
		} else {
			fmt.Printf("❌ Table join failed: %s\n", joinResp["message"])
		}
	} else {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("❌ Table join failed: %d - %s\n", resp.StatusCode, body)
	}
}

func testGameState(client *http.Client, baseURL string, token string) {
	stateData := map[string]string{
		"table_id": "test_poker_table",
		"user_id":  "unity_test_user",
	}

	jsonData, _ := json.Marshal(stateData)
	req, _ := http.NewRequest("POST", baseURL+"/game/v1/state", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("❌ Game state retrieval failed: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var stateResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&stateResp)

		gameState := stateResp["game_state"].(map[string]interface{})
		communityCards := gameState["community_cards"].([]interface{})
		pot := gameState["pot"].(float64)

		fmt.Printf("✅ Game state retrieved: pot=%d, community_cards=%d\n",
			int(pot), len(communityCards))

		// Display some game details
		fmt.Printf("   Phase: %d, Current Bet: %d\n",
			int(gameState["phase"].(float64)),
			int(gameState["current_bet"].(float64)))

		players := gameState["players"].([]interface{})
		if len(players) > 0 {
			player := players[0].(map[string]interface{})
			hand := player["hand"].([]interface{})
			fmt.Printf("   Player hand: %d cards\n", len(hand))
		}
	} else {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("❌ Game state retrieval failed: %d - %s\n", resp.StatusCode, body)
	}
}
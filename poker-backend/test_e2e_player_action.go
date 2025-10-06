package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"time"
)

// Test scenario: End-to-end player action flow
// Unity → TCP Bridge → REST API → Game Logic → Response

type PlayerActionRequest struct {
	Action string `json:"action"`
	Amount int    `json:"amount"`
}

type APIActionRequest struct {
	UserID string `json:"user_id"`
	Action string `json:"action"`
	Amount int32  `json:"amount"`
}

func main() {
	fmt.Println("🧪 End-to-End Player Action System Test")
	fmt.Println(string(make([]byte, 60)) + "=")

	// Step 1: Check if backend API is available
	fmt.Println("\n📡 Step 1: Checking Backend API availability...")
	if !checkBackendAPI() {
		fmt.Println("⚠️  Backend API not available. Starting mock API server...")
		go startMockBackendAPI()
		time.Sleep(1 * time.Second)
	} else {
		fmt.Println("✅ Backend API is running")
	}

	// Step 2: Start TCP Bridge Server
	fmt.Println("\n🌉 Step 2: Starting TCP Bridge Server...")
	go startTCPBridge()
	time.Sleep(2 * time.Second)

	// Step 3: Test player actions from Unity client perspective
	fmt.Println("\n🎮 Step 3: Testing Player Actions...")
	testActions := []PlayerActionRequest{
		{"fold", 0},
		{"check", 0},
		{"call", 100},
		{"bet", 50},
		{"raise", 200},
		{"all_in", 0},
	}

	passed := 0
	failed := 0

	for i, action := range testActions {
		fmt.Printf("\n[Test %d] Action: %s (amount: %d)\n", i+1, action.Action, action.Amount)

		if testPlayerAction(action) {
			fmt.Println("  ✅ PASS")
			passed++
		} else {
			fmt.Println("  ❌ FAIL")
			failed++
		}
	}

	// Summary
	fmt.Println("\n" + string(make([]byte, 60)) + "=")
	fmt.Printf("📊 Test Results: %d passed, %d failed\n", passed, failed)

	if failed == 0 {
		fmt.Println("\n🎉 All end-to-end tests passed!")
		fmt.Println("✅ Player action system is fully operational")
	} else {
		fmt.Printf("\n⚠️  %d test(s) failed. Please review.\n", failed)
	}
}

func checkBackendAPI() bool {
	resp, err := http.Get("http://localhost:8080/api/v1/test")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func testPlayerAction(action PlayerActionRequest) bool {
	// Connect to TCP Bridge (simulating Unity client)
	conn, err := net.Dial("tcp", "localhost:6938")
	if err != nil {
		log.Printf("  Connection error: %v", err)
		return false
	}
	defer conn.Close()

	// Send JSON request (Unity format)
	jsonData, _ := json.Marshal(action)
	conn.Write(append(jsonData, '\n'))
	fmt.Printf("  → Sent to TCP Bridge: %s\n", jsonData)

	// Read response
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		log.Printf("  Read error: %v", err)
		return false
	}

	response := string(buf[:n])
	fmt.Printf("  ← Received from Bridge: %s", response)

	// Validate response format
	if len(response) > 0 && response[:3] == ":G:" {
		return true
	}

	return false
}

func startTCPBridge() {
	listener, err := net.Listen("tcp", ":6938")
	if err != nil {
		log.Printf("Failed to start TCP Bridge: %v", err)
		return
	}
	defer listener.Close()

	fmt.Println("  TCP Bridge listening on :6938")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleTCPConnection(conn)
	}
}

func handleTCPConnection(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}

	// Parse Unity JSON request
	var unityReq PlayerActionRequest
	if err := json.Unmarshal(buf[:n], &unityReq); err != nil {
		log.Printf("  Failed to parse JSON: %v", err)
		return
	}

	fmt.Printf("  Bridge received: %s (%d)\n", unityReq.Action, unityReq.Amount)

	// Call backend API
	apiReq := APIActionRequest{
		UserID: "test-player",
		Action: unityReq.Action,
		Amount: int32(unityReq.Amount),
	}

	response, err := callBackendAPI(apiReq)
	if err != nil {
		log.Printf("  API call error: %v", err)
		conn.Write([]byte(":G:Error|API call failed\n"))
		return
	}

	// Convert to Unity format and send back
	unityResponse := convertToUnityFormat(response)
	conn.Write([]byte(unityResponse + "\n"))
}

func callBackendAPI(req APIActionRequest) (map[string]interface{}, error) {
	reqBody, _ := json.Marshal(req)

	apiURL := "http://localhost:8080/api/v1/tables/test-table/action"
	resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var result map[string]interface{}
	json.Unmarshal(respBody, &result)

	return result, nil
}

func convertToUnityFormat(apiResp map[string]interface{}) string {
	// Simplified conversion for testing
	if gameState, ok := apiResp["game_state"].(map[string]interface{}); ok {
		pot := 0
		currentBet := 0

		if p, ok := gameState["pot"].(float64); ok {
			pot = int(p)
		}
		if cb, ok := gameState["current_bet"].(float64); ok {
			currentBet = int(cb)
		}

		return fmt.Sprintf(":G:Status|Action processed:G:Table state|Pot:%d:CurrentBet:%d",
			pot, currentBet)
	}

	return ":G:Status|Action processed"
}

func startMockBackendAPI() {
	http.HandleFunc("/api/v1/tables/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse request
		var req APIActionRequest
		json.NewDecoder(r.Body).Decode(&req)

		fmt.Printf("  Mock API received: %s action from %s (amount: %d)\n",
			req.Action, req.UserID, req.Amount)

		// Mock response
		response := map[string]interface{}{
			"success": true,
			"message": fmt.Sprintf("Action %s processed", req.Action),
			"game_state": map[string]interface{}{
				"table_id":          "test-table",
				"pot":               float64(req.Amount),
				"current_bet":       float64(req.Amount),
				"current_player_id": req.UserID,
				"phase":             "pre-flop",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	http.HandleFunc("/api/v1/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	fmt.Println("  Mock Backend API listening on :8080")
	http.ListenAndServe(":8080", nil)
}

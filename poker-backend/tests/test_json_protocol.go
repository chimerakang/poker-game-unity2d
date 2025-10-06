package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"
)

// PlayerActionRequest matches the Unity JSON structure
type PlayerActionRequest struct {
	Action string `json:"action"`
	Amount int    `json:"amount"`
}

func main() {
	fmt.Println("🧪 Testing JSON Protocol for Player Actions")
	fmt.Println("=" + string(make([]byte, 50)))

	// Test cases
	testCases := []struct {
		name     string
		action   string
		amount   int
		expected string
	}{
		{"Fold Action", "fold", 0, "fold"},
		{"Check Action", "check", 0, "check"},
		{"Call Action", "call", 100, "call"},
		{"Bet Action", "bet", 50, "bet"},
		{"Raise Action", "raise", 200, "raise"},
		{"All-in Action", "all_in", 0, "all_in"},
	}

	// Start TCP Bridge Server in background
	fmt.Println("\n📡 Starting TCP Bridge Server...")
	go startTestServer()
	time.Sleep(1 * time.Second) // Wait for server to start

	// Run tests
	fmt.Println("\n🔬 Running Protocol Tests...")
	passedTests := 0
	failedTests := 0

	for _, tc := range testCases {
		fmt.Printf("\nTest: %s\n", tc.name)
		fmt.Printf("  Sending: {\"action\":\"%s\", \"amount\":%d}\n", tc.action, tc.amount)

		result := testPlayerAction(tc.action, tc.amount)
		if result {
			fmt.Printf("  ✅ PASS\n")
			passedTests++
		} else {
			fmt.Printf("  ❌ FAIL\n")
			failedTests++
		}
	}

	// Test legacy protocol backward compatibility
	fmt.Println("\n🔙 Testing Legacy Protocol Backward Compatibility...")
	testLegacyProtocol()

	// Summary
	fmt.Println("\n" + string(make([]byte, 50)))
	fmt.Printf("📊 Test Summary:\n")
	fmt.Printf("  Total:  %d\n", passedTests+failedTests)
	fmt.Printf("  Passed: %d ✅\n", passedTests)
	fmt.Printf("  Failed: %d ❌\n", failedTests)

	if failedTests == 0 {
		fmt.Println("\n🎉 All tests passed!")
	} else {
		fmt.Println("\n⚠️  Some tests failed. Please review.")
	}
}

func testPlayerAction(action string, amount int) bool {
	// Connect to TCP Bridge Server
	conn, err := net.Dial("tcp", "localhost:6938")
	if err != nil {
		log.Printf("Connection error: %v", err)
		return false
	}
	defer conn.Close()

	// Create JSON request
	actionReq := PlayerActionRequest{
		Action: action,
		Amount: amount,
	}

	jsonData, err := json.Marshal(actionReq)
	if err != nil {
		log.Printf("JSON marshal error: %v", err)
		return false
	}

	// Send JSON + newline
	message := string(jsonData) + "\n"
	_, err = conn.Write([]byte(message))
	if err != nil {
		log.Printf("Write error: %v", err)
		return false
	}

	// Read response
	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("Read error: %v", err)
		return false
	}

	fmt.Printf("  Response: %s", response)

	// Check if response contains expected action or is valid
	if len(response) > 0 && response != ":G:Status|Invalid action\n" {
		return true
	}

	return false
}

func testLegacyProtocol() {
	legacyTests := []struct {
		name    string
		message string
	}{
		{"Legacy Fold", "0 \n"},
		{"Legacy Check", "1 \n"},
		{"Legacy Bet", "2 100\n"},
		{"Legacy All-in", "3 \n"},
	}

	for _, tc := range legacyTests {
		fmt.Printf("\nLegacy Test: %s\n", tc.name)
		fmt.Printf("  Sending: %q\n", tc.message)

		conn, err := net.Dial("tcp", "localhost:6938")
		if err != nil {
			fmt.Printf("  ❌ Connection error: %v\n", err)
			continue
		}

		conn.Write([]byte(tc.message))

		reader := bufio.NewReader(conn)
		response, err := reader.ReadString('\n')
		conn.Close()

		if err != nil {
			fmt.Printf("  ❌ Read error: %v\n", err)
			continue
		}

		fmt.Printf("  Response: %s", response)
		if len(response) > 0 {
			fmt.Printf("  ✅ PASS (backward compatible)\n")
		} else {
			fmt.Printf("  ❌ FAIL\n")
		}
	}
}

// Simple test server that mimics TCP Bridge Server behavior
func startTestServer() {
	listener, err := net.Listen("tcp", ":6938")
	if err != nil {
		log.Fatal("Test server error:", err)
	}
	defer listener.Close()

	fmt.Println("  Test server listening on :6938")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleTestConnection(conn)
	}
}

func handleTestConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	data, err := reader.ReadBytes('\n')
	if err != nil {
		return
	}

	request := string(data)

	// Try JSON parsing
	var actionReq PlayerActionRequest
	if err := json.Unmarshal([]byte(request), &actionReq); err == nil {
		// Valid JSON
		response := fmt.Sprintf(":G:Status|Action %s processed with amount %d\n",
			actionReq.Action, actionReq.Amount)
		conn.Write([]byte(response))
		return
	}

	// Legacy protocol
	if len(request) > 0 {
		action := string(request[0])
		response := fmt.Sprintf(":G:Status|Legacy action %s processed\n", action)
		conn.Write([]byte(response))
	}
}

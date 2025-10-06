package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

type PlayerActionRequest struct {
	Action string `json:"action"`
	Amount int    `json:"amount"`
}

func main() {
	fmt.Println("🧪 Testing Actual TCP Bridge Server")
	fmt.Println("📝 Please start the TCP Bridge Server first:")
	fmt.Println("   go run tcp_bridge_server.go")
	fmt.Println("\nWaiting 3 seconds for connection...")
	time.Sleep(3 * time.Second)

	// Test JSON protocol
	testCases := []PlayerActionRequest{
		{"fold", 0},
		{"check", 0},
		{"call", 100},
		{"bet", 50},
		{"raise", 200},
		{"all_in", 0},
	}

	for i, tc := range testCases {
		fmt.Printf("\n[Test %d] Action: %s, Amount: %d\n", i+1, tc.Action, tc.Amount)

		conn, err := net.Dial("tcp", "localhost:6938")
		if err != nil {
			fmt.Printf("❌ Connection failed: %v\n", err)
			fmt.Println("\n⚠️  Please ensure TCP Bridge Server is running on port 6938")
			return
		}

		jsonData, _ := json.Marshal(tc)
		conn.Write(append(jsonData, '\n'))

		reader := bufio.NewReader(conn)
		response, err := reader.ReadString('\n')
		conn.Close()

		if err != nil {
			fmt.Printf("❌ Read error: %v\n", err)
		} else {
			fmt.Printf("✅ Response: %s", response)
		}
	}

	fmt.Println("\n✅ All tests completed!")
}

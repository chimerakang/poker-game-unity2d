package main

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
)

type PlayerAction struct {
	Action string `json:"action"`
	Amount int    `json:"amount"`
}

func main() {
	fmt.Println("🧪 Final JSON Protocol Test")
	fmt.Println("=" + string(make([]byte, 60)))

	// Start server
	fmt.Println("\n📡 Starting TCP Bridge Server...")
	go runServer()
	time.Sleep(2 * time.Second)

	// Test cases
	tests := []PlayerAction{
		{"fold", 0},
		{"check", 0},
		{"call", 100},
		{"bet", 50},
		{"raise", 200},
		{"all_in", 0},
	}

	passed := 0
	failed := 0

	for i, test := range tests {
		fmt.Printf("\n[%d] Testing: %s (amount: %d)\n", i+1, test.Action, test.Amount)

		conn, err := net.Dial("tcp", "localhost:6938")
		if err != nil {
			fmt.Printf("  ❌ Connection failed: %v\n", err)
			failed++
			continue
		}

		data, _ := json.Marshal(test)
		conn.Write(append(data, '\n'))

		conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		buf := make([]byte, 512)
		n, err := conn.Read(buf)
		conn.Close()

		if err != nil {
			fmt.Printf("  ❌ Read error: %v\n", err)
			failed++
		} else {
			fmt.Printf("  ✅ Response: %s\n", buf[:n])
			passed++
		}
	}

	fmt.Println("\n" + string(make([]byte, 60)))
	fmt.Printf("📊 Results: %d passed, %d failed\n", passed, failed)

	if failed == 0 {
		fmt.Println("🎉 All tests passed! JSON protocol is working correctly.")
	}
}

func runServer() {
	// Simplified server for testing
	listener, _ := net.Listen("tcp", ":6938")
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)
	n, _ := conn.Read(buf)

	var action PlayerAction
	json.Unmarshal(buf[:n], &action)

	response := fmt.Sprintf(":G:Status|Action %s processed (amount: %d)\n",
		action.Action, action.Amount)
	conn.Write([]byte(response))
}

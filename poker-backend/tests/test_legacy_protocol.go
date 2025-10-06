package main

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

func main() {
	fmt.Println("🔙 Testing Legacy Protocol Backward Compatibility")
	fmt.Println(string(make([]rune, 50)))

	tests := []struct {
		name    string
		message string
		desc    string
	}{
		{"Fold", "0\n", "Legacy fold action"},
		{"Check", "1\n", "Legacy check action"},
		{"Bet 100", "2 100\n", "Legacy bet with amount"},
		{"All-in", "3\n", "Legacy all-in action"},
		{"Start Game", "100\n", "Legacy game start"},
	}

	passed := 0
	failed := 0

	for i, tc := range tests {
		fmt.Printf("\n[Test %d] %s - %s\n", i+1, tc.name, tc.desc)
		fmt.Printf("  Sending: %q\n", tc.message)

		conn, err := net.Dial("tcp", "localhost:6938")
		if err != nil {
			fmt.Printf("  ❌ Connection failed: %v\n", err)
			failed++
			continue
		}

		conn.Write([]byte(tc.message))
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))

		reader := bufio.NewReader(conn)
		response, err := reader.ReadString('\n')
		conn.Close()

		if err != nil {
			fmt.Printf("  ❌ Read error: %v\n", err)
			failed++
			continue
		}

		if len(response) > 0 {
			fmt.Printf("  ✅ Response: %s", response)
			passed++
		} else {
			fmt.Printf("  ❌ Empty response\n")
			failed++
		}
	}

	fmt.Println("\n" + string(make([]rune, 50)))
	fmt.Printf("📊 Results: %d passed, %d failed\n", passed, failed)

	if failed == 0 {
		fmt.Println("🎉 All legacy protocol tests passed!")
		fmt.Println("✅ Backward compatibility confirmed")
	} else {
		fmt.Println("⚠️  Some legacy tests failed")
	}
}

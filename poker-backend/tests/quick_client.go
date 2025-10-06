package main

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
)

type Action struct {
	Action string `json:"action"`
	Amount int    `json:"amount"`
}

func main() {
	conn, err := net.Dial("tcp", "localhost:6938")
	if err != nil {
		fmt.Println("❌ Connection failed:", err)
		return
	}
	defer conn.Close()

	action := Action{Action: "fold", Amount: 0}
	data, _ := json.Marshal(action)

	fmt.Printf("Sending: %s\n", data)
	conn.Write(append(data, '\n'))

	// Set read timeout
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		fmt.Println("❌ Read error:", err)
		return
	}

	fmt.Printf("✅ Received (%d bytes): %s\n", n, buf[:n])
}

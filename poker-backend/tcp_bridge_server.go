package main

import (
	"bufio"
	"bytes"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
)

// TCP Bridge Server - 將Unity的TCP協議轉換為HTTP API調用
type TCPBridge struct {
	httpBaseURL string
	publicKey   *rsa.PublicKey
}

// Unity期望的RSA公鑰格式
const testPublicKey = `
<RSAKeyValue>
<Modulus>test_modulus_for_demo</Modulus>
<Exponent>AQAB</Exponent>
</RSAKeyValue>`

func main() {
	fmt.Println("🌉 Starting TCP Bridge Server for Unity-Backend Communication")

	bridge := &TCPBridge{
		httpBaseURL: "http://localhost:9999", // 使用Unity測試API
	}

	// 啟動菜單服務 (端口 6937)
	go bridge.startMenuServer()

	// 啟動遊戲服務 (端口 6938)
	bridge.startGameServer()
}

func (b *TCPBridge) startMenuServer() {
	listener, err := net.Listen("tcp", ":6937")
	if err != nil {
		log.Fatal("Failed to start menu server:", err)
	}
	defer listener.Close()

	fmt.Println("🍽️  Menu TCP Server listening on :6937")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting menu connection:", err)
			continue
		}
		go b.handleMenuConnection(conn)
	}
}

func (b *TCPBridge) startGameServer() {
	listener, err := net.Listen("tcp", ":6938")
	if err != nil {
		log.Fatal("Failed to start game server:", err)
	}
	defer listener.Close()

	fmt.Println("🎮 Game TCP Server listening on :6938")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting game connection:", err)
			continue
		}
		go b.handleGameConnection(conn)
	}
}

func (b *TCPBridge) handleMenuConnection(conn net.Conn) {
	defer conn.Close()

	// 首先發送RSA公鑰 (Unity期望的格式)
	conn.Write([]byte(testPublicKey + " "))

	reader := bufio.NewReader(conn)

	for {
		// 讀取Unity的請求
		data, err := reader.ReadBytes('\n')
		if err != nil {
			if err != io.EOF {
				log.Println("Error reading menu data:", err)
			}
			break
		}

		// 處理登入請求
		if len(data) > 0 {
			response := b.handleMenuRequest(string(data))
			conn.Write([]byte(response))
		}
	}
}

func (b *TCPBridge) handleGameConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		// 讀取Unity的遊戲請求
		data, err := reader.ReadBytes('\n')
		if err != nil {
			if err != io.EOF {
				log.Println("Error reading game data:", err)
			}
			break
		}

		if len(data) > 0 {
			response := b.handleGameRequest(string(data))
			conn.Write([]byte(response))
		}
	}
}

func (b *TCPBridge) handleMenuRequest(request string) string {
	// 模擬解密過程 (Unity會加密發送用戶名和密碼)
	// 在實際實現中，這裡需要RSA解密
	parts := strings.Fields(strings.TrimSpace(request))
	if len(parts) < 2 {
		return "##&&@@0000" // 服務器錯誤
	}

	// 假設解密後的格式是 "username password"
	username := "testplayer1" // 模擬解密結果
	password := "password123"

	// 調用HTTP API進行登入
	loginReq := map[string]string{
		"username": username,
		"password": password,
	}

	reqBody, _ := json.Marshal(loginReq)
	resp, err := http.Post(b.httpBaseURL+"/auth/v1/login", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "##&&@@0000" // 服務器錯誤
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "##&&@@0001" // 登入失敗
	}

	var loginResp struct {
		AccessToken string `json:"access_token"`
		User struct {
			ID       string `json:"id"`
			Username string `json:"username"`
			Tokens   int    `json:"tokens"`
			XP       int    `json:"xp"`
		} `json:"user"`
	}

	json.NewDecoder(resp.Body).Decode(&loginResp)

	// 返回Unity期望的格式: "token xp coins nickname"
	return fmt.Sprintf("%s %d %d %s",
		loginResp.AccessToken,
		loginResp.User.XP,
		loginResp.User.Tokens,
		loginResp.User.Username)
}

func (b *TCPBridge) handleGameRequest(request string) string {
	request = strings.TrimSpace(request)

	// Unity遊戲請求格式: "action_code [parameters]"
	if request == "100" { // 下一手遊戲
		return ":G:Status|Game started:G:Round|0"
	}

	// 玩家動作 (1=check, 2=bet, 3=all_in, 0=fold)
	if len(request) > 0 {
		action := request[0:1]
		switch action {
		case "0": // Fold
			return b.processPlayerAction("fold", 0)
		case "1": // Check
			return b.processPlayerAction("check", 0)
		case "2": // Bet/Raise
			amount := b.parseAmount(request)
			return b.processPlayerAction("raise", amount)
		case "3": // All-in
			return b.processPlayerAction("all_in", 0)
		}
	}

	return ":G:Status|Action processed"
}

func (b *TCPBridge) parseAmount(request string) int {
	parts := strings.Fields(request)
	if len(parts) > 1 {
		amount, err := strconv.Atoi(parts[1])
		if err == nil {
			return amount
		}
	}
	return 50 // 默認下注金額
}

func (b *TCPBridge) processPlayerAction(action string, amount int) string {
	// 這裡應該調用遊戲API處理玩家動作
	// 目前返回模擬的遊戲狀態

	// Unity期望的格式: ":G:類型|內容"
	response := fmt.Sprintf(":G:Which player turn|testplayer1:G:Table state|Name:TestTable:Cards:AH,KD,QS:TokensInGame:%d:CurrentBid:%d",
		amount, amount)

	return response
}
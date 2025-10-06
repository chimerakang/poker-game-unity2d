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
			// Ensure response ends with newline for client parsing
			if len(response) > 0 && response[len(response)-1] != '\n' {
				response += "\n"
			}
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

// PlayerActionRequest represents the JSON structure from Unity
type PlayerActionRequest struct {
	Action string `json:"action"` // "fold", "check", "call", "raise", "bet", "all_in"
	Amount int    `json:"amount"` // Bet amount (0 for fold/check/all_in)
}

func (b *TCPBridge) handleGameRequest(request string) string {
	request = strings.TrimSpace(request)

	// Handle legacy "100" start game request
	if request == "100" {
		return ":G:Status|Game started:G:Round|0"
	}

	// Try to parse as JSON (new protocol)
	var actionReq PlayerActionRequest
	if err := json.Unmarshal([]byte(request), &actionReq); err == nil {
		// Successfully parsed JSON
		log.Printf("Received JSON action: %s, amount: %d", actionReq.Action, actionReq.Amount)
		return b.processPlayerAction(actionReq.Action, actionReq.Amount)
	}

	// Fallback: Legacy numeric protocol support (backward compatibility)
	// This can be removed once all clients are updated
	if len(request) > 0 {
		action := request[0:1]
		switch action {
		case "0": // Fold
			log.Println("Legacy protocol: Fold")
			return b.processPlayerAction("fold", 0)
		case "1": // Check
			log.Println("Legacy protocol: Check")
			return b.processPlayerAction("check", 0)
		case "2": // Bet/Raise
			amount := b.parseAmountLegacy(request)
			log.Printf("Legacy protocol: Bet/Raise %d", amount)
			return b.processPlayerAction("bet", amount)
		case "3": // All-in
			log.Println("Legacy protocol: All-in")
			return b.processPlayerAction("all_in", 0)
		}
	}

	return ":G:Status|Invalid action"
}

// Legacy method for backward compatibility
func (b *TCPBridge) parseAmountLegacy(request string) int {
	parts := strings.Fields(request)
	if len(parts) > 1 {
		amount, err := strconv.Atoi(parts[1])
		if err == nil {
			return amount
		}
	}
	return 50 // Default amount
}

func (b *TCPBridge) processPlayerAction(action string, amount int) string {
	// Validate action type
	validActions := map[string]bool{
		"fold": true, "check": true, "call": true,
		"raise": true, "bet": true, "all_in": true,
	}

	if !validActions[action] {
		log.Printf("Invalid action: %s", action)
		return ":G:Error|Invalid action type"
	}

	log.Printf("Processing action: %s, amount: %d", action, amount)

	// Call backend REST API
	response, err := b.callPlayerActionAPI(action, amount)
	if err != nil {
		log.Printf("API call failed: %v", err)
		return ":G:Error|Failed to process action"
	}

	return response
}

// callPlayerActionAPI calls the backend REST API to process player action
func (b *TCPBridge) callPlayerActionAPI(action string, amount int) (string, error) {
	// TODO: Get actual table_id and user_id from session/context
	tableID := "default-table"
	userID := "player1"

	// Prepare request body
	requestBody := map[string]interface{}{
		"user_id": userID,
		"action":  action,
		"amount":  int32(amount),
	}

	reqBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Call backend API
	apiURL := fmt.Sprintf("%s/api/v1/tables/%s/action", b.httpBaseURL, tableID)
	resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to call API: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("API returned non-OK status: %d, body: %s", resp.StatusCode, respBody)
		return "", fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	// Parse backend response and convert to Unity format
	var apiResponse map[string]interface{}
	if err := json.Unmarshal(respBody, &apiResponse); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert backend response to Unity protocol format
	unityResponse := b.convertToUnityFormat(apiResponse)
	return unityResponse, nil
}

// convertToUnityFormat converts backend API response to Unity protocol format
func (b *TCPBridge) convertToUnityFormat(apiResponse map[string]interface{}) string {
	// Extract game state from API response
	gameState, ok := apiResponse["game_state"].(map[string]interface{})
	if !ok {
		return ":G:Error|Invalid response format"
	}

	// Build Unity protocol response: ":G:Type|Content:G:Type|Content..."
	var response strings.Builder

	// Current player turn
	if currentPlayerID, ok := gameState["current_player_id"].(string); ok {
		response.WriteString(fmt.Sprintf(":G:Which player turn|%s", currentPlayerID))
	}

	// Table state
	tableName := gameState["table_id"].(string)
	pot := int32(gameState["pot"].(float64))
	currentBet := int32(gameState["current_bet"].(float64))

	response.WriteString(fmt.Sprintf(":G:Table state|Name:%s:TokensInGame:%d:CurrentBid:%d",
		tableName, pot, currentBet))

	// Community cards
	if cards, ok := gameState["community_cards"].([]interface{}); ok && len(cards) > 0 {
		cardStr := b.formatCards(cards)
		response.WriteString(fmt.Sprintf(":G:Cards|%s", cardStr))
	}

	// Game phase
	if phase, ok := gameState["phase"].(string); ok {
		response.WriteString(fmt.Sprintf(":G:Round|%s", phase))
	}

	return response.String()
}

// formatCards converts card array to Unity format (e.g., "AH,KD,QS")
func (b *TCPBridge) formatCards(cards []interface{}) string {
	var cardStrs []string
	for _, card := range cards {
		cardMap := card.(map[string]interface{})
		suit := cardMap["suit"].(string)
		value := cardMap["value"].(string)
		cardStrs = append(cardStrs, value+suit)
	}
	return strings.Join(cardStrs, ",")
}
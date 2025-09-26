package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

// Test DTOs that match Unity's expectations
type TestLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TestAuthResponse struct {
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	ExpiresIn    int64   `json:"expires_in"`
	User         TestUser `json:"user"`
}

type TestUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Tokens   int    `json:"tokens"`
	XP       int    `json:"xp"`
	IsActive bool   `json:"is_active"`
}

type TestRegisterRequest struct {
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type TestGameState struct {
	TableID         string        `json:"table_id"`
	Players         []TestPlayer  `json:"players"`
	CommunityCards  []TestCard    `json:"community_cards"`
	Pot             int           `json:"pot"`
	CurrentBet      int           `json:"current_bet"`
	CurrentPlayerID string        `json:"current_player_id"`
	Phase           int           `json:"phase"`
	IsGameActive    bool          `json:"is_game_active"`
}

type TestPlayer struct {
	UserID      string     `json:"user_id"`
	Nickname    string     `json:"nickname"`
	Hand        []TestCard `json:"hand"`
	TokensCount int        `json:"tokens_count"`
	CurrentBet  int        `json:"current_bet"`
	SeatNumber  int        `json:"seat_number"`
	IsActive    bool       `json:"is_active"`
	HasFolded   bool       `json:"has_folded"`
	IsAllIn     bool       `json:"is_all_in"`
}

type TestCard struct {
	Suit  int `json:"suit"`  // 0=Club, 1=Diamond, 2=Heart, 3=Spade
	Value int `json:"value"` // 2-14 (Ace=14)
	ID    int `json:"id"`
}

type TestJoinTableRequest struct {
	UserID  string `json:"user_id"`
	TableID string `json:"table_id"`
	BuyIn   int    `json:"buy_in"`
}

type TestJoinTableResponse struct {
	Success   bool          `json:"success"`
	Message   string        `json:"message"`
	GameState TestGameState `json:"game_state"`
}

func main() {
	fmt.Println("🧪 Starting Unity Test API Gateway")

	router := mux.NewRouter()

	// Health endpoint
	router.HandleFunc("/health", healthHandler).Methods("GET")

	// Auth endpoints
	router.HandleFunc("/auth/v1/login", loginHandler).Methods("POST")
	router.HandleFunc("/auth/v1/register", registerHandler).Methods("POST")

	// Game endpoints
	router.HandleFunc("/game/v1/join", joinTableHandler).Methods("POST")
	router.HandleFunc("/game/v1/state", getGameStateHandler).Methods("POST")

	// CORS setup
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handler := c.Handler(router)

	server := &http.Server{
		Addr:    ":9999",
		Handler: handler,
	}

	fmt.Println("🌐 Unity Test API listening on :9999")
	log.Fatal(server.ListenAndServe())
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "healthy",
		"service":   "unity-test-gateway",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req TestLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Simulate authentication
	if req.Username == "" || req.Password == "" {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Return mock auth response
	response := TestAuthResponse{
		AccessToken:  "test_token_" + req.Username,
		RefreshToken: "test_refresh_" + req.Username,
		ExpiresIn:    3600,
		User: TestUser{
			ID:       "user_" + req.Username,
			Username: req.Username,
			Nickname: "Player " + req.Username,
			Email:    req.Username + "@test.com",
			Tokens:   1000,
			XP:       100,
			IsActive: true,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	fmt.Printf("✅ Login successful: %s\n", req.Username)
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	var req TestRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Simulate registration
	if req.Username == "" || req.Password == "" {
		http.Error(w, "Invalid registration data", http.StatusBadRequest)
		return
	}

	// Return mock auth response
	response := TestAuthResponse{
		AccessToken:  "test_token_" + req.Username,
		RefreshToken: "test_refresh_" + req.Username,
		ExpiresIn:    3600,
		User: TestUser{
			ID:       "user_" + req.Username,
			Username: req.Username,
			Nickname: req.Nickname,
			Email:    req.Email,
			Tokens:   1000,
			XP:       0,
			IsActive: true,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	fmt.Printf("✅ Registration successful: %s (%s)\n", req.Username, req.Nickname)
}

func joinTableHandler(w http.ResponseWriter, r *http.Request) {
	var req TestJoinTableRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Simulate joining a table
	gameState := TestGameState{
		TableID:         req.TableID,
		Players:         []TestPlayer{
			{
				UserID:      req.UserID,
				Nickname:    "Test Player",
				Hand:        []TestCard{
					{Suit: 2, Value: 14, ID: 1}, // Ace of Hearts
					{Suit: 3, Value: 13, ID: 2}, // King of Spades
				},
				TokensCount: req.BuyIn,
				CurrentBet:  0,
				SeatNumber:  1,
				IsActive:    true,
				HasFolded:   false,
				IsAllIn:     false,
			},
		},
		CommunityCards:  []TestCard{},
		Pot:             0,
		CurrentBet:      0,
		CurrentPlayerID: req.UserID,
		Phase:           1, // PRE_FLOP
		IsGameActive:    true,
	}

	response := TestJoinTableResponse{
		Success:   true,
		Message:   "Successfully joined table",
		GameState: gameState,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	fmt.Printf("✅ Player joined table: %s -> %s\n", req.UserID, req.TableID)
}

func getGameStateHandler(w http.ResponseWriter, r *http.Request) {
	// Return mock game state
	gameState := TestGameState{
		TableID:         "test_table",
		Players:         []TestPlayer{
			{
				UserID:      "test_user",
				Nickname:    "Test Player",
				Hand:        []TestCard{
					{Suit: 0, Value: 10, ID: 3}, // 10 of Clubs
					{Suit: 1, Value: 10, ID: 4}, // 10 of Diamonds
				},
				TokensCount: 950,
				CurrentBet:  50,
				SeatNumber:  1,
				IsActive:    true,
				HasFolded:   false,
				IsAllIn:     false,
			},
		},
		CommunityCards: []TestCard{
			{Suit: 2, Value: 10, ID: 5}, // 10 of Hearts
			{Suit: 3, Value: 11, ID: 6}, // Jack of Spades
			{Suit: 0, Value: 12, ID: 7}, // Queen of Clubs
		},
		Pot:             150,
		CurrentBet:      50,
		CurrentPlayerID: "test_user",
		Phase:           2, // FLOP
		IsGameActive:    true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"game_state": gameState,
	})
	fmt.Println("✅ Game state requested")
}
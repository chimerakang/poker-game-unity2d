package model

import (
	"time"

	gameModel "poker-backend/internal/game/model"
)

// TableStatus 桌子狀態
type TableStatus string

const (
	TableStatusWaiting  TableStatus = "waiting"
	TableStatusActive   TableStatus = "active"
	TableStatusInactive TableStatus = "inactive"
)

// TableInfo 桌子基本信息（持久化到數據庫）
type TableInfo struct {
	TableID      string      `json:"table_id" db:"table_id"`
	Name         string      `json:"name" db:"name"`
	MaxPlayers   int32       `json:"max_players" db:"max_players"`
	SmallBlind   int32       `json:"small_blind" db:"small_blind"`
	BigBlind     int32       `json:"big_blind" db:"big_blind"`
	Status       TableStatus `json:"status" db:"status"`
	CreatedBy    string      `json:"created_by" db:"created_by"`
	CurrentCount int32       `json:"current_count" db:"current_count"`
	CreatedAt    time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at" db:"updated_at"`
}

// CreateTableRequest 創建桌子請求
type CreateTableRequest struct {
	TableName   string `json:"table_name" validate:"required,min=1,max=50"`
	MaxPlayers  int32  `json:"max_players" validate:"required,min=2,max=10"`
	SmallBlind  int32  `json:"small_blind" validate:"required,min=1"`
	BigBlind    int32  `json:"big_blind" validate:"required,min=2"`
	CreatorID   string `json:"creator_id" validate:"required"`
}

// CreateTableResponse 創建桌子響應
type CreateTableResponse struct {
	TableID string `json:"table_id"`
	Message string `json:"message"`
}

// JoinTableRequest 加入桌子請求
type JoinTableRequest struct {
	TableID     string `json:"table_id" validate:"required"`
	UserID      string `json:"user_id" validate:"required"`
	Nickname    string `json:"nickname" validate:"required"`
	BuyInAmount int32  `json:"buy_in_amount" validate:"required,min=1"`
}

// JoinTableResponse 加入桌子響應
type JoinTableResponse struct {
	Success   bool       `json:"success"`
	SeatIndex int32      `json:"seat_index"`
	Message   string     `json:"message"`
	GameState *GameState `json:"game_state,omitempty"`
}

// LeaveTableRequest 離開桌子請求
type LeaveTableRequest struct {
	TableID string `json:"table_id" validate:"required"`
	UserID  string `json:"user_id" validate:"required"`
}

// LeaveTableResponse 離開桌子響應
type LeaveTableResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// GetTableRequest 獲取桌子信息請求
type GetTableRequest struct {
	TableID string `json:"table_id" validate:"required"`
	UserID  string `json:"user_id,omitempty"` // 用於權限檢查
}

// GetTableResponse 獲取桌子信息響應
type GetTableResponse struct {
	Table     *TableDetail `json:"table"`
	GameState *GameState   `json:"game_state"`
}

// TableDetail 桌子詳細信息
type TableDetail struct {
	TableID        string                `json:"table_id"`
	Name           string                `json:"name"`
	MaxPlayers     int32                 `json:"max_players"`
	CurrentPlayers int32                 `json:"current_players"`
	SmallBlind     int32                 `json:"small_blind"`
	BigBlind       int32                 `json:"big_blind"`
	Phase          gameModel.GamePhase   `json:"phase"`
	IsActive       bool                  `json:"is_active"`
	Players        []*PlayerInfo         `json:"players"`
}

// ListTablesRequest 列出桌子請求
type ListTablesRequest struct {
	MaxPlayers    int32 `json:"max_players,omitempty"`
	MinBlind      int32 `json:"min_blind,omitempty"`
	MaxBlind      int32 `json:"max_blind,omitempty"`
	OnlyAvailable bool  `json:"only_available,omitempty"`
	Page          int32 `json:"page,omitempty"`
	PageSize      int32 `json:"page_size,omitempty"`
}

// ListTablesResponse 列出桌子響應
type ListTablesResponse struct {
	Tables []*TableSummary `json:"tables"`
	Total  int32           `json:"total"`
}

// TableSummary 桌子摘要信息
type TableSummary struct {
	TableID        string `json:"table_id"`
	Name           string `json:"name"`
	MaxPlayers     int32  `json:"max_players"`
	CurrentPlayers int32  `json:"current_players"`
	SmallBlind     int32  `json:"small_blind"`
	BigBlind       int32  `json:"big_blind"`
	IsActive       bool   `json:"is_active"`
	CanJoin        bool   `json:"can_join"`
}

// PlayerActionRequest 玩家行動請求
type PlayerActionRequest struct {
	TableID string `json:"table_id" validate:"required"`
	UserID  string `json:"user_id" validate:"required"`
	Action  string `json:"action" validate:"required,oneof=fold check call raise bet all_in"`
	Amount  int32  `json:"amount,omitempty"`
}

// PlayerActionResponse 玩家行動響應
type PlayerActionResponse struct {
	Success   bool       `json:"success"`
	Message   string     `json:"message"`
	GameState *GameState `json:"game_state,omitempty"`
}

// GetGameStateRequest 獲取遊戲狀態請求
type GetGameStateRequest struct {
	TableID string `json:"table_id" validate:"required"`
	UserID  string `json:"user_id,omitempty"` // 用於權限檢查
}

// GetGameStateResponse 獲取遊戲狀態響應
type GetGameStateResponse struct {
	TableID   string     `json:"table_id"`
	GameState *GameState `json:"game_state"`
	Timestamp time.Time  `json:"timestamp"`
}

// GameState 遊戲狀態（API響應格式）
type GameState struct {
	TableID         string                `json:"table_id"`
	Players         []*PlayerInfo         `json:"players"`
	CommunityCards  []*Card               `json:"community_cards"`
	Pot             int32                 `json:"pot"`
	CurrentBet      int32                 `json:"current_bet"`
	CurrentPlayerID string                `json:"current_player_id"`
	Phase           gameModel.GamePhase   `json:"phase"`
	DealerPosition  int32                 `json:"dealer_position"`
	SmallBlindPos   int32                 `json:"small_blind_position"`
	BigBlindPos     int32                 `json:"big_blind_position"`
	IsGameActive    bool                  `json:"is_game_active"`
}

// PlayerInfo 玩家信息（API響應格式）
type PlayerInfo struct {
	UserID       string  `json:"user_id"`
	Nickname     string  `json:"nickname"`
	SeatIndex    int32   `json:"seat_index"`
	TokensCount  int32   `json:"tokens_count"`
	CurrentBet   int32   `json:"current_bet"`
	IsActive     bool    `json:"is_active"`
	HasFolded    bool    `json:"has_folded"`
	IsAllIn      bool    `json:"is_all_in"`
	IsDealer     bool    `json:"is_dealer"`
	IsSmallBlind bool    `json:"is_small_blind"`
	IsBigBlind   bool    `json:"is_big_blind"`
	LastAction   string  `json:"last_action"`
	Hand         []*Card `json:"hand,omitempty"` // 可能根據權限過濾
}

// Card 卡牌信息（API響應格式）
type Card struct {
	Suit  CardSuit  `json:"suit"`
	Value CardValue `json:"value"`
	ID    int32     `json:"id"`
}

// CardSuit 花色
type CardSuit string

const (
	CardSuitClub    CardSuit = "club"
	CardSuitDiamond CardSuit = "diamond"
	CardSuitHeart   CardSuit = "heart"
	CardSuitSpade   CardSuit = "spade"
)

// CardValue 點數
type CardValue int32

const (
	CardValueTwo   CardValue = 2
	CardValueThree CardValue = 3
	CardValueFour  CardValue = 4
	CardValueFive  CardValue = 5
	CardValueSix   CardValue = 6
	CardValueSeven CardValue = 7
	CardValueEight CardValue = 8
	CardValueNine  CardValue = 9
	CardValueTen   CardValue = 10
	CardValueJack  CardValue = 11
	CardValueQueen CardValue = 12
	CardValueKing  CardValue = 13
	CardValueAce   CardValue = 14
)

// GameEvent 遊戲事件（用於實時推送）
type GameEvent struct {
	Type      GameEventType `json:"type"`
	TableID   string        `json:"table_id"`
	PlayerID  string        `json:"player_id,omitempty"`
	Data      interface{}   `json:"data"`
	Timestamp time.Time     `json:"timestamp"`
}

// GameEventType 遊戲事件類型
type GameEventType string

const (
	EventPlayerJoined    GameEventType = "player_joined"
	EventPlayerLeft      GameEventType = "player_left"
	EventPlayerAction    GameEventType = "player_action"
	EventGameStarted     GameEventType = "game_started"
	EventGameEnded       GameEventType = "game_ended"
	EventPhaseChanged    GameEventType = "phase_changed"
	EventCardsDealt      GameEventType = "cards_dealt"
	EventCommunityCards  GameEventType = "community_cards"
	EventWinnerAnnounced GameEventType = "winner_announced"
)

// WebSocketMessage WebSocket消息格式
type WebSocketMessage struct {
	Type    string      `json:"type"`
	TableID string      `json:"table_id,omitempty"`
	Data    interface{} `json:"data"`
}

// ErrorResponse 錯誤響應
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// SuccessResponse 成功響應
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
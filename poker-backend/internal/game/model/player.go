package model

import (
	"time"
)

// PlayerAction 玩家動作類型
type PlayerAction string

const (
	ActionFold  PlayerAction = "fold"
	ActionCheck PlayerAction = "check"
	ActionCall  PlayerAction = "call"
	ActionRaise PlayerAction = "raise"
	ActionBet   PlayerAction = "bet"
	ActionAllIn PlayerAction = "all_in"
)

// PlayerStatus 玩家狀態
type PlayerStatus string

const (
	StatusWaiting PlayerStatus = "waiting"    // 等待
	StatusActive  PlayerStatus = "active"     // 活躍
	StatusFolded  PlayerStatus = "folded"     // 棄牌
	StatusAllIn   PlayerStatus = "all_in"     // 全押
	StatusOut     PlayerStatus = "out"        // 出局
)

// Player 玩家結構
type Player struct {
	// 基本信息
	UserID    string `json:"user_id"`
	Nickname  string `json:"nickname"`
	SeatIndex int    `json:"seat_index"` // 座位號 (0-based)

	// 遊戲狀態
	Hand        *CardsCollection `json:"hand"`         // 手牌
	TokensCount int32            `json:"tokens_count"` // 籌碼數量
	CurrentBet  int32            `json:"current_bet"`  // 當前下注額
	TotalBet    int32            `json:"total_bet"`    // 本局總下注額

	// 玩家狀態
	Status       PlayerStatus `json:"status"`
	IsDealer     bool         `json:"is_dealer"`
	IsSmallBlind bool         `json:"is_small_blind"`
	IsBigBlind   bool         `json:"is_big_blind"`
	IsActive     bool         `json:"is_active"`     // 是否在遊戲中
	HasActed     bool         `json:"has_acted"`     // 本輪是否已行動
	CanAct       bool         `json:"can_act"`       // 是否可以行動

	// 動作歷史
	LastAction    PlayerAction `json:"last_action"`
	ActionHistory []ActionLog  `json:"action_history"`

	// 統計信息
	HandsPlayed int `json:"hands_played"`
	HandsWon    int `json:"hands_won"`
	XP          int `json:"xp"`

	// 時間戳
	LastActionTime time.Time `json:"last_action_time"`
	JoinedAt       time.Time `json:"joined_at"`
}

// ActionLog 動作日誌
type ActionLog struct {
	Action    PlayerAction `json:"action"`
	Amount    int32        `json:"amount"`
	Timestamp time.Time    `json:"timestamp"`
	Round     GamePhase    `json:"round"`
}

// NewPlayer 創建新玩家
func NewPlayer(userID, nickname string, seatIndex int, initialTokens int32) *Player {
	return &Player{
		UserID:      userID,
		Nickname:    nickname,
		SeatIndex:   seatIndex,
		Hand:        NewCardsCollection(),
		TokensCount: initialTokens,
		Status:      StatusWaiting,
		IsActive:    true,
		JoinedAt:    time.Now(),
	}
}

// ResetForNewHand 為新手牌重置玩家狀態
func (p *Player) ResetForNewHand() {
	p.Hand.Clear()
	p.CurrentBet = 0
	p.TotalBet = 0
	p.Status = StatusActive
	p.IsDealer = false
	p.IsSmallBlind = false
	p.IsBigBlind = false
	p.HasActed = false
	p.CanAct = false
	p.LastAction = ""
	p.ActionHistory = []ActionLog{}
}

// AddCards 添加手牌
func (p *Player) AddCards(cards []*Card) {
	p.Hand.AddCards(cards)
}

// CanAfford 檢查是否有足夠籌碼
func (p *Player) CanAfford(amount int32) bool {
	return p.TokensCount >= amount
}

// MakeBet 下注
func (p *Player) MakeBet(amount int32) bool {
	if !p.CanAfford(amount) {
		return false
	}

	p.TokensCount -= amount
	p.CurrentBet += amount
	p.TotalBet += amount
	p.LastActionTime = time.Now()
	return true
}

// PerformAction 執行動作
func (p *Player) PerformAction(action PlayerAction, amount int32, currentRound GamePhase) bool {
	switch action {
	case ActionFold:
		return p.fold(currentRound)
	case ActionCheck:
		return p.check(currentRound)
	case ActionCall:
		return p.call(amount, currentRound)
	case ActionRaise:
		return p.raise(amount, currentRound)
	case ActionBet:
		return p.bet(amount, currentRound)
	case ActionAllIn:
		return p.allIn(currentRound)
	default:
		return false
	}
}

// fold 棄牌
func (p *Player) fold(currentRound GamePhase) bool {
	p.Status = StatusFolded
	p.HasActed = true
	p.CanAct = false
	p.LastAction = ActionFold
	p.logAction(ActionFold, 0, currentRound)
	return true
}

// check 過牌
func (p *Player) check(currentRound GamePhase) bool {
	p.HasActed = true
	p.LastAction = ActionCheck
	p.logAction(ActionCheck, 0, currentRound)
	return true
}

// call 跟注
func (p *Player) call(callAmount int32, currentRound GamePhase) bool {
	if !p.MakeBet(callAmount) {
		return false
	}

	p.HasActed = true
	p.LastAction = ActionCall
	p.logAction(ActionCall, callAmount, currentRound)
	return true
}

// raise 加注
func (p *Player) raise(raiseAmount int32, currentRound GamePhase) bool {
	if !p.MakeBet(raiseAmount) {
		return false
	}

	p.HasActed = true
	p.LastAction = ActionRaise
	p.logAction(ActionRaise, raiseAmount, currentRound)
	return true
}

// bet 下注
func (p *Player) bet(betAmount int32, currentRound GamePhase) bool {
	if !p.MakeBet(betAmount) {
		return false
	}

	p.HasActed = true
	p.LastAction = ActionBet
	p.logAction(ActionBet, betAmount, currentRound)
	return true
}

// allIn 全押
func (p *Player) allIn(currentRound GamePhase) bool {
	allInAmount := p.TokensCount
	if allInAmount == 0 {
		return false
	}

	p.TokensCount = 0
	p.CurrentBet += allInAmount
	p.TotalBet += allInAmount
	p.Status = StatusAllIn
	p.HasActed = true
	p.CanAct = false
	p.LastAction = ActionAllIn
	p.LastActionTime = time.Now()
	p.logAction(ActionAllIn, allInAmount, currentRound)
	return true
}

// logAction 記錄動作
func (p *Player) logAction(action PlayerAction, amount int32, round GamePhase) {
	p.ActionHistory = append(p.ActionHistory, ActionLog{
		Action:    action,
		Amount:    amount,
		Timestamp: time.Now(),
		Round:     round,
	})
}

// SetBlind 設置盲注
func (p *Player) SetBlind(isSmall bool, blindAmount int32, currentRound GamePhase) bool {
	if !p.MakeBet(blindAmount) {
		return false
	}

	if isSmall {
		p.IsSmallBlind = true
	} else {
		p.IsBigBlind = true
	}

	p.HasActed = true
	p.LastAction = ActionBet
	p.logAction(ActionBet, blindAmount, currentRound)
	return true
}

// WinChips 贏得籌碼
func (p *Player) WinChips(amount int32) {
	p.TokensCount += amount
	p.HandsWon++
}

// AddXP 增加經驗值
func (p *Player) AddXP(xp int) {
	p.XP += xp
}

// IsInGame 檢查是否仍在遊戲中
func (p *Player) IsInGame() bool {
	return p.Status != StatusFolded && p.Status != StatusOut && p.TokensCount > 0
}

// HasFolded 檢查是否已棄牌
func (p *Player) HasFolded() bool {
	return p.Status == StatusFolded
}

// IsAllIn 檢查是否全押
func (p *Player) IsAllIn() bool {
	return p.Status == StatusAllIn
}

// GetHandStrength 獲取手牌強度（需要結合公共牌）
func (p *Player) GetHandStrength(communityCards *CardsCollection) *HandEvaluation {
	if p.Hand.IsEmpty() {
		return nil
	}

	// 合併手牌和公共牌
	allCards := p.Hand.Combine(communityCards)

	// 評估手牌
	comparer := NewHandsComparer()
	return comparer.EvaluateHand(allCards)
}

// GetAvailableActions 獲取可用動作
func (p *Player) GetAvailableActions(currentBet, minRaise int32) []PlayerAction {
	var actions []PlayerAction

	if p.Status == StatusFolded || p.Status == StatusAllIn || p.Status == StatusOut {
		return actions
	}

	// 總是可以棄牌
	actions = append(actions, ActionFold)

	betToCall := currentBet - p.CurrentBet

	// 如果沒有需要跟的注，可以過牌
	if betToCall == 0 {
		actions = append(actions, ActionCheck)
	}

	// 如果有足夠籌碼跟注
	if p.CanAfford(betToCall) {
		if betToCall > 0 {
			actions = append(actions, ActionCall)
		}

		// 如果有足夠籌碼加注
		minRaiseAmount := betToCall + minRaise
		if p.CanAfford(minRaiseAmount) {
			actions = append(actions, ActionRaise)
		} else if betToCall == 0 && p.TokensCount > 0 {
			// 如果沒人下注，可以下注
			actions = append(actions, ActionBet)
		}
	}

	// 如果有籌碼，總是可以全押
	if p.TokensCount > 0 {
		actions = append(actions, ActionAllIn)
	}

	return actions
}

// GetTotalBetThisHand 獲取本局總下注額
func (p *Player) GetTotalBetThisHand() int32 {
	return p.TotalBet
}

// GetDisplayStatus 獲取顯示狀態
func (p *Player) GetDisplayStatus() string {
	switch p.Status {
	case StatusWaiting:
		return "Waiting"
	case StatusActive:
		if p.HasActed {
			return string(p.LastAction)
		}
		return "Active"
	case StatusFolded:
		return "Folded"
	case StatusAllIn:
		return "All In"
	case StatusOut:
		return "Out"
	default:
		return "Unknown"
	}
}
package model

import (
	"fmt"
	"sort"
	"time"
)

// GameTable 遊戲桌結構
type GameTable struct {
	// 基本信息
	TableID   string    `json:"table_id"`
	Name      string    `json:"name"`
	MaxPlayer int       `json:"max_player"`
	MinBuyIn  int32     `json:"min_buy_in"`
	MaxBuyIn  int32     `json:"max_buy_in"`
	CreatedAt time.Time `json:"created_at"`

	// 遊戲狀態
	Players        []*Player        `json:"players"`
	CommunityCards *CardsCollection `json:"community_cards"`
	Deck           *Deck            `json:"deck"`

	// 遊戲進度
	Phase           GamePhase `json:"phase"`
	CurrentPlayerID string    `json:"current_player_id"`
	DealerPosition  int       `json:"dealer_position"`
	SmallBlindPos   int       `json:"small_blind_position"`
	BigBlindPos     int       `json:"big_blind_position"`

	// 下注信息
	Pot                int32       `json:"pot"`                  // 底池（總計）
	PotManager         *PotManager `json:"pot_manager"`          // 彩池管理器
	CurrentBet         int32       `json:"current_bet"`          // 當前最高下注
	MinRaise           int32       `json:"min_raise"`            // 最小加注額
	SmallBlindAmount   int32       `json:"small_blind_amount"`   // 小盲注額
	BigBlindAmount     int32       `json:"big_blind_amount"`     // 大盲注額

	// 控制標誌
	IsGameActive       bool      `json:"is_game_active"`
	IsRoundActive      bool      `json:"is_round_active"`
	LastActionTime     time.Time `json:"last_action_time"`
	ActionTimeoutSecs  int       `json:"action_timeout_secs"`

	// 統計和歷史
	HandCount   int            `json:"hand_count"`
	WinnerLogs  []WinnerLog    `json:"winner_logs"`
	ActionLogs  []TableAction  `json:"action_logs"`
}

// WinnerLog 勝負記錄
type WinnerLog struct {
	HandNumber int          `json:"hand_number"`
	Winners    []WinnerInfo `json:"winners"`
	Timestamp  time.Time    `json:"timestamp"`
}

// WinnerInfo 獲勝者信息
type WinnerInfo struct {
	PlayerID     string          `json:"player_id"`
	PlayerName   string          `json:"player_name"`
	HandRank     HandRank        `json:"hand_rank"`
	WinningCards *CardsCollection `json:"winning_cards"`
	WinAmount    int32           `json:"win_amount"`
}

// TableAction 桌面行動記錄
type TableAction struct {
	PlayerID    string       `json:"player_id"`
	Action      PlayerAction `json:"action"`
	Amount      int32        `json:"amount"`
	Phase       GamePhase    `json:"phase"`
	Timestamp   time.Time    `json:"timestamp"`
	PotAfter    int32        `json:"pot_after"`
}

// NewGameTable 創建新遊戲桌
func NewGameTable(tableID, name string, maxPlayer int, smallBlind, bigBlind int32) *GameTable {
	return &GameTable{
		TableID:         tableID,
		Name:            name,
		MaxPlayer:       maxPlayer,
		MinBuyIn:        bigBlind * 20,  // 最小買入為大盲注的20倍
		MaxBuyIn:        bigBlind * 200, // 最大買入為大盲注的200倍
		CreatedAt:       time.Now(),

		Players:        make([]*Player, 0, maxPlayer),
		CommunityCards: NewCardsCollection(),
		Deck:           NewDeck(),
		PotManager:     NewPotManager(),

		Phase:             PhaseWaiting,
		DealerPosition:    0,
		SmallBlindPos:     0,
		BigBlindPos:       0,
		SmallBlindAmount:  smallBlind,
		BigBlindAmount:    bigBlind,
		MinRaise:          bigBlind,
		ActionTimeoutSecs: 30,

		WinnerLogs: make([]WinnerLog, 0),
		ActionLogs: make([]TableAction, 0),
	}
}

// AddPlayer 添加玩家
func (gt *GameTable) AddPlayer(player *Player) error {
	// 檢查是否已滿
	if len(gt.Players) >= gt.MaxPlayer {
		return fmt.Errorf("table is full")
	}

	// 檢查玩家是否已存在
	if gt.GetPlayerByID(player.UserID) != nil {
		return fmt.Errorf("player already exists")
	}

	// 檢查籌碼是否符合買入限制
	if player.TokensCount < gt.MinBuyIn || player.TokensCount > gt.MaxBuyIn {
		return fmt.Errorf("buy-in amount must be between %d and %d", gt.MinBuyIn, gt.MaxBuyIn)
	}

	// 分配座位
	seatIndex := gt.getNextAvailableSeat()
	if seatIndex == -1 {
		return fmt.Errorf("no available seat")
	}
	player.SeatIndex = seatIndex
	player.JoinedAt = time.Now()

	gt.Players = append(gt.Players, player)

	// 如果達到最少人數且遊戲未開始，可以開始遊戲
	if len(gt.Players) >= 2 && gt.Phase == PhaseWaiting {
		go gt.startNewHand()
	}

	return nil
}

// RemovePlayer 移除玩家
func (gt *GameTable) RemovePlayer(userID string) error {
	for i, player := range gt.Players {
		if player.UserID == userID {
			// 如果遊戲進行中且該玩家仍在遊戲中，先讓其棄牌
			if gt.IsGameActive && player.IsInGame() {
				player.PerformAction(ActionFold, 0, gt.Phase)
			}

			// 從列表中移除
			gt.Players = append(gt.Players[:i], gt.Players[i+1:]...)

			// 如果人數不足，結束遊戲
			if len(gt.Players) < 2 && gt.IsGameActive {
				gt.endGame()
			}

			return nil
		}
	}
	return fmt.Errorf("player not found")
}

// GetPlayerByID 根據ID獲取玩家
func (gt *GameTable) GetPlayerByID(userID string) *Player {
	for _, player := range gt.Players {
		if player.UserID == userID {
			return player
		}
	}
	return nil
}

// GetPlayerBySeat 根據座位號獲取玩家
func (gt *GameTable) GetPlayerBySeat(seatIndex int) *Player {
	for _, player := range gt.Players {
		if player.SeatIndex == seatIndex {
			return player
		}
	}
	return nil
}

// getNextAvailableSeat 獲取下一個可用座位
func (gt *GameTable) getNextAvailableSeat() int {
	occupied := make(map[int]bool)
	for _, player := range gt.Players {
		occupied[player.SeatIndex] = true
	}

	for i := 0; i < gt.MaxPlayer; i++ {
		if !occupied[i] {
			return i
		}
	}
	return -1
}

// StartNewHand 開始新的一手牌
func (gt *GameTable) startNewHand() {
	if len(gt.Players) < 2 {
		return
	}

	// 重置遊戲狀態
	gt.resetForNewHand()

	// 移動莊家位置
	gt.moveDealerPosition()

	// 設置盲注位置
	gt.setBlindPositions()

	// 洗牌
	gt.Deck.Shuffle()

	// 發牌
	gt.dealInitialCards()

	// 收取盲注
	gt.collectBlinds()

	// 設置遊戲階段
	gt.Phase = PhasePreFlop
	gt.IsGameActive = true
	gt.IsRoundActive = true
	gt.HandCount++

	// 設置第一個行動的玩家（大盲注左邊的玩家）
	gt.setNextActivePlayer()
}

// resetForNewHand 為新手牌重置狀態
func (gt *GameTable) resetForNewHand() {
	gt.CommunityCards.Clear()
	gt.Deck = NewDeck()
	gt.Pot = 0
	gt.CurrentBet = 0
	gt.Phase = PhaseWaiting
	gt.CurrentPlayerID = ""

	// 重置所有玩家狀態
	for _, player := range gt.Players {
		player.ResetForNewHand()
	}
}

// moveDealerPosition 移動莊家位置
func (gt *GameTable) moveDealerPosition() {
	if len(gt.Players) <= 1 {
		return
	}

	activeSeats := gt.getActiveSeats()
	if len(activeSeats) <= 1 {
		return
	}

	// 找到當前莊家在活躍座位中的索引
	currentDealerIndex := -1
	for i, seat := range activeSeats {
		if seat == gt.DealerPosition {
			currentDealerIndex = i
			break
		}
	}

	// 移動到下一個活躍座位
	if currentDealerIndex == -1 {
		gt.DealerPosition = activeSeats[0]
	} else {
		nextIndex := (currentDealerIndex + 1) % len(activeSeats)
		gt.DealerPosition = activeSeats[nextIndex]
	}

	// 設置莊家標記
	for _, player := range gt.Players {
		player.IsDealer = (player.SeatIndex == gt.DealerPosition)
	}
}

// setBlindPositions 設置盲注位置
func (gt *GameTable) setBlindPositions() {
	activeSeats := gt.getActiveSeats()
	if len(activeSeats) < 2 {
		return
	}

	dealerIndex := -1
	for i, seat := range activeSeats {
		if seat == gt.DealerPosition {
			dealerIndex = i
			break
		}
	}

	if dealerIndex == -1 {
		return
	}

	if len(activeSeats) == 2 {
		// 單挑時，莊家是小盲注
		gt.SmallBlindPos = activeSeats[dealerIndex]
		gt.BigBlindPos = activeSeats[(dealerIndex+1)%len(activeSeats)]
	} else {
		// 多人時，莊家左邊是小盲注
		gt.SmallBlindPos = activeSeats[(dealerIndex+1)%len(activeSeats)]
		gt.BigBlindPos = activeSeats[(dealerIndex+2)%len(activeSeats)]
	}

	// 設置盲注標記
	for _, player := range gt.Players {
		player.IsSmallBlind = (player.SeatIndex == gt.SmallBlindPos)
		player.IsBigBlind = (player.SeatIndex == gt.BigBlindPos)
	}
}

// getActiveSeats 獲取所有活躍玩家的座位號（按順序排列）
func (gt *GameTable) getActiveSeats() []int {
	var seats []int
	for _, player := range gt.Players {
		if player.IsInGame() {
			seats = append(seats, player.SeatIndex)
		}
	}
	sort.Ints(seats)
	return seats
}

// dealInitialCards 發初始牌（每人2張）
func (gt *GameTable) dealInitialCards() {
	for i := 0; i < 2; i++ {
		for _, player := range gt.Players {
			if player.IsInGame() {
				card := gt.Deck.Deal()
				if card != nil {
					player.AddCards([]*Card{card})
				}
			}
		}
	}
}

// collectBlinds 收取盲注
func (gt *GameTable) collectBlinds() {
	smallBlindPlayer := gt.GetPlayerBySeat(gt.SmallBlindPos)
	bigBlindPlayer := gt.GetPlayerBySeat(gt.BigBlindPos)

	if smallBlindPlayer != nil {
		smallBlindPlayer.SetBlind(true, gt.SmallBlindAmount, gt.Phase)
		gt.Pot += gt.SmallBlindAmount
		gt.logTableAction(smallBlindPlayer.UserID, ActionBet, gt.SmallBlindAmount)
	}

	if bigBlindPlayer != nil {
		bigBlindPlayer.SetBlind(false, gt.BigBlindAmount, gt.Phase)
		gt.Pot += gt.BigBlindAmount
		gt.CurrentBet = gt.BigBlindAmount
		gt.logTableAction(bigBlindPlayer.UserID, ActionBet, gt.BigBlindAmount)
	}
}

// setNextActivePlayer 設置下一個需要行動的玩家
func (gt *GameTable) setNextActivePlayer() {
	activeSeats := gt.getActiveSeats()
	if len(activeSeats) == 0 {
		gt.CurrentPlayerID = ""
		return
	}

	var startFromSeat int
	if gt.Phase == PhasePreFlop {
		// 翻牌前從大盲注左邊的玩家開始
		bigBlindIndex := -1
		for i, seat := range activeSeats {
			if seat == gt.BigBlindPos {
				bigBlindIndex = i
				break
			}
		}
		if bigBlindIndex != -1 {
			startFromSeat = activeSeats[(bigBlindIndex+1)%len(activeSeats)]
		} else {
			startFromSeat = activeSeats[0]
		}
	} else {
		// 其他階段從小盲注開始
		startFromSeat = gt.SmallBlindPos
	}

	// 找到下一個可以行動的玩家
	currentSeatIndex := -1
	for i, seat := range activeSeats {
		if seat == startFromSeat {
			currentSeatIndex = i
			break
		}
	}

	if currentSeatIndex == -1 {
		currentSeatIndex = 0
	}

	// 從指定位置開始尋找可行動的玩家
	for i := 0; i < len(activeSeats); i++ {
		seatIndex := activeSeats[(currentSeatIndex+i)%len(activeSeats)]
		player := gt.GetPlayerBySeat(seatIndex)

		if player != nil && player.CanAct && player.IsInGame() && !player.HasActed {
			gt.CurrentPlayerID = player.UserID
			gt.LastActionTime = time.Now()
			return
		}
	}

	// 如果沒有玩家需要行動，進入下一階段
	gt.proceedToNextPhase()
}

// proceedToNextPhase 進入下一階段
func (gt *GameTable) proceedToNextPhase() {
	// 重置玩家行動狀態
	for _, player := range gt.Players {
		player.HasActed = false
		player.CurrentBet = 0 // 新階段重置當前下注
	}
	gt.CurrentBet = 0

	switch gt.Phase {
	case PhasePreFlop:
		gt.dealFlop()
		gt.Phase = PhaseFlop
	case PhaseFlop:
		gt.dealTurn()
		gt.Phase = PhaseTurn
	case PhaseTurn:
		gt.dealRiver()
		gt.Phase = PhaseRiver
	case PhaseRiver:
		gt.Phase = PhaseShowdown
		gt.showdown()
		return
	default:
		gt.endGame()
		return
	}

	// 設置下一個行動的玩家
	gt.setNextActivePlayer()
}

// dealFlop 發翻牌（3張公共牌）
func (gt *GameTable) dealFlop() {
	gt.Deck.Deal() // 棄掉一張牌（燒牌）
	for i := 0; i < 3; i++ {
		card := gt.Deck.Deal()
		if card != nil {
			gt.CommunityCards.AddCard(card)
		}
	}
}

// dealTurn 發轉牌（第4張公共牌）
func (gt *GameTable) dealTurn() {
	gt.Deck.Deal() // 棄掉一張牌（燒牌）
	card := gt.Deck.Deal()
	if card != nil {
		gt.CommunityCards.AddCard(card)
	}
}

// dealRiver 發河牌（第5張公共牌）
func (gt *GameTable) dealRiver() {
	gt.Deck.Deal() // 棄掉一張牌（燒牌）
	card := gt.Deck.Deal()
	if card != nil {
		gt.CommunityCards.AddCard(card)
	}
}

// showdown 攤牌
func (gt *GameTable) showdown() {
	// 1. 收集玩家投注記錄
	contributions := gt.collectPlayerContributions()

	// 2. 計算主彩池和邊池
	if err := gt.PotManager.CalculatePots(contributions); err != nil {
		fmt.Printf("Error calculating pots: %v\n", err)
		gt.endGame()
		return
	}

	// 3. 獲取未棄牌的玩家列表
	activePlayers := gt.getActivePlayerIDs()
	if len(activePlayers) == 0 {
		gt.endGame()
		return
	}

	// 4. 創建玩家映射並評估手牌
	playerMap := make(map[string]*Player)
	for _, player := range gt.Players {
		if player.IsInGame() && !player.HasFolded() {
			// 預先評估手牌強度
			player.GetHandStrength(gt.CommunityCards)
			playerMap[player.UserID] = player
		}
	}

	// 5. 使用改進的determineWinnersWithPots方法分配彩池
	distributions := gt.distributePotsToWinners(playerMap, activePlayers)

	// 6. 驗證分配結果
	if err := gt.PotManager.ValidateDistribution(distributions); err != nil {
		fmt.Printf("Warning: Pot distribution validation failed: %v\n", err)
	}

	// 7. 應用分配結果並記錄獲勝者
	var winnerInfos []WinnerInfo
	winnerAmounts := make(map[string]int32) // 累計每個玩家的總獲勝金額

	for _, dist := range distributions {
		player := playerMap[dist.WinnerID]
		if player == nil {
			continue
		}

		// 累計獲勝金額
		winnerAmounts[dist.WinnerID] += dist.Amount
		player.WinChips(dist.Amount)
	}

	// 8. 創建獲勝者信息（只為實際獲勝的玩家創建一次記錄）
	for playerID, totalAmount := range winnerAmounts {
		player := playerMap[playerID]
		if player == nil {
			continue
		}

		player.AddXP(10) // 獲勝加經驗值
		handEval := player.GetHandStrength(gt.CommunityCards)
		winningCards := NewCardsCollectionWithCards(handEval.BestHand)

		winnerInfos = append(winnerInfos, WinnerInfo{
			PlayerID:     player.UserID,
			PlayerName:   player.Nickname,
			HandRank:     handEval.Rank,
			WinningCards: winningCards,
			WinAmount:    totalAmount,
		})
	}

	// 9. 記錄獲勝者
	gt.WinnerLogs = append(gt.WinnerLogs, WinnerLog{
		HandNumber: gt.HandCount,
		Winners:    winnerInfos,
		Timestamp:  time.Now(),
	})

	gt.Phase = PhaseShowdown

	// 10. 等待一段時間後開始下一手
	time.AfterFunc(5*time.Second, func() {
		if len(gt.Players) >= 2 {
			gt.startNewHand()
		} else {
			gt.endGame()
		}
	})
}

// collectPlayerContributions 收集玩家投注記錄
func (gt *GameTable) collectPlayerContributions() []*PlayerContribution {
	contributions := make([]*PlayerContribution, 0)

	for _, player := range gt.Players {
		if player.IsInGame() {
			totalBet := player.GetTotalBetThisHand()
			if totalBet > 0 {
				contributions = append(contributions, &PlayerContribution{
					PlayerID:    player.UserID,
					TotalBet:    totalBet,
					IsAllIn:     player.IsAllIn(),
					AllInAmount: totalBet,
				})
			}
		}
	}

	return contributions
}

// getActivePlayerIDs 獲取未棄牌的玩家ID列表
func (gt *GameTable) getActivePlayerIDs() []string {
	activeIDs := make([]string, 0)
	for _, player := range gt.Players {
		if player.IsInGame() && !player.HasFolded() {
			activeIDs = append(activeIDs, player.UserID)
		}
	}
	return activeIDs
}

// distributePotsToWinners 分配彩池給獲勝者
func (gt *GameTable) distributePotsToWinners(playerMap map[string]*Player, activePlayers []string) []*PotDistribution {
	distributions := make([]*PotDistribution, 0)
	comparer := NewHandsComparer()

	// 如果沒有邊池，簡單分配主彩池
	if len(gt.PotManager.SidePots) == 0 && gt.PotManager.MainPot > 0 {
		winners := gt.determineWinnersForActivePlayers(playerMap, activePlayers, comparer)
		winAmount := gt.PotManager.MainPot / int32(len(winners))
		remainder := gt.PotManager.MainPot % int32(len(winners))

		for i, winnerID := range winners {
			amount := winAmount
			if i < int(remainder) {
				amount++
			}

			distributions = append(distributions, &PotDistribution{
				WinnerID:   winnerID,
				Amount:     amount,
				PotType:    "main",
				PotIndex:   -1,
				IsShared:   len(winners) > 1,
				ShareCount: len(winners),
			})
		}
	} else {
		// 有邊池的情況 - 從最後一個邊池開始分配
		for i := len(gt.PotManager.SidePots) - 1; i >= 0; i-- {
			sidePot := gt.PotManager.SidePots[i]

			// 找出有資格參與此邊池且未棄牌的玩家
			eligibleActive := gt.filterEligiblePlayers(sidePot.EligiblePlayers, activePlayers)
			if len(eligibleActive) == 0 {
				continue
			}

			// 確定此邊池的獲勝者
			winners := gt.determineWinnersForActivePlayers(playerMap, eligibleActive, comparer)
			winAmount := sidePot.Amount / int32(len(winners))
			remainder := sidePot.Amount % int32(len(winners))

			for j, winnerID := range winners {
				amount := winAmount
				if j < int(remainder) {
					amount++
				}

				potType := "side"
				if i == 0 {
					potType = "main"
				}

				distributions = append(distributions, &PotDistribution{
					WinnerID:   winnerID,
					Amount:     amount,
					PotType:    potType,
					PotIndex:   i,
					IsShared:   len(winners) > 1,
					ShareCount: len(winners),
				})
			}
		}
	}

	return distributions
}

// determineWinnersForActivePlayers 為指定玩家確定獲勝者
func (gt *GameTable) determineWinnersForActivePlayers(playerMap map[string]*Player, playerIDs []string, comparer *HandsComparer) []string {
	if len(playerIDs) == 0 {
		return nil
	}

	if len(playerIDs) == 1 {
		return playerIDs
	}

	// 評估所有玩家的牌力
	type playerEval struct {
		playerID   string
		evaluation *HandEvaluation
	}

	evaluations := make([]playerEval, 0)
	for _, playerID := range playerIDs {
		player := playerMap[playerID]
		if player == nil {
			continue
		}

		eval := player.GetHandStrength(gt.CommunityCards)
		evaluations = append(evaluations, playerEval{
			playerID:   playerID,
			evaluation: eval,
		})
	}

	// 找出最強的牌力
	winners := []string{}
	if len(evaluations) > 0 {
		bestEval := evaluations[0].evaluation
		winners = append(winners, evaluations[0].playerID)

		for i := 1; i < len(evaluations); i++ {
			comparison := comparer.CompareHands(evaluations[i].evaluation, bestEval)
			if comparison > 0 {
				// 找到更強的牌
				bestEval = evaluations[i].evaluation
				winners = []string{evaluations[i].playerID}
			} else if comparison == 0 {
				// 平手
				winners = append(winners, evaluations[i].playerID)
			}
		}
	}

	return winners
}

// filterEligiblePlayers 過濾出有資格且仍在遊戲中的玩家
func (gt *GameTable) filterEligiblePlayers(eligible []string, active []string) []string {
	eligibleMap := make(map[string]bool)
	for _, id := range eligible {
		eligibleMap[id] = true
	}

	result := make([]string, 0)
	for _, id := range active {
		if eligibleMap[id] {
			result = append(result, id)
		}
	}

	return result
}

// determineWinners 確定獲勝者
func (gt *GameTable) determineWinners() []*Player {
	var activePlayers []*Player
	for _, player := range gt.Players {
		if player.IsInGame() && !player.HasFolded() {
			activePlayers = append(activePlayers, player)
		}
	}

	if len(activePlayers) == 0 {
		return nil
	}

	if len(activePlayers) == 1 {
		return activePlayers
	}

	// 評估所有玩家的牌力
	comparer := NewHandsComparer()
	var evaluations []struct {
		player     *Player
		evaluation *HandEvaluation
	}

	for _, player := range activePlayers {
		eval := player.GetHandStrength(gt.CommunityCards)
		evaluations = append(evaluations, struct {
			player     *Player
			evaluation *HandEvaluation
		}{player, eval})
	}

	// 找出最強的牌力
	var winners []*Player
	if len(evaluations) > 0 {
		bestEval := evaluations[0].evaluation
		winners = append(winners, evaluations[0].player)

		for i := 1; i < len(evaluations); i++ {
			comparison := comparer.CompareHands(evaluations[i].evaluation, bestEval)
			if comparison > 0 {
				// 找到更強的牌
				bestEval = evaluations[i].evaluation
				winners = []*Player{evaluations[i].player}
			} else if comparison == 0 {
				// 平手
				winners = append(winners, evaluations[i].player)
			}
		}
	}

	return winners
}

// endGame 結束遊戲
func (gt *GameTable) endGame() {
	gt.IsGameActive = false
	gt.IsRoundActive = false
	gt.Phase = PhaseWaiting
	gt.CurrentPlayerID = ""
}

// ProcessPlayerAction 處理玩家行動
func (gt *GameTable) ProcessPlayerAction(userID string, action PlayerAction, amount int32) error {
	if !gt.IsGameActive {
		return fmt.Errorf("game is not active")
	}

	if gt.CurrentPlayerID != userID {
		return fmt.Errorf("not your turn")
	}

	player := gt.GetPlayerByID(userID)
	if player == nil {
		return fmt.Errorf("player not found")
	}

	// 驗證動作的有效性
	availableActions := player.GetAvailableActions(gt.CurrentBet, gt.MinRaise)
	validAction := false
	for _, availableAction := range availableActions {
		if availableAction == action {
			validAction = true
			break
		}
	}

	if !validAction {
		return fmt.Errorf("invalid action: %s", action)
	}

	// 根據動作類型進行特殊處理
	switch action {
	case ActionCall:
		callAmount := gt.CurrentBet - player.CurrentBet
		if callAmount != amount {
			amount = callAmount
		}
	case ActionRaise:
		raiseAmount := (gt.CurrentBet - player.CurrentBet) + amount
		if !player.CanAfford(raiseAmount) {
			return fmt.Errorf("insufficient chips")
		}
		gt.CurrentBet += amount
		gt.MinRaise = amount
		amount = raiseAmount
	case ActionBet:
		if gt.CurrentBet > 0 {
			return fmt.Errorf("cannot bet when there's already a bet")
		}
		gt.CurrentBet = amount
		gt.MinRaise = amount
	}

	// 執行動作
	success := player.PerformAction(action, amount, gt.Phase)
	if !success {
		return fmt.Errorf("failed to perform action")
	}

	// 更新底池
	if action != ActionFold && action != ActionCheck {
		gt.Pot += amount
	}

	// 記錄動作
	gt.logTableAction(userID, action, amount)

	// 檢查是否所有玩家都已行動
	if gt.allPlayersActed() {
		gt.proceedToNextPhase()
	} else {
		gt.setNextActivePlayer()
	}

	return nil
}

// allPlayersActed 檢查所有玩家是否都已行動
func (gt *GameTable) allPlayersActed() bool {
	activeInGamePlayers := 0
	actedPlayers := 0

	for _, player := range gt.Players {
		if player.IsInGame() {
			activeInGamePlayers++
			if player.HasActed || player.HasFolded() || player.IsAllIn() {
				actedPlayers++
			}
		}
	}

	return activeInGamePlayers <= actedPlayers
}

// logTableAction 記錄桌面行動
func (gt *GameTable) logTableAction(playerID string, action PlayerAction, amount int32) {
	gt.ActionLogs = append(gt.ActionLogs, TableAction{
		PlayerID:  playerID,
		Action:    action,
		Amount:    amount,
		Phase:     gt.Phase,
		Timestamp: time.Now(),
		PotAfter:  gt.Pot,
	})
}

// GetGameState 獲取遊戲狀態（用於客戶端同步）
func (gt *GameTable) GetGameState() *GameTableState {
	return &GameTableState{
		TableID:        gt.TableID,
		Name:           gt.Name,
		Players:        gt.Players,
		CommunityCards: gt.CommunityCards,
		Pot:            gt.Pot,
		CurrentBet:     gt.CurrentBet,
		CurrentPlayerID: gt.CurrentPlayerID,
		Phase:          gt.Phase,
		DealerPosition: gt.DealerPosition,
		SmallBlindPos:  gt.SmallBlindPos,
		BigBlindPos:    gt.BigBlindPos,
		IsGameActive:   gt.IsGameActive,
	}
}

// GameTableState 遊戲桌狀態（簡化版，用於客戶端）
type GameTableState struct {
	TableID         string           `json:"table_id"`
	Name            string           `json:"name"`
	Players         []*Player        `json:"players"`
	CommunityCards  *CardsCollection `json:"community_cards"`
	Pot             int32            `json:"pot"`
	CurrentBet      int32            `json:"current_bet"`
	CurrentPlayerID string           `json:"current_player_id"`
	Phase           GamePhase        `json:"phase"`
	DealerPosition  int              `json:"dealer_position"`
	SmallBlindPos   int              `json:"small_blind_position"`
	BigBlindPos     int              `json:"big_blind_position"`
	IsGameActive    bool             `json:"is_game_active"`
}
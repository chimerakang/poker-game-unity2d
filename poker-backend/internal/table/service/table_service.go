package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	gameModel "poker-backend/internal/game/model"
	"poker-backend/internal/table/model"
	"poker-backend/internal/table/repository"
	"github.com/google/uuid"
)

// TableService 遊戲桌服務
type TableService struct {
	repo   repository.TableRepository
	tables map[string]*gameModel.GameTable
	mutex  sync.RWMutex
}

// NewTableService 創建新的遊戲桌服務
func NewTableService(repo repository.TableRepository) *TableService {
	return &TableService{
		repo:   repo,
		tables: make(map[string]*gameModel.GameTable),
		mutex:  sync.RWMutex{},
	}
}

// CreateTable 創建新遊戲桌
func (ts *TableService) CreateTable(ctx context.Context, req *model.CreateTableRequest) (*model.CreateTableResponse, error) {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	// 生成唯一的桌子ID
	tableID := uuid.New().String()

	// 驗證請求參數
	if req.MaxPlayers < 2 || req.MaxPlayers > 10 {
		return nil, fmt.Errorf("max players must be between 2 and 10")
	}

	if req.SmallBlind <= 0 || req.BigBlind <= 0 {
		return nil, fmt.Errorf("blinds must be greater than 0")
	}

	if req.BigBlind < req.SmallBlind*2 {
		return nil, fmt.Errorf("big blind must be at least twice the small blind")
	}

	// 創建遊戲桌
	table := gameModel.NewGameTable(
		tableID,
		req.TableName,
		int(req.MaxPlayers),
		req.SmallBlind,
		req.BigBlind,
	)

	// 保存到內存
	ts.tables[tableID] = table

	// 保存到數據庫（如果需要持久化）
	tableInfo := &model.TableInfo{
		TableID:      tableID,
		Name:         req.TableName,
		MaxPlayers:   req.MaxPlayers,
		SmallBlind:   req.SmallBlind,
		BigBlind:     req.BigBlind,
		Status:       model.TableStatusWaiting,
		CreatedBy:    req.CreatorID,
		CreatedAt:    time.Now(),
	}

	if err := ts.repo.CreateTable(ctx, tableInfo); err != nil {
		// 如果數據庫保存失敗，從內存中移除
		delete(ts.tables, tableID)
		return nil, fmt.Errorf("failed to save table to database: %w", err)
	}

	return &model.CreateTableResponse{
		TableID: tableID,
		Message: "Table created successfully",
	}, nil
}

// JoinTable 加入遊戲桌
func (ts *TableService) JoinTable(ctx context.Context, req *model.JoinTableRequest) (*model.JoinTableResponse, error) {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	// 獲取遊戲桌
	table, exists := ts.tables[req.TableID]
	if !exists {
		return nil, fmt.Errorf("table not found")
	}

	// 檢查玩家是否已在桌上
	if existingPlayer := table.GetPlayerByID(req.UserID); existingPlayer != nil {
		return nil, fmt.Errorf("player already at table")
	}

	// 創建玩家
	player := gameModel.NewPlayer(
		req.UserID,
		req.Nickname,
		0, // 座位將由GameTable自動分配
		req.BuyInAmount,
	)

	// 加入遊戲桌
	if err := table.AddPlayer(player); err != nil {
		return nil, fmt.Errorf("failed to join table: %w", err)
	}

	// 更新數據庫中的玩家數量
	if err := ts.repo.UpdatePlayerCount(ctx, req.TableID, int32(len(table.Players))); err != nil {
		// 如果數據庫更新失敗，記錄錯誤但不回滾（因為玩家已經加入了）
		// 可以考慮使用異步更新或重試機制
		fmt.Printf("Warning: failed to update player count in database: %v\n", err)
	}

	return &model.JoinTableResponse{
		Success:    true,
		SeatIndex:  int32(player.SeatIndex),
		Message:    "Successfully joined table",
		GameState:  ts.convertToGameStateResponse(table.GetGameState()),
	}, nil
}

// LeaveTable 離開遊戲桌
func (ts *TableService) LeaveTable(ctx context.Context, req *model.LeaveTableRequest) (*model.LeaveTableResponse, error) {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	// 獲取遊戲桌
	table, exists := ts.tables[req.TableID]
	if !exists {
		return nil, fmt.Errorf("table not found")
	}

	// 移除玩家
	if err := table.RemovePlayer(req.UserID); err != nil {
		return nil, fmt.Errorf("failed to leave table: %w", err)
	}

	// 更新數據庫
	if err := ts.repo.UpdatePlayerCount(ctx, req.TableID, int32(len(table.Players))); err != nil {
		fmt.Printf("Warning: failed to update player count in database: %v\n", err)
	}

	// 如果桌子空了，可以考慮刪除（或保留一段時間）
	if len(table.Players) == 0 {
		// 可以選擇立即刪除或設置清理定時器
		ts.scheduleTableCleanup(req.TableID, 5*time.Minute)
	}

	return &model.LeaveTableResponse{
		Success: true,
		Message: "Successfully left table",
	}, nil
}

// GetTable 獲取遊戲桌信息
func (ts *TableService) GetTable(ctx context.Context, req *model.GetTableRequest) (*model.GetTableResponse, error) {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()

	table, exists := ts.tables[req.TableID]
	if !exists {
		return nil, fmt.Errorf("table not found")
	}

	gameState := table.GetGameState()

	return &model.GetTableResponse{
		Table: &model.TableDetail{
			TableID:        table.TableID,
			Name:          table.Name,
			MaxPlayers:    int32(table.MaxPlayer),
			CurrentPlayers: int32(len(table.Players)),
			SmallBlind:    table.SmallBlindAmount,
			BigBlind:      table.BigBlindAmount,
			Phase:         gameState.Phase,
			IsActive:      gameState.IsGameActive,
			Players:       ts.convertPlayersToResponse(table.Players),
		},
		GameState: ts.convertToGameStateResponse(gameState),
	}, nil
}

// ListTables 列出所有可用的遊戲桌
func (ts *TableService) ListTables(ctx context.Context, req *model.ListTablesRequest) (*model.ListTablesResponse, error) {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()

	var tables []*model.TableSummary
	for _, table := range ts.tables {
		// 根據過濾器篩選桌子
		if req.MaxPlayers > 0 && int32(table.MaxPlayer) != req.MaxPlayers {
			continue
		}
		if req.MinBlind > 0 && table.SmallBlindAmount < req.MinBlind {
			continue
		}
		if req.MaxBlind > 0 && table.SmallBlindAmount > req.MaxBlind {
			continue
		}
		if req.OnlyAvailable && len(table.Players) >= table.MaxPlayer {
			continue
		}

		summary := &model.TableSummary{
			TableID:        table.TableID,
			Name:          table.Name,
			MaxPlayers:    int32(table.MaxPlayer),
			CurrentPlayers: int32(len(table.Players)),
			SmallBlind:    table.SmallBlindAmount,
			BigBlind:      table.BigBlindAmount,
			IsActive:      table.IsGameActive,
			CanJoin:       len(table.Players) < table.MaxPlayer,
		}
		tables = append(tables, summary)
	}

	return &model.ListTablesResponse{
		Tables: tables,
		Total:  int32(len(tables)),
	}, nil
}

// PlayerAction 處理玩家行動
func (ts *TableService) PlayerAction(ctx context.Context, req *model.PlayerActionRequest) (*model.PlayerActionResponse, error) {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	// 獲取遊戲桌
	table, exists := ts.tables[req.TableID]
	if !exists {
		return nil, fmt.Errorf("table not found")
	}

	// 轉換動作類型
	action := ts.convertToPlayerAction(req.Action)
	if action == "" {
		return nil, fmt.Errorf("invalid action type")
	}

	// 處理玩家動作
	if err := table.ProcessPlayerAction(req.UserID, action, req.Amount); err != nil {
		return nil, fmt.Errorf("failed to process action: %w", err)
	}

	// 獲取更新後的遊戲狀態
	gameState := table.GetGameState()

	return &model.PlayerActionResponse{
		Success:   true,
		Message:   fmt.Sprintf("Action %s processed successfully", req.Action),
		GameState: ts.convertToGameStateResponse(gameState),
	}, nil
}

// GetGameState 獲取遊戲狀態（用於實時同步）
func (ts *TableService) GetGameState(ctx context.Context, req *model.GetGameStateRequest) (*model.GetGameStateResponse, error) {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()

	table, exists := ts.tables[req.TableID]
	if !exists {
		return nil, fmt.Errorf("table not found")
	}

	gameState := table.GetGameState()

	return &model.GetGameStateResponse{
		TableID:   req.TableID,
		GameState: ts.convertToGameStateResponse(gameState),
		Timestamp: time.Now(),
	}, nil
}

// 輔助方法：將GameTableState轉換為響應格式
func (ts *TableService) convertToGameStateResponse(state *gameModel.GameTableState) *model.GameState {
	if state == nil {
		return nil
	}

	return &model.GameState{
		TableID:         state.TableID,
		Players:         ts.convertPlayersToResponse(state.Players),
		CommunityCards:  ts.convertCardsToResponse(state.CommunityCards),
		Pot:            state.Pot,
		CurrentBet:     state.CurrentBet,
		CurrentPlayerID: state.CurrentPlayerID,
		Phase:          state.Phase,
		DealerPosition: int32(state.DealerPosition),
		SmallBlindPos:  int32(state.SmallBlindPos),
		BigBlindPos:    int32(state.BigBlindPos),
		IsGameActive:   state.IsGameActive,
	}
}

// 輔助方法：轉換玩家列表
func (ts *TableService) convertPlayersToResponse(players []*gameModel.Player) []*model.PlayerInfo {
	var result []*model.PlayerInfo
	for _, player := range players {
		result = append(result, &model.PlayerInfo{
			UserID:      player.UserID,
			Nickname:    player.Nickname,
			SeatIndex:   int32(player.SeatIndex),
			TokensCount: player.TokensCount,
			CurrentBet:  player.CurrentBet,
			IsActive:    player.IsActive,
			HasFolded:   player.HasFolded(),
			IsAllIn:     player.IsAllIn(),
			IsDealer:    player.IsDealer,
			IsSmallBlind: player.IsSmallBlind,
			IsBigBlind:  player.IsBigBlind,
			LastAction:  string(player.LastAction),
			// 手牌信息可能需要根據玩家身份進行過濾
			Hand:        ts.convertCardsToResponse(player.Hand),
		})
	}
	return result
}

// 輔助方法：轉換卡牌集合
func (ts *TableService) convertCardsToResponse(cards *gameModel.CardsCollection) []*model.Card {
	if cards == nil || cards.IsEmpty() {
		return nil
	}

	var result []*model.Card
	for _, card := range cards.Cards {
		result = append(result, &model.Card{
			Suit:  ts.convertSuitToResponse(card.Suit),
			Value: ts.convertValueToResponse(card.Value),
			ID:    card.ID,
		})
	}
	return result
}

// 輔助方法：轉換花色
func (ts *TableService) convertSuitToResponse(suit gameModel.CardSuit) model.CardSuit {
	switch suit {
	case gameModel.Club:
		return model.CardSuitClub
	case gameModel.Diamond:
		return model.CardSuitDiamond
	case gameModel.Heart:
		return model.CardSuitHeart
	case gameModel.Spade:
		return model.CardSuitSpade
	default:
		return model.CardSuitClub
	}
}

// 輔助方法：轉換點數
func (ts *TableService) convertValueToResponse(value gameModel.CardValue) model.CardValue {
	return model.CardValue(value)
}

// 輔助方法：轉換玩家動作
func (ts *TableService) convertToPlayerAction(action string) gameModel.PlayerAction {
	switch action {
	case "fold":
		return gameModel.ActionFold
	case "check":
		return gameModel.ActionCheck
	case "call":
		return gameModel.ActionCall
	case "raise":
		return gameModel.ActionRaise
	case "bet":
		return gameModel.ActionBet
	case "all_in":
		return gameModel.ActionAllIn
	default:
		return ""
	}
}

// scheduleTableCleanup 安排桌子清理
func (ts *TableService) scheduleTableCleanup(tableID string, delay time.Duration) {
	time.AfterFunc(delay, func() {
		ts.mutex.Lock()
		defer ts.mutex.Unlock()

		if table, exists := ts.tables[tableID]; exists {
			// 再次檢查桌子是否仍然為空
			if len(table.Players) == 0 {
				delete(ts.tables, tableID)
				// 可以選擇從數據庫中刪除或標記為不活躍
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					ts.repo.DeactivateTable(ctx, tableID)
				}()
			}
		}
	})
}

// GetTablesByStatus 根據狀態獲取桌子列表（用於管理）
func (ts *TableService) GetTablesByStatus(ctx context.Context, status model.TableStatus) ([]*model.TableInfo, error) {
	return ts.repo.GetTablesByStatus(ctx, status)
}

// CleanupInactiveTables 清理不活躍的桌子
func (ts *TableService) CleanupInactiveTables(ctx context.Context) error {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	var tablesToRemove []string
	for tableID, table := range ts.tables {
		// 檢查桌子是否長時間無活動
		if len(table.Players) == 0 && time.Since(table.CreatedAt) > 30*time.Minute {
			tablesToRemove = append(tablesToRemove, tableID)
		}
	}

	// 移除不活躍的桌子
	for _, tableID := range tablesToRemove {
		delete(ts.tables, tableID)
		if err := ts.repo.DeactivateTable(ctx, tableID); err != nil {
			fmt.Printf("Warning: failed to deactivate table %s in database: %v\n", tableID, err)
		}
	}

	return nil
}
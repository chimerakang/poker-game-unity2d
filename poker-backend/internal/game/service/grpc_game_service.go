package service

import (
	"context"
	"log"
	"sync"

	"poker-backend/api/proto/game"
	gameModel "poker-backend/internal/game/model"
	tableModel "poker-backend/internal/table/model"
	"poker-backend/internal/table/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GameServiceServer gRPC遊戲服務實現
type GameServiceServer struct {
	game.UnimplementedGameServiceServer
	tableService     *service.TableService
	eventBroadcaster *EventBroadcaster
	subscribers      map[string]map[string]chan *game.GameEvent // tableID -> userID -> channel
	subscribersMutex sync.RWMutex
}

// NewGameServiceServer 創建新的gRPC遊戲服務
func NewGameServiceServer(tableService *service.TableService) *GameServiceServer {
	return &GameServiceServer{
		tableService:     tableService,
		eventBroadcaster: NewEventBroadcaster(),
		subscribers:      make(map[string]map[string]chan *game.GameEvent),
		subscribersMutex: sync.RWMutex{},
	}
}

// JoinTable 加入遊戲桌
func (s *GameServiceServer) JoinTable(ctx context.Context, req *game.JoinTableRequest) (*game.JoinTableResponse, error) {
	// 轉換為內部請求格式
	joinReq := &tableModel.JoinTableRequest{
		TableID:     req.TableId,
		UserID:      req.UserId,
		Nickname:    "Player", // 這裡可能需要從用戶服務獲取
		BuyInAmount: req.BuyIn,
	}

	resp, err := s.tableService.JoinTable(ctx, joinReq)
	if err != nil {
		return &game.JoinTableResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	// 轉換遊戲狀態（只發送該玩家應該看到的卡片）
	var gameState *game.GameState
	if resp.GameState != nil {
		gameState = s.convertGameStateToProto(resp.GameState, req.UserId)
	}

	// 廣播玩家加入事件
	s.broadcastPlayerJoinedEvent(req.TableId, req.UserId)

	return &game.JoinTableResponse{
		Success:   resp.Success,
		Message:   resp.Message,
		GameState: gameState,
	}, nil
}

// LeaveTable 離開遊戲桌
func (s *GameServiceServer) LeaveTable(ctx context.Context, req *game.LeaveTableRequest) (*game.LeaveTableResponse, error) {
	// 轉換為內部請求格式
	leaveReq := &tableModel.LeaveTableRequest{
		TableID: req.TableId,
		UserID:  req.UserId,
	}

	resp, err := s.tableService.LeaveTable(ctx, leaveReq)
	if err != nil {
		return &game.LeaveTableResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	// 廣播玩家離開事件
	s.broadcastPlayerLeftEvent(req.TableId, req.UserId)

	// 清理該玩家的訂閱
	s.removeSubscriber(req.TableId, req.UserId)

	return &game.LeaveTableResponse{
		Success: resp.Success,
		Message: resp.Message,
	}, nil
}

// MakeMove 玩家行動
func (s *GameServiceServer) MakeMove(ctx context.Context, req *game.MakeMoveRequest) (*game.MakeMoveResponse, error) {
	// 轉換動作類型
	action := s.convertMoveTypeToAction(req.MoveType)
	if action == "" {
		return &game.MakeMoveResponse{
			Success: false,
			Message: "Invalid move type",
		}, nil
	}

	// 轉換為內部請求格式
	actionReq := &tableModel.PlayerActionRequest{
		TableID: req.TableId,
		UserID:  req.UserId,
		Action:  action,
		Amount:  req.Amount,
	}

	resp, err := s.tableService.PlayerAction(ctx, actionReq)
	if err != nil {
		return &game.MakeMoveResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	// 轉換遊戲狀態（只發送該玩家應該看到的卡片）
	var gameState *game.GameState
	if resp.GameState != nil {
		gameState = s.convertGameStateToProto(resp.GameState, req.UserId)
	}

	// 廣播玩家行動事件
	s.broadcastPlayerActionEvent(req.TableId, req.UserId, action, req.Amount)

	return &game.MakeMoveResponse{
		Success:   resp.Success,
		Message:   resp.Message,
		GameState: gameState,
	}, nil
}

// GetGameState 獲取遊戲狀態
func (s *GameServiceServer) GetGameState(ctx context.Context, req *game.GetGameStateRequest) (*game.GetGameStateResponse, error) {
	// 轉換為內部請求格式
	stateReq := &tableModel.GetGameStateRequest{
		TableID: req.TableId,
		UserID:  req.UserId,
	}

	resp, err := s.tableService.GetGameState(ctx, stateReq)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "Failed to get game state: %v", err)
	}

	// 轉換遊戲狀態（只發送該玩家應該看到的卡片）
	var gameState *game.GameState
	if resp.GameState != nil {
		gameState = s.convertGameStateToProto(resp.GameState, req.UserId)
	}

	return &game.GetGameStateResponse{
		GameState: gameState,
	}, nil
}

// StreamGameEvents 流式遊戲事件
func (s *GameServiceServer) StreamGameEvents(req *game.StreamGameEventsRequest, stream game.GameService_StreamGameEventsServer) error {
	log.Printf("Starting stream for user %s in table %s", req.UserId, req.TableId)

	// 創建事件通道
	eventChan := make(chan *game.GameEvent, 100)

	// 添加訂閱者
	s.addSubscriber(req.TableId, req.UserId, eventChan)
	defer s.removeSubscriber(req.TableId, req.UserId)

	// 發送歡迎事件
	welcomeEvent := &game.GameEvent{
		Type:      "connection_established",
		TableId:   req.TableId,
		PlayerId:  req.UserId,
		Timestamp: timestamppb.Now(),
	}

	if err := stream.Send(welcomeEvent); err != nil {
		log.Printf("Failed to send welcome event: %v", err)
		return err
	}

	// 監聽上下文取消和事件
	for {
		select {
		case <-stream.Context().Done():
			log.Printf("Stream ended for user %s in table %s", req.UserId, req.TableId)
			return stream.Context().Err()

		case event, ok := <-eventChan:
			if !ok {
				log.Printf("Event channel closed for user %s in table %s", req.UserId, req.TableId)
				return nil
			}

			if err := stream.Send(event); err != nil {
				log.Printf("Failed to send event to user %s: %v", req.UserId, err)
				return err
			}
		}
	}
}

// 輔助方法：添加訂閱者
func (s *GameServiceServer) addSubscriber(tableID, userID string, eventChan chan *game.GameEvent) {
	s.subscribersMutex.Lock()
	defer s.subscribersMutex.Unlock()

	if s.subscribers[tableID] == nil {
		s.subscribers[tableID] = make(map[string]chan *game.GameEvent)
	}
	s.subscribers[tableID][userID] = eventChan
}

// 輔助方法：移除訂閱者
func (s *GameServiceServer) removeSubscriber(tableID, userID string) {
	s.subscribersMutex.Lock()
	defer s.subscribersMutex.Unlock()

	if tableSubscribers, exists := s.subscribers[tableID]; exists {
		if eventChan, exists := tableSubscribers[userID]; exists {
			close(eventChan)
			delete(tableSubscribers, userID)
		}

		// 如果桌子沒有訂閱者了，刪除桌子
		if len(tableSubscribers) == 0 {
			delete(s.subscribers, tableID)
		}
	}
}

// 輔助方法：向桌子的所有玩家廣播事件
func (s *GameServiceServer) broadcastToTable(tableID string, event *game.GameEvent) {
	s.subscribersMutex.RLock()
	defer s.subscribersMutex.RUnlock()

	if tableSubscribers, exists := s.subscribers[tableID]; exists {
		for userID, eventChan := range tableSubscribers {
			select {
			case eventChan <- event:
				// 成功發送
			default:
				// 通道已滿，異步移除訂閱者
				go s.removeSubscriber(tableID, userID)
			}
		}
	}
}

// 輔助方法：廣播玩家加入事件
func (s *GameServiceServer) broadcastPlayerJoinedEvent(tableID, userID string) {
	event := &game.GameEvent{
		Type:      "player_joined",
		TableId:   tableID,
		PlayerId:  userID,
		Timestamp: timestamppb.Now(),
	}
	s.broadcastToTable(tableID, event)
}

// 輔助方法：廣播玩家離開事件
func (s *GameServiceServer) broadcastPlayerLeftEvent(tableID, userID string) {
	event := &game.GameEvent{
		Type:      "player_left",
		TableId:   tableID,
		PlayerId:  userID,
		Timestamp: timestamppb.Now(),
	}
	s.broadcastToTable(tableID, event)
}

// 輔助方法：廣播玩家行動事件
func (s *GameServiceServer) broadcastPlayerActionEvent(tableID, userID, action string, amount int32) {
	// 轉換為Any類型
	anyData, _ := anypb.New(&game.MakeMoveRequest{
		UserId:   userID,
		TableId:  tableID,
		MoveType: s.convertActionToMoveType(action),
		Amount:   amount,
	})

	event := &game.GameEvent{
		Type:      "player_action",
		TableId:   tableID,
		PlayerId:  userID,
		Data:      anyData,
		Timestamp: timestamppb.Now(),
	}
	s.broadcastToTable(tableID, event)
}

// 輔助方法：轉換遊戲狀態到Proto格式
func (s *GameServiceServer) convertGameStateToProto(state *tableModel.GameState, requestingUserID string) *game.GameState {
	if state == nil {
		return nil
	}

	// 轉換玩家
	var protoPlayers []*game.Player
	for _, player := range state.Players {
		// 安全性過濾：只有在 Showdown 階段或玩家自己的手牌才發送
		var playerHand []*game.Card
		isShowdown := state.Phase == gameModel.PhaseShowdown
		isOwnHand := player.UserID == requestingUserID

		if isShowdown || isOwnHand {
			// Showdown 階段或自己的手牌：顯示真實卡片
			playerHand = s.convertCardsToProto(player.Hand)
		} else {
			// 其他情況：不發送手牌（客戶端會顯示牌背）
			playerHand = nil
		}

		protoPlayer := &game.Player{
			UserId:      player.UserID,
			Nickname:    player.Nickname,
			Hand:        playerHand,
			TokensCount: player.TokensCount,
			CurrentBet:  player.CurrentBet,
			SeatNumber:  player.SeatIndex,
			LastMove:    player.LastAction,
			IsActive:    player.IsActive,
			HasFolded:   player.HasFolded,
			IsAllIn:     player.IsAllIn,
		}
		protoPlayers = append(protoPlayers, protoPlayer)
	}

	// 轉換遊戲階段
	protoPhase := s.convertGamePhaseToProto(state.Phase)

	return &game.GameState{
		TableId:           state.TableID,
		Players:           protoPlayers,
		CommunityCards:    s.convertCardsToProto(state.CommunityCards),
		Pot:               state.Pot,
		CurrentBet:        state.CurrentBet,
		CurrentPlayerId:   state.CurrentPlayerID,
		Phase:             protoPhase,
		DealerPosition:    state.DealerPosition,
		SmallBlindPosition: state.SmallBlindPos,
		BigBlindPosition:  state.BigBlindPos,
		IsGameActive:      state.IsGameActive,
	}
}

// 輔助方法：轉換卡牌到Proto格式
func (s *GameServiceServer) convertCardsToProto(cards []*tableModel.Card) []*game.Card {
	if cards == nil {
		return nil
	}

	var protoCards []*game.Card
	for _, card := range cards {
		protoCard := &game.Card{
			Suit:  s.convertSuitToProto(card.Suit),
			Value: s.convertValueToProto(card.Value),
			Id:    card.ID,
		}
		protoCards = append(protoCards, protoCard)
	}

	return protoCards
}

// 輔助方法：轉換花色到Proto格式
func (s *GameServiceServer) convertSuitToProto(suit tableModel.CardSuit) game.CardSuit {
	switch suit {
	case tableModel.CardSuitClub:
		return game.CardSuit_CLUB
	case tableModel.CardSuitDiamond:
		return game.CardSuit_DIAMOND
	case tableModel.CardSuitHeart:
		return game.CardSuit_HEART
	case tableModel.CardSuitSpade:
		return game.CardSuit_SPADE
	default:
		return game.CardSuit_CLUB
	}
}

// 輔助方法：轉換點數到Proto格式
func (s *GameServiceServer) convertValueToProto(value tableModel.CardValue) game.CardValue {
	switch value {
	case tableModel.CardValueTwo:
		return game.CardValue_TWO
	case tableModel.CardValueThree:
		return game.CardValue_THREE
	case tableModel.CardValueFour:
		return game.CardValue_FOUR
	case tableModel.CardValueFive:
		return game.CardValue_FIVE
	case tableModel.CardValueSix:
		return game.CardValue_SIX
	case tableModel.CardValueSeven:
		return game.CardValue_SEVEN
	case tableModel.CardValueEight:
		return game.CardValue_EIGHT
	case tableModel.CardValueNine:
		return game.CardValue_NINE
	case tableModel.CardValueTen:
		return game.CardValue_TEN
	case tableModel.CardValueJack:
		return game.CardValue_JACK
	case tableModel.CardValueQueen:
		return game.CardValue_QUEEN
	case tableModel.CardValueKing:
		return game.CardValue_KING
	case tableModel.CardValueAce:
		return game.CardValue_ACE
	default:
		return game.CardValue_UNKNOWN_VALUE
	}
}

// 輔助方法：轉換遊戲階段到Proto格式
func (s *GameServiceServer) convertGamePhaseToProto(phase gameModel.GamePhase) game.GamePhase {
	switch phase {
	case gameModel.PhaseWaiting:
		return game.GamePhase_WAITING
	case gameModel.PhasePreFlop:
		return game.GamePhase_PRE_FLOP
	case gameModel.PhaseFlop:
		return game.GamePhase_FLOP
	case gameModel.PhaseTurn:
		return game.GamePhase_TURN
	case gameModel.PhaseRiver:
		return game.GamePhase_RIVER
	case gameModel.PhaseShowdown:
		return game.GamePhase_SHOWDOWN
	default:
		return game.GamePhase_WAITING
	}
}

// 輔助方法：轉換動作類型
func (s *GameServiceServer) convertMoveTypeToAction(moveType game.MoveType) string {
	switch moveType {
	case game.MoveType_FOLD:
		return "fold"
	case game.MoveType_CHECK:
		return "check"
	case game.MoveType_CALL:
		return "call"
	case game.MoveType_RAISE:
		return "raise"
	case game.MoveType_ALL_IN:
		return "all_in"
	default:
		return ""
	}
}

// 輔助方法：轉換行動到動作類型
func (s *GameServiceServer) convertActionToMoveType(action string) game.MoveType {
	switch action {
	case "fold":
		return game.MoveType_FOLD
	case "check":
		return game.MoveType_CHECK
	case "call":
		return game.MoveType_CALL
	case "raise":
		return game.MoveType_RAISE
	case "all_in":
		return game.MoveType_ALL_IN
	default:
		return game.MoveType_FOLD
	}
}

// EventBroadcaster 事件廣播器
type EventBroadcaster struct {
	subscribers map[string]map[string]chan *game.GameEvent
	mutex       sync.RWMutex
}

// NewEventBroadcaster 創建事件廣播器
func NewEventBroadcaster() *EventBroadcaster {
	return &EventBroadcaster{
		subscribers: make(map[string]map[string]chan *game.GameEvent),
		mutex:       sync.RWMutex{},
	}
}

// Subscribe 訂閱桌子事件
func (eb *EventBroadcaster) Subscribe(tableID, userID string) <-chan *game.GameEvent {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	if eb.subscribers[tableID] == nil {
		eb.subscribers[tableID] = make(map[string]chan *game.GameEvent)
	}

	eventChan := make(chan *game.GameEvent, 100)
	eb.subscribers[tableID][userID] = eventChan

	return eventChan
}

// Unsubscribe 取消訂閱
func (eb *EventBroadcaster) Unsubscribe(tableID, userID string) {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	if tableSubscribers, exists := eb.subscribers[tableID]; exists {
		if eventChan, exists := tableSubscribers[userID]; exists {
			close(eventChan)
			delete(tableSubscribers, userID)
		}

		if len(tableSubscribers) == 0 {
			delete(eb.subscribers, tableID)
		}
	}
}

// Broadcast 廣播事件到桌子
func (eb *EventBroadcaster) Broadcast(tableID string, event *game.GameEvent) {
	eb.mutex.RLock()
	defer eb.mutex.RUnlock()

	if tableSubscribers, exists := eb.subscribers[tableID]; exists {
		for userID, eventChan := range tableSubscribers {
			select {
			case eventChan <- event:
				// 成功發送
			default:
				// 通道已滿，記錄但不阻塞
				log.Printf("Event channel full for user %s in table %s", userID, tableID)
			}
		}
	}
}
package handler

import (
	"context"
	"net/http"
	"strconv"

	"poker-backend/internal/table/model"
	"poker-backend/internal/table/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// TableHandler HTTP處理器
type TableHandler struct {
	service   *service.TableService
	validator *validator.Validate
}

// NewTableHandler 創建新的表格處理器
func NewTableHandler(service *service.TableService) *TableHandler {
	return &TableHandler{
		service:   service,
		validator: validator.New(),
	}
}

// CreateTable 創建遊戲桌
// @Summary 創建遊戲桌
// @Description 創建新的撲克遊戲桌
// @Tags tables
// @Accept json
// @Produce json
// @Param table body model.CreateTableRequest true "桌子信息"
// @Success 201 {object} model.CreateTableResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/v1/tables [post]
func (h *TableHandler) CreateTable(c *gin.Context) {
	var req model.CreateTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "INVALID_REQUEST",
			Message: "Invalid request format",
			Details: err.Error(),
		})
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "Validation failed",
			Details: err.Error(),
		})
		return
	}

	ctx := context.Background()
	resp, err := h.service.CreateTable(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Code:    "CREATE_TABLE_FAILED",
			Message: "Failed to create table",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// JoinTable 加入遊戲桌
// @Summary 加入遊戲桌
// @Description 玩家加入指定的遊戲桌
// @Tags tables
// @Accept json
// @Produce json
// @Param join body model.JoinTableRequest true "加入信息"
// @Success 200 {object} model.JoinTableResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/v1/tables/join [post]
func (h *TableHandler) JoinTable(c *gin.Context) {
	var req model.JoinTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "INVALID_REQUEST",
			Message: "Invalid request format",
			Details: err.Error(),
		})
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "Validation failed",
			Details: err.Error(),
		})
		return
	}

	ctx := context.Background()
	resp, err := h.service.JoinTable(ctx, &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "table not found" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "table is full" || err.Error() == "player already at table" {
			statusCode = http.StatusBadRequest
		}

		c.JSON(statusCode, model.ErrorResponse{
			Code:    "JOIN_TABLE_FAILED",
			Message: "Failed to join table",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// LeaveTable 離開遊戲桌
// @Summary 離開遊戲桌
// @Description 玩家離開當前遊戲桌
// @Tags tables
// @Accept json
// @Produce json
// @Param leave body model.LeaveTableRequest true "離開信息"
// @Success 200 {object} model.LeaveTableResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/v1/tables/leave [post]
func (h *TableHandler) LeaveTable(c *gin.Context) {
	var req model.LeaveTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "INVALID_REQUEST",
			Message: "Invalid request format",
			Details: err.Error(),
		})
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "Validation failed",
			Details: err.Error(),
		})
		return
	}

	ctx := context.Background()
	resp, err := h.service.LeaveTable(ctx, &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "table not found" {
			statusCode = http.StatusNotFound
		}

		c.JSON(statusCode, model.ErrorResponse{
			Code:    "LEAVE_TABLE_FAILED",
			Message: "Failed to leave table",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetTable 獲取遊戲桌信息
// @Summary 獲取遊戲桌信息
// @Description 獲取指定遊戲桌的詳細信息和遊戲狀態
// @Tags tables
// @Produce json
// @Param tableId path string true "桌子ID"
// @Param userId query string false "用戶ID"
// @Success 200 {object} model.GetTableResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/v1/tables/{tableId} [get]
func (h *TableHandler) GetTable(c *gin.Context) {
	tableID := c.Param("tableId")
	if tableID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "INVALID_REQUEST",
			Message: "Table ID is required",
		})
		return
	}

	req := model.GetTableRequest{
		TableID: tableID,
		UserID:  c.Query("userId"),
	}

	ctx := context.Background()
	resp, err := h.service.GetTable(ctx, &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "table not found" {
			statusCode = http.StatusNotFound
		}

		c.JSON(statusCode, model.ErrorResponse{
			Code:    "GET_TABLE_FAILED",
			Message: "Failed to get table",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ListTables 列出遊戲桌
// @Summary 列出遊戲桌
// @Description 獲取所有可用的遊戲桌列表
// @Tags tables
// @Produce json
// @Param maxPlayers query int false "最大玩家數"
// @Param minBlind query int false "最小盲注"
// @Param maxBlind query int false "最大盲注"
// @Param onlyAvailable query bool false "只顯示可加入的桌子"
// @Param page query int false "頁數"
// @Param pageSize query int false "每頁大小"
// @Success 200 {object} model.ListTablesResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/v1/tables [get]
func (h *TableHandler) ListTables(c *gin.Context) {
	req := model.ListTablesRequest{}

	if maxPlayers := c.Query("maxPlayers"); maxPlayers != "" {
		if val, err := strconv.ParseInt(maxPlayers, 10, 32); err == nil {
			req.MaxPlayers = int32(val)
		}
	}

	if minBlind := c.Query("minBlind"); minBlind != "" {
		if val, err := strconv.ParseInt(minBlind, 10, 32); err == nil {
			req.MinBlind = int32(val)
		}
	}

	if maxBlind := c.Query("maxBlind"); maxBlind != "" {
		if val, err := strconv.ParseInt(maxBlind, 10, 32); err == nil {
			req.MaxBlind = int32(val)
		}
	}

	if onlyAvailable := c.Query("onlyAvailable"); onlyAvailable == "true" {
		req.OnlyAvailable = true
	}

	if page := c.Query("page"); page != "" {
		if val, err := strconv.ParseInt(page, 10, 32); err == nil {
			req.Page = int32(val)
		}
	}

	if pageSize := c.Query("pageSize"); pageSize != "" {
		if val, err := strconv.ParseInt(pageSize, 10, 32); err == nil {
			req.PageSize = int32(val)
		}
	}

	ctx := context.Background()
	resp, err := h.service.ListTables(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Code:    "LIST_TABLES_FAILED",
			Message: "Failed to list tables",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// PlayerAction 處理玩家行動
// @Summary 玩家行動
// @Description 處理玩家的遊戲行動（fold, check, call, raise, bet, all_in）
// @Tags tables
// @Accept json
// @Produce json
// @Param action body model.PlayerActionRequest true "玩家行動"
// @Success 200 {object} model.PlayerActionResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/v1/tables/action [post]
func (h *TableHandler) PlayerAction(c *gin.Context) {
	var req model.PlayerActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "INVALID_REQUEST",
			Message: "Invalid request format",
			Details: err.Error(),
		})
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "Validation failed",
			Details: err.Error(),
		})
		return
	}

	ctx := context.Background()
	resp, err := h.service.PlayerAction(ctx, &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "table not found" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "not your turn" || err.Error() == "invalid action" {
			statusCode = http.StatusBadRequest
		}

		c.JSON(statusCode, model.ErrorResponse{
			Code:    "PLAYER_ACTION_FAILED",
			Message: "Failed to process player action",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetGameState 獲取遊戲狀態
// @Summary 獲取遊戲狀態
// @Description 獲取指定桌子的當前遊戲狀態
// @Tags tables
// @Produce json
// @Param tableId path string true "桌子ID"
// @Param userId query string false "用戶ID"
// @Success 200 {object} model.GetGameStateResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/v1/tables/{tableId}/state [get]
func (h *TableHandler) GetGameState(c *gin.Context) {
	tableID := c.Param("tableId")
	if tableID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "INVALID_REQUEST",
			Message: "Table ID is required",
		})
		return
	}

	req := model.GetGameStateRequest{
		TableID: tableID,
		UserID:  c.Query("userId"),
	}

	ctx := context.Background()
	resp, err := h.service.GetGameState(ctx, &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "table not found" {
			statusCode = http.StatusNotFound
		}

		c.JSON(statusCode, model.ErrorResponse{
			Code:    "GET_GAME_STATE_FAILED",
			Message: "Failed to get game state",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// RegisterRoutes 註冊所有路由
func (h *TableHandler) RegisterRoutes(router *gin.RouterGroup) {
	tables := router.Group("/tables")
	{
		// 桌子管理
		tables.POST("", h.CreateTable)
		tables.GET("", h.ListTables)
		tables.GET("/:tableId", h.GetTable)

		// 玩家操作
		tables.POST("/join", h.JoinTable)
		tables.POST("/leave", h.LeaveTable)
		tables.POST("/action", h.PlayerAction)

		// 遊戲狀態
		tables.GET("/:tableId/state", h.GetGameState)
	}
}

// WebSocketHandler WebSocket處理器
type WebSocketHandler struct {
	service *service.TableService
}

// NewWebSocketHandler 創建WebSocket處理器
func NewWebSocketHandler(service *service.TableService) *WebSocketHandler {
	return &WebSocketHandler{service: service}
}

// HandleWebSocket 處理WebSocket連接
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	// WebSocket升級和處理邏輯
	// 這裡需要使用gorilla/websocket或其他WebSocket庫
	// 暫時提供基本結構

	tableID := c.Query("tableId")
	userID := c.Query("userId")

	if tableID == "" || userID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Code:    "INVALID_REQUEST",
			Message: "Table ID and User ID are required",
		})
		return
	}

	// TODO: 實現WebSocket升級和消息處理
	c.JSON(http.StatusNotImplemented, model.ErrorResponse{
		Code:    "NOT_IMPLEMENTED",
		Message: "WebSocket handler not yet implemented",
	})
}

// EventBroadcaster 事件廣播器
type EventBroadcaster struct {
	// 存儲所有活躍的WebSocket連接
	connections map[string]map[string]chan *model.GameEvent // tableID -> userID -> channel
}

// NewEventBroadcaster 創建事件廣播器
func NewEventBroadcaster() *EventBroadcaster {
	return &EventBroadcaster{
		connections: make(map[string]map[string]chan *model.GameEvent),
	}
}

// BroadcastToTable 向桌子的所有玩家廣播事件
func (eb *EventBroadcaster) BroadcastToTable(tableID string, event *model.GameEvent) {
	if tableConnections, exists := eb.connections[tableID]; exists {
		for userID, ch := range tableConnections {
			select {
			case ch <- event:
				// 成功發送
			default:
				// 通道已滿或關閉，移除連接
				delete(tableConnections, userID)
			}
		}
	}
}

// BroadcastToPlayer 向特定玩家發送事件
func (eb *EventBroadcaster) BroadcastToPlayer(tableID, userID string, event *model.GameEvent) {
	if tableConnections, exists := eb.connections[tableID]; exists {
		if ch, exists := tableConnections[userID]; exists {
			select {
			case ch <- event:
				// 成功發送
			default:
				// 通道已滿或關閉，移除連接
				delete(tableConnections, userID)
			}
		}
	}
}
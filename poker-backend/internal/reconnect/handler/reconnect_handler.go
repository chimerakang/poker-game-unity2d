package handler

import (
	"context"
	"net/http"

	"poker-backend/internal/reconnect/model"
	"poker-backend/internal/reconnect/service"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// ReconnectHandler 重連 HTTP 處理器
type ReconnectHandler struct {
	service   *service.ReconnectService
	validator *validator.Validate
}

// NewReconnectHandler 創建新的重連處理器
func NewReconnectHandler(service *service.ReconnectService) *ReconnectHandler {
	return &ReconnectHandler{
		service:   service,
		validator: validator.New(),
	}
}

// ValidateToken 驗證重連 token
// @Summary 驗證重連 token
// @Description 驗證玩家的重連 token 是否有效
// @Tags reconnect
// @Accept json
// @Produce json
// @Param token body model.ValidateTokenRequest true "Token信息"
// @Success 200 {object} model.ValidateTokenResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/v1/reconnect/validate [post]
func (h *ReconnectHandler) ValidateToken(c *gin.Context) {
	var req model.ValidateTokenRequest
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
	resp, err := h.service.ValidateToken(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Code:    "VALIDATE_TOKEN_FAILED",
			Message: "Failed to validate token",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// RegisterRoutes 註冊所有路由
func (h *ReconnectHandler) RegisterRoutes(router *gin.RouterGroup) {
	reconnect := router.Group("/reconnect")
	{
		reconnect.POST("/validate", h.ValidateToken)
	}
}

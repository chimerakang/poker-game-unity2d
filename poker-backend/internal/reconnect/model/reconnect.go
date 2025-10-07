package model

// ValidateTokenRequest 驗證重連 token 請求
type ValidateTokenRequest struct {
	Token string `json:"token" binding:"required"`
}

// ValidateTokenResponse 驗證重連 token 回應
type ValidateTokenResponse struct {
	Valid   bool   `json:"valid"`
	UserID  string `json:"user_id,omitempty"`
	TableID string `json:"table_id,omitempty"`
	Message string `json:"message,omitempty"`
}

// ReconnectSession 重連會話資訊
type ReconnectSession struct {
	Token     string `json:"token"`
	UserID    string `json:"user_id"`
	TableID   string `json:"table_id"`
	CreatedAt int64  `json:"created_at"`
	ExpiresAt int64  `json:"expires_at"`
}

// ErrorResponse 錯誤回應
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

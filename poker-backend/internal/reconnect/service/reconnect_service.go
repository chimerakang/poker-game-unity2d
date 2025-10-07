package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"poker-backend/internal/reconnect/model"
)

// ReconnectService 重連服務
type ReconnectService struct {
	sessions      map[string]*model.ReconnectSession // token -> session
	userSessions  map[string]string                  // userID -> token
	mu            sync.RWMutex
	tokenDuration time.Duration // token 有效期限
}

// NewReconnectService 創建重連服務
func NewReconnectService() *ReconnectService {
	return &ReconnectService{
		sessions:      make(map[string]*model.ReconnectSession),
		userSessions:  make(map[string]string),
		tokenDuration: 15 * time.Minute, // 15分鐘有效期
	}
}

// GenerateToken 為玩家生成重連 token
func (s *ReconnectService) GenerateToken(ctx context.Context, userID, tableID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 如果用戶已有 token，先移除舊的
	if oldToken, exists := s.userSessions[userID]; exists {
		delete(s.sessions, oldToken)
	}

	// 生成新 token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	token := hex.EncodeToString(tokenBytes)

	// 創建會話
	now := time.Now().Unix()
	session := &model.ReconnectSession{
		Token:     token,
		UserID:    userID,
		TableID:   tableID,
		CreatedAt: now,
		ExpiresAt: now + int64(s.tokenDuration.Seconds()),
	}

	// 儲存
	s.sessions[token] = session
	s.userSessions[userID] = token

	return token, nil
}

// ValidateToken 驗證重連 token
func (s *ReconnectService) ValidateToken(ctx context.Context, req *model.ValidateTokenRequest) (*model.ValidateTokenResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, exists := s.sessions[req.Token]
	if !exists {
		return &model.ValidateTokenResponse{
			Valid:   false,
			Message: "Invalid token",
		}, nil
	}

	// 檢查是否過期
	now := time.Now().Unix()
	if now > session.ExpiresAt {
		// Token 已過期，清理
		s.mu.RUnlock()
		s.mu.Lock()
		delete(s.sessions, req.Token)
		delete(s.userSessions, session.UserID)
		s.mu.Unlock()
		s.mu.RLock()

		return &model.ValidateTokenResponse{
			Valid:   false,
			Message: "Token expired",
		}, nil
	}

	// Token 有效
	return &model.ValidateTokenResponse{
		Valid:   true,
		UserID:  session.UserID,
		TableID: session.TableID,
	}, nil
}

// RevokeToken 撤銷 token（玩家成功重連後）
func (s *ReconnectService) RevokeToken(ctx context.Context, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, exists := s.sessions[token]
	if !exists {
		return fmt.Errorf("token not found")
	}

	delete(s.sessions, token)
	delete(s.userSessions, session.UserID)

	return nil
}

// RevokeUserToken 撤銷用戶的所有 token
func (s *ReconnectService) RevokeUserToken(ctx context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	token, exists := s.userSessions[userID]
	if !exists {
		return nil // 用戶沒有 token
	}

	delete(s.sessions, token)
	delete(s.userSessions, userID)

	return nil
}

// CleanupExpiredTokens 清理過期的 token（定期執行）
func (s *ReconnectService) CleanupExpiredTokens() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().Unix()
	expiredTokens := []string{}

	for token, session := range s.sessions {
		if now > session.ExpiresAt {
			expiredTokens = append(expiredTokens, token)
		}
	}

	for _, token := range expiredTokens {
		session := s.sessions[token]
		delete(s.sessions, token)
		delete(s.userSessions, session.UserID)
	}
}

// StartCleanupWorker 啟動清理 worker（背景任務）
func (s *ReconnectService) StartCleanupWorker(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		for {
			select {
			case <-ticker.C:
				s.CleanupExpiredTokens()
			case <-ctx.Done():
				ticker.Stop()
				return
			}
		}
	}()
}

package service

import (
	"context"
	"fmt"
	"poker-backend/internal/auth/model"
	"poker-backend/internal/auth/repository"
	"poker-backend/internal/common/config"
	"poker-backend/internal/common/database"
	"poker-backend/pkg/jwt"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthService struct {
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	jwtManager  *jwt.Manager
	redis       *database.RedisDB
	config      *config.Config
}

type LoginResult struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
	User         *model.User
}

type RegisterInput struct {
	Username string
	Nickname string
	Email    string
	Password string
}

func NewAuthService(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	jwtManager *jwt.Manager,
	redis *database.RedisDB,
	config *config.Config,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		jwtManager:  jwtManager,
		redis:       redis,
		config:      config,
	}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	// Input validation
	if strings.TrimSpace(username) == "" {
		return nil, status.Errorf(codes.InvalidArgument, "username is required")
	}
	if strings.TrimSpace(password) == "" {
		return nil, status.Errorf(codes.InvalidArgument, "password is required")
	}

	// Get user by username
	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "invalid username or password")
	}

	// Check password
	if err := user.CheckPassword(password); err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid username or password")
	}

	// Generate token pair
	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Username)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate tokens")
	}

	// Store session in database
	session := &model.UserSession{
		UserID:       user.ID,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresAt:    tokenPair.ExpiresAt.Add(time.Duration(s.config.JWT.RefreshTokenExpire) * time.Second),
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create session")
	}

	// Cache user session in Redis for fast access
	sessionKey := fmt.Sprintf("session:%s", user.ID)
	sessionData := fmt.Sprintf("%s:%s", tokenPair.AccessToken, tokenPair.RefreshToken)
	if err := s.redis.Set(ctx, sessionKey, sessionData, time.Duration(s.config.JWT.AccessTokenExpire)*time.Second); err != nil {
		// Log error but don't fail the login
		fmt.Printf("Failed to cache session in Redis: %v\n", err)
	}

	return &LoginResult{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
		User:         user,
	}, nil
}

func (s *AuthService) Register(ctx context.Context, input *RegisterInput) (*LoginResult, error) {
	// Input validation
	if err := s.validateRegisterInput(input); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}

	// Check if username already exists
	usernameExists, err := s.userRepo.UsernameExists(ctx, input.Username)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to check username availability")
	}
	if usernameExists {
		return nil, status.Errorf(codes.AlreadyExists, "username already exists")
	}

	// Check if email already exists
	emailExists, err := s.userRepo.EmailExists(ctx, input.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to check email availability")
	}
	if emailExists {
		return nil, status.Errorf(codes.AlreadyExists, "email already exists")
	}

	// Create user
	user := &model.User{
		Username: input.Username,
		Nickname: input.Nickname,
		Email:    input.Email,
		Tokens:   int32(s.config.Game.DefaultTokens),
		XP:       0,
		IsActive: true,
	}

	if err := user.HashPassword(input.Password); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to hash password")
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create user")
	}

	// Generate token pair for automatic login
	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Username)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate tokens")
	}

	// Store session
	session := &model.UserSession{
		UserID:       user.ID,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresAt:    tokenPair.ExpiresAt.Add(time.Duration(s.config.JWT.RefreshTokenExpire) * time.Second),
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create session")
	}

	// Cache session in Redis
	sessionKey := fmt.Sprintf("session:%s", user.ID)
	sessionData := fmt.Sprintf("%s:%s", tokenPair.AccessToken, tokenPair.RefreshToken)
	if err := s.redis.Set(ctx, sessionKey, sessionData, time.Duration(s.config.JWT.AccessTokenExpire)*time.Second); err != nil {
		fmt.Printf("Failed to cache session in Redis: %v\n", err)
	}

	return &LoginResult{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
		User:         user,
	}, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*LoginResult, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, status.Errorf(codes.InvalidArgument, "refresh token is required")
	}

	// Validate refresh token
	claims, err := s.jwtManager.ValidateToken(refreshToken)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid refresh token")
	}

	// Check if session exists in database
	session, err := s.sessionRepo.GetByRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid or expired refresh token")
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found")
	}

	// Generate new token pair
	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Username)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate tokens")
	}

	// Update session with new refresh token
	session.RefreshToken = tokenPair.RefreshToken
	session.ExpiresAt = tokenPair.ExpiresAt.Add(time.Duration(s.config.JWT.RefreshTokenExpire) * time.Second)

	if err := s.sessionRepo.Delete(ctx, session.ID); err != nil {
		fmt.Printf("Failed to delete old session: %v\n", err)
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update session")
	}

	// Update Redis cache
	sessionKey := fmt.Sprintf("session:%s", user.ID)
	sessionData := fmt.Sprintf("%s:%s", tokenPair.AccessToken, tokenPair.RefreshToken)
	if err := s.redis.Set(ctx, sessionKey, sessionData, time.Duration(s.config.JWT.AccessTokenExpire)*time.Second); err != nil {
		fmt.Printf("Failed to update session in Redis: %v\n", err)
	}

	return &LoginResult{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
		User:         user,
	}, nil
}

func (s *AuthService) ValidateToken(ctx context.Context, accessToken string) (*model.User, error) {
	if strings.TrimSpace(accessToken) == "" {
		return nil, status.Errorf(codes.InvalidArgument, "access token is required")
	}

	// Validate token
	claims, err := s.jwtManager.ValidateToken(accessToken)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid or expired token")
	}

	// Check if user exists and is active
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found")
	}

	return user, nil
}

func (s *AuthService) Logout(ctx context.Context, accessToken string) error {
	if strings.TrimSpace(accessToken) == "" {
		return status.Errorf(codes.InvalidArgument, "access token is required")
	}

	// Extract user ID from token
	userID, err := s.jwtManager.ExtractUserID(accessToken)
	if err != nil {
		return status.Errorf(codes.Unauthenticated, "invalid token")
	}

	// Delete all sessions for the user
	if err := s.sessionRepo.DeleteByUserID(ctx, userID); err != nil {
		return status.Errorf(codes.Internal, "failed to logout user")
	}

	// Remove from Redis cache
	sessionKey := fmt.Sprintf("session:%s", userID)
	if err := s.redis.Del(ctx, sessionKey); err != nil {
		fmt.Printf("Failed to delete session from Redis: %v\n", err)
	}

	return nil
}

func (s *AuthService) validateRegisterInput(input *RegisterInput) error {
	if !model.IsValidUsername(input.Username) {
		return fmt.Errorf("username must be 3-50 characters long")
	}

	if strings.TrimSpace(input.Nickname) == "" {
		return fmt.Errorf("nickname is required")
	}

	if !model.IsValidEmail(input.Email) {
		return fmt.Errorf("invalid email format")
	}

	if !model.IsValidPassword(input.Password) {
		return fmt.Errorf("password must be at least 6 characters long")
	}

	return nil
}
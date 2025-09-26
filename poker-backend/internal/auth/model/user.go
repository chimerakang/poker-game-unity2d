package model

import (
	"time"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           string    `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	Nickname     string    `json:"nickname" db:"nickname"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Tokens       int32     `json:"tokens" db:"tokens"`
	XP           int32     `json:"xp" db:"xp"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type UserSession struct {
	ID           string    `json:"id" db:"id"`
	UserID       string    `json:"user_id" db:"user_id"`
	RefreshToken string    `json:"refresh_token" db:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type UserStats struct {
	UserID        string    `json:"user_id" db:"user_id"`
	GamesPlayed   int32     `json:"games_played" db:"games_played"`
	GamesWon      int32     `json:"games_won" db:"games_won"`
	TotalWinnings int32     `json:"total_winnings" db:"total_winnings"`
	TotalLosses   int32     `json:"total_losses" db:"total_losses"`
	BestHand      string    `json:"best_hand" db:"best_hand"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// HashPassword hashes the user's password using bcrypt
func (u *User) HashPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

// CheckPassword verifies the password against the hash
func (u *User) CheckPassword(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
}

// IsValidPassword checks if password meets requirements
func IsValidPassword(password string) bool {
	return len(password) >= 6 // Basic validation
}

// IsValidUsername checks if username meets requirements
func IsValidUsername(username string) bool {
	return len(username) >= 3 && len(username) <= 50
}

// IsValidEmail checks basic email format
func IsValidEmail(email string) bool {
	// Basic email validation - in production use a proper email validator
	return len(email) > 5 && len(email) <= 255
}
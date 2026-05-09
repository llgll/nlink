package domain

import "time"

// TokenStatus represents the status of a user token.
type TokenStatus int

const (
	TokenStatusExpired TokenStatus = 0
	TokenStatusActive  TokenStatus = 1
)

// UserToken represents a user token in the nl_user_token table.
type UserToken struct {
	ID        int64       `json:"id"`
	UserID    int64       `json:"user_id"`
	Token     string      `json:"token"`
	Status    TokenStatus `json:"status"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

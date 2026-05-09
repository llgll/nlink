package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/nlink/nlink-server/internal/domain"
)

// TokenRepository defines the interface for user token data access.
type TokenRepository interface {
	Create(ctx context.Context, token *domain.UserToken) error
	GetByID(ctx context.Context, id int64) (*domain.UserToken, error)
	GetByToken(ctx context.Context, token string) (*domain.UserToken, error)
	GetByUserID(ctx context.Context, userID int64) ([]*domain.UserToken, error)
	Update(ctx context.Context, token *domain.UserToken) error
	Delete(ctx context.Context, id int64) error
	DeleteByUserID(ctx context.Context, userID int64) error
}

// tokenRepo implements TokenRepository using MySQL.
type tokenRepo struct {
	db *DB
}

// NewTokenRepository creates a new TokenRepository backed by MySQL.
func NewTokenRepository(db *DB) TokenRepository {
	return &tokenRepo{db: db}
}

func (r *tokenRepo) Create(ctx context.Context, token *domain.UserToken) error {
	query := `INSERT INTO nl_user_token (user_id, token, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`

	now := time.Now()
	token.CreatedAt = now
	token.UpdatedAt = now

	result, err := r.db.ExecContext(ctx, query,
		token.UserID,
		token.Token,
		token.Status,
		token.CreatedAt,
		token.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create token: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	token.ID = id

	return nil
}

func (r *tokenRepo) GetByID(ctx context.Context, id int64) (*domain.UserToken, error) {
	query := `SELECT id, user_id, token, status, created_at, updated_at
		FROM nl_user_token WHERE id = ?`

	token := &domain.UserToken{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&token.ID,
		&token.UserID,
		&token.Token,
		&token.Status,
		&token.CreatedAt,
		&token.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get token by id: %w", err)
	}

	return token, nil
}

func (r *tokenRepo) GetByToken(ctx context.Context, tokenStr string) (*domain.UserToken, error) {
	query := `SELECT id, user_id, token, status, created_at, updated_at
		FROM nl_user_token WHERE token = ? AND status = ?`

	token := &domain.UserToken{}
	err := r.db.QueryRowContext(ctx, query, tokenStr, domain.TokenStatusActive).Scan(
		&token.ID,
		&token.UserID,
		&token.Token,
		&token.Status,
		&token.CreatedAt,
		&token.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get token by token string: %w", err)
	}

	return token, nil
}

func (r *tokenRepo) GetByUserID(ctx context.Context, userID int64) ([]*domain.UserToken, error) {
	query := `SELECT id, user_id, token, status, created_at, updated_at
		FROM nl_user_token WHERE user_id = ? ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tokens by user id: %w", err)
	}
	defer rows.Close()

	var tokens []*domain.UserToken
	for rows.Next() {
		token := &domain.UserToken{}
		if err := rows.Scan(
			&token.ID,
			&token.UserID,
			&token.Token,
			&token.Status,
			&token.CreatedAt,
			&token.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan token row: %w", err)
		}
		tokens = append(tokens, token)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating token rows: %w", err)
	}

	return tokens, nil
}

func (r *tokenRepo) Update(ctx context.Context, token *domain.UserToken) error {
	query := `UPDATE nl_user_token SET status = ?, updated_at = ?
		WHERE id = ?`

	token.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		token.Status,
		token.UpdatedAt,
		token.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update token: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("token not found: %d", token.ID)
	}

	return nil
}

func (r *tokenRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM nl_user_token WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("token not found: %d", id)
	}

	return nil
}

func (r *tokenRepo) DeleteByUserID(ctx context.Context, userID int64) error {
	query := `DELETE FROM nl_user_token WHERE user_id = ?`

	_, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete tokens by user id: %w", err)
	}

	return nil
}

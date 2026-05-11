package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/pkg/codegen"
)

// UserRepository defines the interface for user data access.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByCode(ctx context.Context, code string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, offset, limit int) ([]*domain.User, error)
}

// userRepo implements UserRepository using MySQL.
type userRepo struct {
	db *DB
}

// NewUserRepository creates a new UserRepository backed by MySQL.
func NewUserRepository(db *DB) UserRepository {
	return &userRepo{db: db}
}

const userSelectColumns = `id, user_code, email, password_hash, nickname, status, created_at, updated_at`

func (r *userRepo) scanUser(scanner interface {
	Scan(dest ...interface{}) error
}, user *domain.User) error {
	return scanner.Scan(
		&user.ID,
		&user.UserCode,
		&user.Email,
		&user.PasswordHash,
		&user.Nickname,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
}

func (r *userRepo) Create(ctx context.Context, user *domain.User) error {
	if user.UserCode == "" {
		user.UserCode = codegen.Generate(codegen.EntityUser)
	}

	query := `INSERT INTO nl_user (user_code, email, password_hash, nickname, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	result, err := r.db.ExecContext(ctx, query,
		user.UserCode,
		user.Email,
		user.PasswordHash,
		user.Nickname,
		user.Status,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	user.ID = id

	return nil
}

func (r *userRepo) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_user WHERE id = ?`, userSelectColumns)

	user := &domain.User{}
	err := r.scanUser(r.db.QueryRowContext(ctx, query, id), user)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return user, nil
}

func (r *userRepo) GetByCode(ctx context.Context, code string) (*domain.User, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_user WHERE user_code = ?`, userSelectColumns)

	user := &domain.User{}
	err := r.scanUser(r.db.QueryRowContext(ctx, query, code), user)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by code: %w", err)
	}

	return user, nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_user WHERE email = ?`, userSelectColumns)

	user := &domain.User{}
	err := r.scanUser(r.db.QueryRowContext(ctx, query, email), user)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return user, nil
}

func (r *userRepo) Update(ctx context.Context, user *domain.User) error {
	query := `UPDATE nl_user SET email = ?, password_hash = ?, nickname = ?, status = ?, updated_at = ?
		WHERE id = ?`

	user.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		user.Email,
		user.PasswordHash,
		user.Nickname,
		user.Status,
		user.UpdatedAt,
		user.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("user not found: %d", user.ID)
	}

	return nil
}

func (r *userRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM nl_user WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("user not found: %d", id)
	}

	return nil
}

func (r *userRepo) List(ctx context.Context, offset, limit int) ([]*domain.User, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_user ORDER BY id DESC LIMIT ? OFFSET ?`, userSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		user := &domain.User{}
		if err := r.scanUser(rows, user); err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating user rows: %w", err)
	}

	return users, nil
}

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/nlink/nlink-server/internal/domain"
)

// ConfigRepository defines the interface for server configuration data access.
type ConfigRepository interface {
	GetByKey(ctx context.Context, key string) (*domain.ServerConfig, error)
	GetAll(ctx context.Context) ([]*domain.ServerConfig, error)
	Set(ctx context.Context, config *domain.ServerConfig) error
	Delete(ctx context.Context, key string) error
}

// configRepo implements ConfigRepository using MySQL.
type configRepo struct {
	db *DB
}

// NewConfigRepository creates a new ConfigRepository backed by MySQL.
func NewConfigRepository(db *DB) ConfigRepository {
	return &configRepo{db: db}
}

func (r *configRepo) GetByKey(ctx context.Context, key string) (*domain.ServerConfig, error) {
	query := `SELECT id, config_key, config_value, description, updated_at
		FROM nl_server_config WHERE config_key = ?`

	config := &domain.ServerConfig{}
	err := r.db.QueryRowContext(ctx, query, key).Scan(
		&config.ID,
		&config.ConfigKey,
		&config.ConfigValue,
		&config.Description,
		&config.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get config by key: %w", err)
	}

	return config, nil
}

func (r *configRepo) GetAll(ctx context.Context) ([]*domain.ServerConfig, error) {
	query := `SELECT id, config_key, config_value, description, updated_at
		FROM nl_server_config ORDER BY config_key ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all configs: %w", err)
	}
	defer rows.Close()

	var configs []*domain.ServerConfig
	for rows.Next() {
		config := &domain.ServerConfig{}
		if err := rows.Scan(
			&config.ID,
			&config.ConfigKey,
			&config.ConfigValue,
			&config.Description,
			&config.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan config row: %w", err)
		}
		configs = append(configs, config)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating config rows: %w", err)
	}

	return configs, nil
}

func (r *configRepo) Set(ctx context.Context, config *domain.ServerConfig) error {
	query := `INSERT INTO nl_server_config (config_key, config_value, description, updated_at)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE config_value = VALUES(config_value),
		description = VALUES(description), updated_at = VALUES(updated_at)`

	config.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		config.ConfigKey,
		config.ConfigValue,
		config.Description,
		config.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to set config: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	config.ID = id

	return nil
}

func (r *configRepo) Delete(ctx context.Context, key string) error {
	query := `DELETE FROM nl_server_config WHERE config_key = ?`

	result, err := r.db.ExecContext(ctx, query, key)
	if err != nil {
		return fmt.Errorf("failed to delete config: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("config not found: %s", key)
	}

	return nil
}

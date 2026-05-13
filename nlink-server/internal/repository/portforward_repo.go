package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/pkg/codegen"
)

// PortForwardRepository defines the interface for port forwarding rule data access.
type PortForwardRepository interface {
	Create(ctx context.Context, rule *domain.PortForwardRule) error
	GetByID(ctx context.Context, id int64) (*domain.PortForwardRule, error)
	GetByCode(ctx context.Context, code string) (*domain.PortForwardRule, error)
	GetByUserID(ctx context.Context, userID int64) ([]*domain.PortForwardRule, error)
	GetByLocalDeviceCode(ctx context.Context, localDeviceCode string) ([]*domain.PortForwardRule, error)
	GetByTargetDeviceCode(ctx context.Context, targetDeviceCode string) ([]*domain.PortForwardRule, error)
	Update(ctx context.Context, rule *domain.PortForwardRule) error
	Delete(ctx context.Context, id int64) error
	ListEnabled(ctx context.Context) ([]*domain.PortForwardRule, error)
}

// portForwardRepo implements PortForwardRepository using MySQL.
type portForwardRepo struct {
	db *DB
}

// NewPortForwardRepository creates a new PortForwardRepository backed by MySQL.
func NewPortForwardRepository(db *DB) PortForwardRepository {
	return &portForwardRepo{db: db}
}

const portForwardSelectColumns = `id, rule_code, user_id, rule_name, local_device_code, target_device_code,
	protocol, local_port, target_port, status, created_at, updated_at, deleted_at`

func (r *portForwardRepo) scanRule(scanner interface {
	Scan(dest ...interface{}) error
}, rule *domain.PortForwardRule) error {
	return scanner.Scan(
		&rule.ID,
		&rule.RuleCode,
		&rule.UserID,
		&rule.RuleName,
		&rule.LocalDeviceCode,
		&rule.TargetDeviceCode,
		&rule.Protocol,
		&rule.LocalPort,
		&rule.TargetPort,
		&rule.Status,
		&rule.CreatedAt,
		&rule.UpdatedAt,
		&rule.DeletedAt,
	)
}

func (r *portForwardRepo) Create(ctx context.Context, rule *domain.PortForwardRule) error {
	if rule.RuleCode == "" {
		rule.RuleCode = codegen.Generate(codegen.EntityPortForward)
	}

	query := `INSERT INTO nl_port_forward_rules (rule_code, user_id, rule_name, local_device_code, target_device_code,
		protocol, local_port, target_port, status, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	now := time.Now()
	rule.CreatedAt = now
	rule.UpdatedAt = now

	result, err := r.db.ExecContext(ctx, query,
		rule.RuleCode,
		rule.UserID,
		rule.RuleName,
		rule.LocalDeviceCode,
		rule.TargetDeviceCode,
		rule.Protocol,
		rule.LocalPort,
		rule.TargetPort,
		rule.Status,
		rule.CreatedAt,
		rule.UpdatedAt,
		rule.DeletedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create port forward rule: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	rule.ID = id

	return nil
}

func (r *portForwardRepo) GetByID(ctx context.Context, id int64) (*domain.PortForwardRule, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_port_forward_rules WHERE id = ? AND deleted_at IS NULL`, portForwardSelectColumns)

	rule := &domain.PortForwardRule{}
	err := r.scanRule(r.db.QueryRowContext(ctx, query, id), rule)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get port forward rule by id: %w", err)
	}

	return rule, nil
}

func (r *portForwardRepo) GetByCode(ctx context.Context, code string) (*domain.PortForwardRule, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_port_forward_rules WHERE rule_code = ? AND deleted_at IS NULL`, portForwardSelectColumns)

	rule := &domain.PortForwardRule{}
	err := r.scanRule(r.db.QueryRowContext(ctx, query, code), rule)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get port forward rule by code: %w", err)
	}

	return rule, nil
}

func (r *portForwardRepo) GetByUserID(ctx context.Context, userID int64) ([]*domain.PortForwardRule, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_port_forward_rules WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at DESC`, portForwardSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get port forward rules by user id: %w", err)
	}
	defer rows.Close()

	return r.scanRows(rows)
}

func (r *portForwardRepo) GetByLocalDeviceCode(ctx context.Context, localDeviceCode string) ([]*domain.PortForwardRule, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_port_forward_rules WHERE local_device_code = ? AND deleted_at IS NULL ORDER BY created_at DESC`, portForwardSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, localDeviceCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get port forward rules by local device code: %w", err)
	}
	defer rows.Close()

	return r.scanRows(rows)
}

func (r *portForwardRepo) GetByTargetDeviceCode(ctx context.Context, targetDeviceCode string) ([]*domain.PortForwardRule, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_port_forward_rules WHERE target_device_code = ? AND deleted_at IS NULL ORDER BY created_at DESC`, portForwardSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, targetDeviceCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get port forward rules by target device code: %w", err)
	}
	defer rows.Close()

	return r.scanRows(rows)
}

func (r *portForwardRepo) Update(ctx context.Context, rule *domain.PortForwardRule) error {
	query := `UPDATE nl_port_forward_rules SET rule_name = ?, local_device_code = ?, target_device_code = ?,
		protocol = ?, local_port = ?, target_port = ?, status = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`

	rule.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		rule.RuleName,
		rule.LocalDeviceCode,
		rule.TargetDeviceCode,
		rule.Protocol,
		rule.LocalPort,
		rule.TargetPort,
		rule.Status,
		rule.UpdatedAt,
		rule.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update port forward rule: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("port forward rule not found: %d", rule.ID)
	}

	return nil
}

func (r *portForwardRepo) Delete(ctx context.Context, id int64) error {
	query := `UPDATE nl_port_forward_rules SET deleted_at = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`

	now := time.Now()

	result, err := r.db.ExecContext(ctx, query, now, now, id)
	if err != nil {
		return fmt.Errorf("failed to delete port forward rule: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("port forward rule not found: %d", id)
	}

	return nil
}

func (r *portForwardRepo) ListEnabled(ctx context.Context) ([]*domain.PortForwardRule, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_port_forward_rules WHERE status = ? AND deleted_at IS NULL ORDER BY created_at DESC`, portForwardSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, domain.PortForwardStatusEnabled)
	if err != nil {
		return nil, fmt.Errorf("failed to list enabled port forward rules: %w", err)
	}
	defer rows.Close()

	return r.scanRows(rows)
}

// scanRows scans all rows from the result set into a slice of PortForwardRule.
func (r *portForwardRepo) scanRows(rows *sql.Rows) ([]*domain.PortForwardRule, error) {
	var rules []*domain.PortForwardRule
	for rows.Next() {
		rule := &domain.PortForwardRule{}
		if err := r.scanRule(rows, rule); err != nil {
			return nil, fmt.Errorf("failed to scan port forward rule row: %w", err)
		}
		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating port forward rule rows: %w", err)
	}

	return rules, nil
}

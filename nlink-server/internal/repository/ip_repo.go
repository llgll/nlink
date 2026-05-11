package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/pkg/codegen"
)

// IPAllocationRepository defines the interface for IP allocation data access.
type IPAllocationRepository interface {
	Create(ctx context.Context, alloc *domain.IPAllocation) error
	GetByID(ctx context.Context, id int64) (*domain.IPAllocation, error)
	GetByCode(ctx context.Context, code string) (*domain.IPAllocation, error)
	GetByDeviceID(ctx context.Context, deviceID int64) (*domain.IPAllocation, error)
	GetByVirtualIP(ctx context.Context, virtualIP string) (*domain.IPAllocation, error)
	GetByUserID(ctx context.Context, userID int64) ([]*domain.IPAllocation, error)
	Update(ctx context.Context, alloc *domain.IPAllocation) error
	Delete(ctx context.Context, id int64) error
	ReleaseIP(ctx context.Context, id int64) error
	ListAllocated(ctx context.Context) ([]*domain.IPAllocation, error)
}

// ipAllocRepo implements IPAllocationRepository using MySQL.
type ipAllocRepo struct {
	db *DB
}

// NewIPAllocationRepository creates a new IPAllocationRepository backed by MySQL.
func NewIPAllocationRepository(db *DB) IPAllocationRepository {
	return &ipAllocRepo{db: db}
}

const ipAllocSelectColumns = `id, alloc_code, device_id, user_id, virtual_ip, subnet, status, bound_at, released_at, created_at, updated_at`

func (r *ipAllocRepo) scanAlloc(scanner interface {
	Scan(dest ...interface{}) error
}, alloc *domain.IPAllocation) error {
	return scanner.Scan(
		&alloc.ID,
		&alloc.AllocCode,
		&alloc.DeviceID,
		&alloc.UserID,
		&alloc.VirtualIP,
		&alloc.Subnet,
		&alloc.Status,
		&alloc.BoundAt,
		&alloc.ReleasedAt,
		&alloc.CreatedAt,
		&alloc.UpdatedAt,
	)
}

func (r *ipAllocRepo) Create(ctx context.Context, alloc *domain.IPAllocation) error {
	if alloc.AllocCode == "" {
		alloc.AllocCode = codegen.Generate(codegen.EntityIPAllocation)
	}

	query := `INSERT INTO nl_ip_alloc (alloc_code, device_id, user_id, virtual_ip, subnet, status, bound_at, released_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	now := time.Now()
	alloc.CreatedAt = now
	alloc.UpdatedAt = now

	result, err := r.db.ExecContext(ctx, query,
		alloc.AllocCode,
		alloc.DeviceID,
		alloc.UserID,
		alloc.VirtualIP,
		alloc.Subnet,
		alloc.Status,
		alloc.BoundAt,
		alloc.ReleasedAt,
		alloc.CreatedAt,
		alloc.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create ip allocation: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	alloc.ID = id

	return nil
}

func (r *ipAllocRepo) GetByID(ctx context.Context, id int64) (*domain.IPAllocation, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_ip_alloc WHERE id = ?`, ipAllocSelectColumns)

	alloc := &domain.IPAllocation{}
	err := r.scanAlloc(r.db.QueryRowContext(ctx, query, id), alloc)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get ip allocation by id: %w", err)
	}

	return alloc, nil
}

func (r *ipAllocRepo) GetByCode(ctx context.Context, code string) (*domain.IPAllocation, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_ip_alloc WHERE alloc_code = ?`, ipAllocSelectColumns)

	alloc := &domain.IPAllocation{}
	err := r.scanAlloc(r.db.QueryRowContext(ctx, query, code), alloc)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get ip allocation by code: %w", err)
	}

	return alloc, nil
}

func (r *ipAllocRepo) GetByDeviceID(ctx context.Context, deviceID int64) (*domain.IPAllocation, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_ip_alloc WHERE device_id = ? AND status = ?`, ipAllocSelectColumns)

	alloc := &domain.IPAllocation{}
	err := r.scanAlloc(r.db.QueryRowContext(ctx, query, deviceID, domain.IPAllocStatusAllocated), alloc)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get ip allocation by device id: %w", err)
	}

	return alloc, nil
}

func (r *ipAllocRepo) GetByVirtualIP(ctx context.Context, virtualIP string) (*domain.IPAllocation, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_ip_alloc WHERE virtual_ip = ? AND status = ?`, ipAllocSelectColumns)

	alloc := &domain.IPAllocation{}
	err := r.scanAlloc(r.db.QueryRowContext(ctx, query, virtualIP, domain.IPAllocStatusAllocated), alloc)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get ip allocation by virtual ip: %w", err)
	}

	return alloc, nil
}

func (r *ipAllocRepo) GetByUserID(ctx context.Context, userID int64) ([]*domain.IPAllocation, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_ip_alloc WHERE user_id = ? ORDER BY created_at DESC`, ipAllocSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get ip allocations by user id: %w", err)
	}
	defer rows.Close()

	var allocs []*domain.IPAllocation
	for rows.Next() {
		alloc := &domain.IPAllocation{}
		if err := r.scanAlloc(rows, alloc); err != nil {
			return nil, fmt.Errorf("failed to scan ip allocation row: %w", err)
		}
		allocs = append(allocs, alloc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating ip allocation rows: %w", err)
	}

	return allocs, nil
}

func (r *ipAllocRepo) Update(ctx context.Context, alloc *domain.IPAllocation) error {
	query := `UPDATE nl_ip_alloc SET device_id = ?, user_id = ?, virtual_ip = ?, subnet = ?,
		status = ?, bound_at = ?, released_at = ?, updated_at = ?
		WHERE id = ?`

	alloc.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		alloc.DeviceID,
		alloc.UserID,
		alloc.VirtualIP,
		alloc.Subnet,
		alloc.Status,
		alloc.BoundAt,
		alloc.ReleasedAt,
		alloc.UpdatedAt,
		alloc.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update ip allocation: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("ip allocation not found: %d", alloc.ID)
	}

	return nil
}

func (r *ipAllocRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM nl_ip_alloc WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete ip allocation: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("ip allocation not found: %d", id)
	}

	return nil
}

func (r *ipAllocRepo) ReleaseIP(ctx context.Context, id int64) error {
	query := `UPDATE nl_ip_alloc SET status = ?, released_at = ?, updated_at = ?
		WHERE id = ? AND status = ?`

	now := time.Now()

	result, err := r.db.ExecContext(ctx, query,
		domain.IPAllocStatusReleased,
		now,
		now,
		id,
		domain.IPAllocStatusAllocated,
	)
	if err != nil {
		return fmt.Errorf("failed to release ip: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("ip allocation not found or already released: %d", id)
	}

	return nil
}

func (r *ipAllocRepo) ListAllocated(ctx context.Context) ([]*domain.IPAllocation, error) {
	query := fmt.Sprintf(`SELECT %s FROM nl_ip_alloc WHERE status = ? ORDER BY bound_at DESC`, ipAllocSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, domain.IPAllocStatusAllocated)
	if err != nil {
		return nil, fmt.Errorf("failed to list allocated ips: %w", err)
	}
	defer rows.Close()

	var allocs []*domain.IPAllocation
	for rows.Next() {
		alloc := &domain.IPAllocation{}
		if err := r.scanAlloc(rows, alloc); err != nil {
			return nil, fmt.Errorf("failed to scan ip allocation row: %w", err)
		}
		allocs = append(allocs, alloc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating ip allocation rows: %w", err)
	}

	return allocs, nil
}

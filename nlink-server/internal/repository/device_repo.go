package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/nlink/nlink-server/internal/domain"
)

// DeviceRepository defines the interface for device data access.
type DeviceRepository interface {
	Create(ctx context.Context, device *domain.Device) error
	GetByID(ctx context.Context, id int64) (*domain.Device, error)
	GetByDeviceID(ctx context.Context, deviceID string) (*domain.Device, error)
	GetByUserID(ctx context.Context, userID int64) ([]*domain.Device, error)
	Update(ctx context.Context, device *domain.Device) error
	Delete(ctx context.Context, id int64) error
	UpdateHeartbeat(ctx context.Context, deviceID string, deviceName string, ip string, publicIP string, publicPort int, ipv6 string) error
	ListByStatus(ctx context.Context, status domain.DeviceStatus) ([]*domain.Device, error)
	ListByVirtualIP(ctx context.Context) ([]*domain.Device, error)
}

// deviceRepo implements DeviceRepository using MySQL.
type deviceRepo struct {
	db *DB
}

// NewDeviceRepository creates a new DeviceRepository backed by MySQL.
func NewDeviceRepository(db *DB) DeviceRepository {
	return &deviceRepo{db: db}
}

func (r *deviceRepo) Create(ctx context.Context, device *domain.Device) error {
	query := `INSERT INTO nl_device (user_id, device_id, device_name, group_name, status,
		virtual_ip, lan_ip, lan_subnet, public_ip, public_port, nat_type,
		last_heartbeat, client_version, os_type, ipv6, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	now := time.Now()
	device.CreatedAt = now
	device.UpdatedAt = now

	result, err := r.db.ExecContext(ctx, query,
		device.UserID,
		device.DeviceID,
		device.DeviceName,
		device.GroupName,
		device.Status,
		device.VirtualIP,
		device.LanIP,
		device.LanSubnet,
		device.PublicIP,
		device.PublicPort,
		device.NatType,
		device.LastHeartbeat,
		device.ClientVersion,
		device.OSType,
		device.IPv6,
		device.CreatedAt,
		device.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create device: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	device.ID = id

	return nil
}

func (r *deviceRepo) GetByID(ctx context.Context, id int64) (*domain.Device, error) {
	query := `SELECT id, user_id, device_id, device_name, group_name, status,
		virtual_ip, lan_ip, lan_subnet, public_ip, public_port, nat_type,
		last_heartbeat, client_version, os_type, ipv6, created_at, updated_at
		FROM nl_device WHERE id = ?`

	device := &domain.Device{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&device.ID,
		&device.UserID,
		&device.DeviceID,
		&device.DeviceName,
		&device.GroupName,
		&device.Status,
		&device.VirtualIP,
		&device.LanIP,
		&device.LanSubnet,
		&device.PublicIP,
		&device.PublicPort,
		&device.NatType,
		&device.LastHeartbeat,
		&device.ClientVersion,
		&device.OSType,
		&device.IPv6,
		&device.CreatedAt,
		&device.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get device by id: %w", err)
	}

	return device, nil
}

func (r *deviceRepo) GetByDeviceID(ctx context.Context, deviceID string) (*domain.Device, error) {
	query := `SELECT id, user_id, device_id, device_name, group_name, status,
		virtual_ip, lan_ip, lan_subnet, public_ip, public_port, nat_type,
		last_heartbeat, client_version, os_type, ipv6, created_at, updated_at
		FROM nl_device WHERE device_id = ?`

	device := &domain.Device{}
	err := r.db.QueryRowContext(ctx, query, deviceID).Scan(
		&device.ID,
		&device.UserID,
		&device.DeviceID,
		&device.DeviceName,
		&device.GroupName,
		&device.Status,
		&device.VirtualIP,
		&device.LanIP,
		&device.LanSubnet,
		&device.PublicIP,
		&device.PublicPort,
		&device.NatType,
		&device.LastHeartbeat,
		&device.ClientVersion,
		&device.OSType,
		&device.IPv6,
		&device.CreatedAt,
		&device.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get device by device_id: %w", err)
	}

	return device, nil
}

func (r *deviceRepo) GetByUserID(ctx context.Context, userID int64) ([]*domain.Device, error) {
	query := `SELECT id, user_id, device_id, device_name, group_name, status,
		virtual_ip, lan_ip, lan_subnet, public_ip, public_port, nat_type,
		last_heartbeat, client_version, os_type, ipv6, created_at, updated_at
		FROM nl_device WHERE user_id = ? ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get devices by user id: %w", err)
	}
	defer rows.Close()

	var devices []*domain.Device
	for rows.Next() {
		device := &domain.Device{}
		if err := rows.Scan(
			&device.ID,
			&device.UserID,
			&device.DeviceID,
			&device.DeviceName,
			&device.GroupName,
			&device.Status,
			&device.VirtualIP,
			&device.LanIP,
			&device.LanSubnet,
			&device.PublicIP,
			&device.PublicPort,
			&device.NatType,
			&device.LastHeartbeat,
			&device.ClientVersion,
			&device.OSType,
			&device.IPv6,
			&device.CreatedAt,
			&device.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan device row: %w", err)
		}
		devices = append(devices, device)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating device rows: %w", err)
	}

	return devices, nil
}

func (r *deviceRepo) Update(ctx context.Context, device *domain.Device) error {
	query := `UPDATE nl_device SET user_id = ?, device_id = ?, device_name = ?, group_name = ?,
		status = ?, virtual_ip = ?, lan_ip = ?, lan_subnet = ?, public_ip = ?, public_port = ?,
		nat_type = ?, last_heartbeat = ?, client_version = ?, os_type = ?, ipv6 = ?, updated_at = ?
		WHERE id = ?`

	device.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		device.UserID,
		device.DeviceID,
		device.DeviceName,
		device.GroupName,
		device.Status,
		device.VirtualIP,
		device.LanIP,
		device.LanSubnet,
		device.PublicIP,
		device.PublicPort,
		device.NatType,
		device.LastHeartbeat,
		device.ClientVersion,
		device.OSType,
		device.IPv6,
		device.UpdatedAt,
		device.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update device: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("device not found: %d", device.ID)
	}

	return nil
}

func (r *deviceRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM nl_device WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete device: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("device not found: %d", id)
	}

	return nil
}

func (r *deviceRepo) UpdateHeartbeat(ctx context.Context, deviceID string, deviceName string, ip string, publicIP string, publicPort int, ipv6 string) error {
	query := `UPDATE nl_device SET device_name = COALESCE(NULLIF(?, ''), device_name),
		lan_ip = ?, public_ip = ?, public_port = ?,
		ipv6 = COALESCE(NULLIF(?, ''), ipv6),
		last_heartbeat = ?, updated_at = ?, status = ?
		WHERE device_id = ?`

	now := time.Now()

	result, err := r.db.ExecContext(ctx, query,
		deviceName,
		ip,
		publicIP,
		publicPort,
		ipv6,
		now,
		now,
		domain.DeviceStatusOnline,
		deviceID,
	)
	if err != nil {
		return fmt.Errorf("failed to update device heartbeat: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("device not found: %s", deviceID)
	}

	return nil
}

func (r *deviceRepo) ListByStatus(ctx context.Context, status domain.DeviceStatus) ([]*domain.Device, error) {
	query := `SELECT id, user_id, device_id, device_name, group_name, status,
		virtual_ip, lan_ip, lan_subnet, public_ip, public_port, nat_type,
		last_heartbeat, client_version, os_type, ipv6, created_at, updated_at
		FROM nl_device WHERE status = ? ORDER BY last_heartbeat DESC`

	rows, err := r.db.QueryContext(ctx, query, status)
	if err != nil {
		return nil, fmt.Errorf("failed to list devices by status: %w", err)
	}
	defer rows.Close()

	var devices []*domain.Device
	for rows.Next() {
		device := &domain.Device{}
		if err := rows.Scan(
			&device.ID,
			&device.UserID,
			&device.DeviceID,
			&device.DeviceName,
			&device.GroupName,
			&device.Status,
			&device.VirtualIP,
			&device.LanIP,
			&device.LanSubnet,
			&device.PublicIP,
			&device.PublicPort,
			&device.NatType,
			&device.LastHeartbeat,
			&device.ClientVersion,
			&device.OSType,
			&device.IPv6,
			&device.CreatedAt,
			&device.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan device row: %w", err)
		}
		devices = append(devices, device)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating device rows: %w", err)
	}

	return devices, nil
}

func (r *deviceRepo) ListByVirtualIP(ctx context.Context) ([]*domain.Device, error) {
	query := `SELECT id, user_id, device_id, device_name, group_name, status,
		virtual_ip, lan_ip, lan_subnet, public_ip, public_port, nat_type,
		last_heartbeat, client_version, os_type, ipv6, created_at, updated_at
		FROM nl_device WHERE virtual_ip IS NOT NULL AND virtual_ip != '' ORDER BY id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list devices by virtual_ip: %w", err)
	}
	defer rows.Close()

	var devices []*domain.Device
	for rows.Next() {
		device := &domain.Device{}
		if err := rows.Scan(
			&device.ID,
			&device.UserID,
			&device.DeviceID,
			&device.DeviceName,
			&device.GroupName,
			&device.Status,
			&device.VirtualIP,
			&device.LanIP,
			&device.LanSubnet,
			&device.PublicIP,
			&device.PublicPort,
			&device.NatType,
			&device.LastHeartbeat,
			&device.ClientVersion,
			&device.OSType,
			&device.IPv6,
			&device.CreatedAt,
			&device.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan device row: %w", err)
		}
		devices = append(devices, device)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating device rows: %w", err)
	}

	return devices, nil
}

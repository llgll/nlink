package domain

import (
	"database/sql"
	"time"
)

// DeviceStatus represents the online/offline status of a device.
type DeviceStatus int

const (
	DeviceStatusOffline DeviceStatus = 0
	DeviceStatusOnline  DeviceStatus = 1
)

// Device represents a device in the nl_device table.
type Device struct {
	ID            int64          `json:"id"`
	DeviceCode    string         `json:"device_code"`
	UserID        int64          `json:"user_id"`
	DeviceKey     string         `json:"device_key"`
	DeviceName    string         `json:"device_name"`
	GroupName     string         `json:"group_name"`
	Status        DeviceStatus   `json:"status"`
	VirtualIP     sql.NullString `json:"virtual_ip"`
	LanIP         sql.NullString `json:"lan_ip"`
	LanSubnet     sql.NullString `json:"lan_subnet"`
	PublicIP      sql.NullString `json:"public_ip"`
	PublicPort    sql.NullInt64  `json:"public_port"`
	NatType       sql.NullString `json:"nat_type"`
	LastHeartbeat sql.NullTime   `json:"last_heartbeat"`
	ClientVersion sql.NullString `json:"client_version"`
	OSType        sql.NullInt64  `json:"os_type"`
	IPv6          sql.NullString `json:"ipv6"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

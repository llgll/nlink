package domain

import (
	"database/sql"
	"time"
)

// IPAllocStatus represents the status of an IP allocation.
type IPAllocStatus int

const (
	IPAllocStatusReleased  IPAllocStatus = 0
	IPAllocStatusAllocated IPAllocStatus = 1
)

// IPAllocation represents an IP allocation record in the nl_ip_alloc table.
type IPAllocation struct {
	ID         int64         `json:"id"`
	AllocCode  string        `json:"alloc_code"`
	DeviceID   int64         `json:"device_id"`
	UserID     int64         `json:"user_id"`
	VirtualIP  string        `json:"virtual_ip"`
	Subnet     string        `json:"subnet"`
	Status     IPAllocStatus `json:"status"`
	BoundAt    sql.NullTime  `json:"bound_at"`
	ReleasedAt sql.NullTime  `json:"released_at"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
}

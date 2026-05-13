package domain

import "time"

// PortForwardStatus represents the status of a port forwarding rule.
// PortForwardStatus 表示端口转发规则的状态。
type PortForwardStatus int

const (
	// PortForwardStatusDisabled indicates the rule is disabled and not active.
	// PortForwardStatusDisabled 表示规则已禁用，未生效。
	PortForwardStatusDisabled PortForwardStatus = 0
	// PortForwardStatusEnabled indicates the rule is enabled and active.
	// PortForwardStatusEnabled 表示规则已启用，正在生效。
	PortForwardStatusEnabled PortForwardStatus = 1
)

// PortForwardRule represents a port forwarding rule in the nl_port_forward_rules table.
// PortForwardRule 表示 nl_port_forward_rules 表中的一条端口转发规则。
type PortForwardRule struct {
	// ID is the primary key of the rule.
	// ID 是规则的主键。
	ID int64 `json:"id" db:"id"`
	// RuleCode is the globally unique business code for the rule (format: PFR_ULID).
	// RuleCode 是规则的全局唯一业务Code（格式: PFR_ULID）。
	RuleCode string `json:"rule_code" db:"rule_code"`
	// UserID is the ID of the user who owns this rule.
	// UserID 是拥有此规则的用户的ID。
	UserID int64 `json:"user_id" db:"user_id"`
	// RuleName is a human-readable name for the rule.
	// RuleName 是规则的可读名称。
	RuleName string `json:"rule_name" db:"rule_name"`
	// LocalDeviceCode is the device_code of the local device that listens for incoming connections.
	// LocalDeviceCode 是本地设备的 device_code，负责监听入站连接。
	LocalDeviceCode string `json:"local_device_code" db:"local_device_code"`
	// TargetDeviceCode is the device_code of the device that receives the forwarded traffic.
	// TargetDeviceCode 是接收转发流量的设备的 device_code。
	TargetDeviceCode string `json:"target_device_code" db:"target_device_code"`
	// Protocol is the network protocol used (e.g., "tcp", "udp").
	// Protocol 是使用的网络协议（例如 "tcp"、"udp"）。
	Protocol string `json:"protocol" db:"protocol"`
	// LocalPort is the port on the local device to listen on.
	// LocalPort 是本地设备上监听的端口。
	LocalPort int `json:"local_port" db:"local_port"`
	// TargetPort is the port on the target device to forward traffic to.
	// TargetPort 是目标设备上转发流量到的端口。
	TargetPort int `json:"target_port" db:"target_port"`
	// Status indicates whether the rule is enabled or disabled.
	// Status 表示规则是否启用或禁用。
	Status PortForwardStatus `json:"status" db:"status"`
	// CreatedAt is the timestamp when the rule was created.
	// CreatedAt 是规则创建时的时间戳。
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// UpdatedAt is the timestamp when the rule was last updated.
	// UpdatedAt 是规则最后更新的时间戳。
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	// DeletedAt is the soft-delete timestamp (nil if not deleted).
	// DeletedAt 是软删除时间戳（未删除时为 nil）。
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// PunchSession tracks a hole-punch session between two devices.
// PunchSession 跟踪两个设备之间的打洞会话。
type PunchSession struct {
	// ID is the primary key of the session.
	// ID 是会话的主键。
	ID int64 `json:"id" db:"id"`
	// DeviceAID is the ID of the first device in the session.
	// DeviceAID 是会话中第一个设备的ID。
	DeviceAID int64 `json:"device_a_id" db:"device_a_id"`
	// DeviceBID is the ID of the second device in the session.
	// DeviceBID 是会话中第二个设备的ID。
	DeviceBID int64 `json:"device_b_id" db:"device_b_id"`
	// Status indicates the session outcome: pending, success, or failed.
	// Status 表示会话结果：pending（进行中）、success（成功）或 failed（失败）。
	Status string `json:"status" db:"status"` // pending, success, failed
	// PublicAddrA is the public address of device A.
	// PublicAddrA 是设备 A 的公网地址。
	PublicAddrA string `json:"public_addr_a" db:"public_addr_a"`
	// PublicAddrB is the public address of device B.
	// PublicAddrB 是设备 B 的公网地址。
	PublicAddrB string `json:"public_addr_b" db:"public_addr_b"`
	// LocalAddrA is the local address of device A.
	// LocalAddrA 是设备 A 的本地地址。
	LocalAddrA string `json:"local_addr_a" db:"local_addr_a"`
	// LocalAddrB is the local address of device B.
	// LocalAddrB 是设备 B 的本地地址。
	LocalAddrB string `json:"local_addr_b" db:"local_addr_b"`
	// NATTypeA is the NAT type of device A.
	// NATTypeA 是设备 A 的 NAT 类型。
	NATTypeA int `json:"nat_type_a" db:"nat_type_a"`
	// NATTypeB is the NAT type of device B.
	// NATTypeB 是设备 B 的 NAT 类型。
	NATTypeB int `json:"nat_type_b" db:"nat_type_b"`
	// CreatedAt is the timestamp when the session was created.
	// CreatedAt 是会话创建时的时间戳。
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// UpdatedAt is the timestamp when the session was last updated.
	// UpdatedAt 是会话最后更新的时间戳。
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// RelaySession tracks a relay forwarding session.
// RelaySession 跟踪一个中继转发会话。
type RelaySession struct {
	// ID is the primary key of the session.
	// ID 是会话的主键。
	ID int64 `json:"id" db:"id"`
	// DeviceAID is the ID of the first device in the session.
	// DeviceAID 是会话中第一个设备的ID。
	DeviceAID int64 `json:"device_a_id" db:"device_a_id"`
	// DeviceBID is the ID of the second device in the session.
	// DeviceBID 是会话中第二个设备的ID。
	DeviceBID int64 `json:"device_b_id" db:"device_b_id"`
	// RuleID is the ID of the port forwarding rule that triggered this session.
	// RuleID 是触发此会话的端口转发规则的ID。
	RuleID int64 `json:"rule_id" db:"rule_id"`
	// Status indicates whether the session is active or closed.
	// Status 表示会话是否活跃或已关闭。
	Status string `json:"status" db:"status"` // active, closed
	// BytesSent is the total number of bytes sent through the relay.
	// BytesSent 是通过中继发送的总字节数。
	BytesSent int64 `json:"bytes_sent" db:"bytes_sent"`
	// BytesRecv is the total number of bytes received through the relay.
	// BytesRecv 是通过中继接收的总字节数。
	BytesRecv int64 `json:"bytes_recv" db:"bytes_recv"`
	// CreatedAt is the timestamp when the session was created.
	// CreatedAt 是会话创建时的时间戳。
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// UpdatedAt is the timestamp when the session was last updated.
	// UpdatedAt 是会话最后更新的时间戳。
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

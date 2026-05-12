package protocol

import "time"

// Message 消息结构体
type Message struct {
	Version    string      `json:"version"`
	Type       string      `json:"type"`
	DeviceID   string      `json:"device_id,omitempty"`
	DeviceCode string      `json:"device_code,omitempty"`
	Timestamp  int64       `json:"timestamp"`
	Sequence   int64       `json:"sequence"`
	Payload    interface{} `json:"payload,omitempty"`
	Signature  string      `json:"signature,omitempty"`
}

// 消息类型常量
const (
	MsgTypeHeartbeat         = "heartbeat"
	MsgTypeHeartbeatResp     = "heartbeat_resp"
	MsgTypeDeviceList        = "device_list"
	MsgTypeDeviceOnline      = "device_online"
	MsgTypeDeviceOffline     = "device_offline"
	MsgTypeP2PRequest        = "p2p_request"
	MsgTypeP2PResponse       = "p2p_response"
	MsgTypeP2PPunch          = "p2p_punch"
	MsgTypeP2PResult         = "p2p_result"
	MsgTypePortFwdSync       = "portforward_sync"
	MsgTypePortFwdPunch      = "portforward_punch"
	MsgTypeVirtualIPAssigned = "virtual_ip_assigned"

	// Mesh management messages
	MsgTypeMeshDeviceJoined = "mesh_device_joined"
	MsgTypeMeshDeviceLeft   = "mesh_device_left"

	// Port forward rule incremental messages
	MsgTypePortForwardRuleAdded   = "portforward_rule_added"
	MsgTypePortForwardRuleDeleted = "portforward_rule_deleted"
)

// NewMessage 创建新消息
func NewMessage(msgType string, deviceID string, payload interface{}) *Message {
	return &Message{
		Version:   "1.0",
		Type:      msgType,
		DeviceID:  deviceID,
		Timestamp: time.Now().UnixMilli(),
		Payload:   payload,
	}
}

// VirtualIPAssignedPayload 服务端推送的虚拟IP分配通知
type VirtualIPAssignedPayload struct {
	DeviceID  int64  `json:"device_id"`
	VirtualIP string `json:"virtual_ip"`
}

// HeartbeatPayload 心跳
type HeartbeatPayload struct {
	Timestamp  int64  `json:"timestamp"`
	DeviceName string `json:"device_name,omitempty"`
	LanIP      string `json:"lan_ip,omitempty"`
}

// DeviceInfoPayload 设备信息
type DeviceInfoPayload struct {
	DeviceCode string `json:"device_code"` // 设备业务Code
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	VirtualIP  string `json:"virtual_ip"`
	Status     string `json:"status"`
	NATType    string `json:"nat_type"`
	PublicIP   string `json:"public_ip"`
	PublicPort int    `json:"public_port"`
	LanIP      string `json:"lan_ip,omitempty"`
}

// P2PRequestPayload P2P打洞请求
type P2PRequestPayload struct {
	TargetDeviceID string `json:"target_device_id"`
}

// P2PResponsePayload P2P打洞响应
type P2PResponsePayload struct {
	TargetDeviceID string `json:"target_device_id"`
	PublicIP       string `json:"public_ip"`
	PublicPort     int    `json:"public_port"`
	NATType        string `json:"nat_type"`
}

// P2PPunchPayload 打洞数据包
type P2PPunchPayload struct {
	TargetDeviceID string `json:"target_device_id"`
	Sequence       int    `json:"sequence"`
}

// P2PResultPayload 打洞结果
type P2PResultPayload struct {
	TargetDeviceID string `json:"target_device_id"`
	Success        bool   `json:"success"`
	ConnType       string `json:"conn_type"` // udp, tcp, relay
	RemoteIP       string `json:"remote_ip"`
	RemotePort     int    `json:"remote_port"`
}

// PortForwardRulePayload 端口转发规则
type PortForwardRulePayload struct {
	RuleCode         string `json:"rule_code"`          // 规则业务Code
	SourceDeviceCode string `json:"source_device_code"` // 源设备业务Code
	TargetDeviceCode string `json:"target_device_code"` // 目标设备业务Code
	Protocol         string `json:"protocol"`
	LocalPort        int    `json:"local_port"`
	TargetPort       int    `json:"target_port"`
	Status           string `json:"status"`
}

// PortForwardSyncPayload 端口转发规则同步
type PortForwardSyncPayload struct {
	Rules []PortForwardRulePayload `json:"rules"`
}

// MeshDeviceJoinedPayload 组网设备加入
type MeshDeviceJoinedPayload struct {
	DeviceCode string `json:"device_code"`
	DeviceName string `json:"device_name"`
	VirtualIP  string `json:"virtual_ip"`
	Status     string `json:"status"`
}

// MeshDeviceLeftPayload 组网设备移除
type MeshDeviceLeftPayload struct {
	DeviceCode string `json:"device_code"`
}

// PortForwardRuleAddedPayload 端口转发规则新增
type PortForwardRuleAddedPayload struct {
	RuleCode         string `json:"rule_code"`
	SourceDeviceCode string `json:"source_device_code"`
	TargetDeviceCode string `json:"target_device_code"`
	Protocol         string `json:"protocol"`
	LocalPort        int    `json:"local_port"`
	TargetPort       int    `json:"target_port"`
	Status           string `json:"status"`
}

// PortForwardRuleDeletedPayload 端口转发规则删除
type PortForwardRuleDeletedPayload struct {
	RuleCode string `json:"rule_code"`
}

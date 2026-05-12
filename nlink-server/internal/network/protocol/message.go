package protocol

import "encoding/json"

// MessageType identifies the type of protocol message.
type MessageType string

const (
	// Authentication messages.
	MsgTypeAuth     MessageType = "auth"
	MsgTypeAuthResp MessageType = "auth_resp"

	// Mesh management messages.
	MsgTypeVirtualIPAssigned MessageType = "virtual_ip_assigned"
	MsgTypeMeshDeviceJoined  MessageType = "mesh_device_joined"
	MsgTypeMeshDeviceLeft    MessageType = "mesh_device_left"

	// Port forward rule incremental messages.
	MsgTypePortForwardRuleAdded   MessageType = "portforward_rule_added"
	MsgTypePortForwardRuleDeleted MessageType = "portforward_rule_deleted"

	// Heartbeat messages.
	MsgTypeHeartbeat     MessageType = "heartbeat"
	MsgTypeHeartbeatResp MessageType = "heartbeat_resp"

	// Device management messages.
	MsgTypeDeviceOnline   MessageType = "device_online"
	MsgTypeDeviceOffline  MessageType = "device_offline"
	MsgTypeDeviceList     MessageType = "device_list"
	MsgTypeDeviceListResp MessageType = "device_list_resp"

	// P2P signaling messages.
	MsgTypePunchRequest MessageType = "punch_request"
	MsgTypePunchOffer   MessageType = "punch_offer"
	MsgTypePunchAnswer  MessageType = "punch_answer"
	MsgTypePunchResult  MessageType = "punch_result"
	MsgTypePunchReady   MessageType = "punch_ready"

	// Port forward messages.
	MsgTypeRuleCreate     MessageType = "rule_create"
	MsgTypeRuleCreateResp MessageType = "rule_create_resp"
	MsgTypeRuleDelete     MessageType = "rule_delete"
	MsgTypeRuleDeleteResp MessageType = "rule_delete_resp"
	MsgTypeRuleList       MessageType = "rule_list"
	MsgTypeRuleListResp   MessageType = "rule_list_resp"

	// Error response.
	MsgTypeError MessageType = "error"
)

// Message is the top-level protocol message envelope.
type Message struct {
	Type       MessageType     `json:"type"`
	RequestID  string          `json:"request_id,omitempty"`
	DeviceID   int64           `json:"device_id,omitempty"`
	DeviceCode string          `json:"device_code,omitempty"`
	Payload    json.RawMessage `json:"payload,omitempty"`
}

// AuthPayload is the payload for authentication messages.
type AuthPayload struct {
	Token      string `json:"token"`
	DeviceKey  string `json:"device_key"`
	DeviceName string `json:"device_name,omitempty"`
	LanIP      string `json:"lan_ip,omitempty"`
	OSType     int    `json:"os_type,omitempty"`
}

// AuthResponse is the response to an authentication request.
type AuthResponse struct {
	Success    bool   `json:"success"`
	DeviceID   int64  `json:"device_id,omitempty"`
	DeviceCode string `json:"device_code,omitempty"`
	DeviceName string `json:"device_name,omitempty"`
	AssignedIP string `json:"assigned_ip,omitempty"`
	Error      string `json:"error,omitempty"`
}

// VirtualIPAssignedPayload is the payload for virtual_ip_assigned messages.
type VirtualIPAssignedPayload struct {
	DeviceID  int64  `json:"device_id"`
	VirtualIP string `json:"virtual_ip"`
}

// HeartbeatPayload is the payload for heartbeat messages.
type HeartbeatPayload struct {
	Timestamp int64 `json:"timestamp"`
}

// DeviceOnlinePayload is the payload for device online broadcast.
type DeviceOnlinePayload struct {
	DeviceID   int64  `json:"device_id"`
	DeviceName string `json:"device_name"`
	AssignedIP string `json:"assigned_ip"`
	LanIP      string `json:"lan_ip"`
	PublicAddr string `json:"public_addr,omitempty"`
	NATType    int    `json:"nat_type,omitempty"`
}

// PunchRequestPayload is sent when requesting a hole punch.
type PunchRequestPayload struct {
	TargetDeviceID  int64  `json:"target_device_id"`
	RuleID          int64  `json:"rule_id,omitempty"`
	SourceNATType   int    `json:"source_nat_type"`
	SourceAddr      string `json:"source_addr"`
	SourceLocalIP   string `json:"source_local_ip"`
	SourceLocalPort int    `json:"source_local_port"`
}

// PunchOfferPayload contains connection parameters from one side.
type PunchOfferPayload struct {
	LocalDeviceID  int64  `json:"local_device_id"`
	TargetDeviceID int64  `json:"target_device_id"`
	PublicIP       string `json:"public_ip"`
	PublicPort     int    `json:"public_port"`
	LocalIP        string `json:"local_ip"`
	LocalPort      int    `json:"local_port"`
	NATType        int    `json:"nat_type"`
}

// PunchResultPayload indicates the result of a hole punch attempt.
type PunchResultPayload struct {
	Success    bool   `json:"success"`
	RemoteAddr string `json:"remote_addr,omitempty"`
	RelayAddr  string `json:"relay_addr,omitempty"`
	Error      string `json:"error,omitempty"`
}

// ErrorPayload is the payload for error messages.
type ErrorPayload struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// MeshDeviceJoinedPayload is the payload for mesh_device_joined messages.
type MeshDeviceJoinedPayload struct {
	DeviceCode string `json:"device_code"`
	DeviceName string `json:"device_name"`
	VirtualIP  string `json:"virtual_ip"`
	Status     string `json:"status"`
}

// MeshDeviceLeftPayload is the payload for mesh_device_left messages.
type MeshDeviceLeftPayload struct {
	DeviceCode string `json:"device_code"`
}

// PortForwardRuleAddedPayload is the payload for portforward_rule_added messages.
type PortForwardRuleAddedPayload struct {
	RuleCode         string `json:"rule_code"`
	SourceDeviceCode string `json:"source_device_code"`
	TargetDeviceCode string `json:"target_device_code"`
	Protocol         string `json:"protocol"`
	LocalPort        int    `json:"local_port"`
	TargetPort       int    `json:"target_port"`
	Status           string `json:"status"`
}

// PortForwardRuleDeletedPayload is the payload for portforward_rule_deleted messages.
type PortForwardRuleDeletedPayload struct {
	RuleCode string `json:"rule_code"`
}

// DeviceOfflinePayload is the payload for device_offline messages.
type DeviceOfflinePayload struct {
	DeviceID int64 `json:"device_id"`
}

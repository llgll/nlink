package event

// 事件类型常量
const (
	EventConnStateChange = "conn_state_change"
	EventDeviceOnline    = "device_online"
	EventDeviceOffline   = "device_offline"
	EventRouteChange     = "route_change"
	EventTunnelCreated   = "tunnel_created"
	EventTunnelClosed    = "tunnel_closed"
	EventNATDetected     = "nat_detected"
	EventP2PSuccess      = "p2p_success"
	EventP2PFailed       = "p2p_failed"
)

// ConnStateChangeData 连接状态变化事件数据
type ConnStateChangeData struct {
	OldState int
	NewState int
}

// DeviceOnlineData 设备上线事件数据
type DeviceOnlineData struct {
	DeviceID   string
	DeviceName string
	VirtualIP  string
	LanIP      string
}

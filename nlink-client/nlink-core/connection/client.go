package connection

import "github.com/nlink/core/protocol"

// SignalClient 信令连接接口
type SignalClient interface {
	Connect() error
	Send(msg *protocol.Message) error
	Close() error
	RegisterHandler(msgType string, handler MessageHandler)
	State() ConnState
	SetDeviceID(deviceID string)
	DeviceID() string
	DeviceCode() string
	DeviceName() string
	VirtualIP() string
	OnHeartbeatResp()
	// SetOnReconnect 设置重连成功后的回调
	SetOnReconnect(fn func())
}

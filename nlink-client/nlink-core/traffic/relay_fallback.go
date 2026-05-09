package traffic

import (
	"net"
)

// RelayFallback 中转兜底
type RelayFallback struct {
	relayConn net.Conn
}

// NewRelayFallback 创建中转兜底
func NewRelayFallback() *RelayFallback {
	return &RelayFallback{}
}

// SetRelayConnection 设置中转连接
func (r *RelayFallback) SetRelayConnection(conn net.Conn) {
	r.relayConn = conn
}

// Send 通过中转发送数据
func (r *RelayFallback) Send(dstIP net.IP, data []byte) error {
	if r.relayConn == nil {
		return nil
	}
	// TODO: 封装中转帧格式，包含目标IP
	_, err := r.relayConn.Write(data)
	return err
}

// IsAvailable 中转是否可用
func (r *RelayFallback) IsAvailable() bool {
	return r.relayConn != nil
}

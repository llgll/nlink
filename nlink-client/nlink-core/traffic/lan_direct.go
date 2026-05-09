package traffic

import (
	"net"
)

// LANDirect 局域网直连检测
type LANDirect struct{}

// NewLANDirect 创建局域网直连检测
func NewLANDirect() *LANDirect {
	return &LANDirect{}
}

// IsReachable 检测目标是否局域网可达
func (l *LANDirect) IsReachable(dstIP net.IP) bool {
	// TODO: 实现ARP探测或ping检测
	// 1. 检查是否在同一子网
	// 2. 发送ARP请求
	// 3. 等待响应
	return false
}

// Send 局域网直连发送
func (l *LANDirect) Send(dstIP net.IP, data []byte) error {
	// TODO: 通过局域网直接发送
	return nil
}

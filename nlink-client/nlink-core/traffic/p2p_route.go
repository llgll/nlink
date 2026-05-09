package traffic

import (
	"net"
	"sync"
)

// P2PRoute P2P路由
type P2PRoute struct {
	connections map[string]net.Conn
	mu          sync.RWMutex
}

// NewP2PRoute 创建P2P路由
func NewP2PRoute() *P2PRoute {
	return &P2PRoute{
		connections: make(map[string]net.Conn),
	}
}

// IsAvailable 检查P2P连接是否可用
func (p *P2PRoute) IsAvailable(dstIP net.IP) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	_, ok := p.connections[dstIP.String()]
	return ok
}

// Send 通过P2P发送数据
func (p *P2PRoute) Send(dstIP net.IP, data []byte) error {
	p.mu.RLock()
	conn, ok := p.connections[dstIP.String()]
	p.mu.RUnlock()
	if !ok {
		return nil
	}
	_, err := conn.Write(data)
	return err
}

// AddConnection 添加P2P连接
func (p *P2PRoute) AddConnection(dstIP string, conn net.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.connections[dstIP] = conn
}

// RemoveConnection 移除P2P连接
func (p *P2PRoute) RemoveConnection(dstIP string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if conn, ok := p.connections[dstIP]; ok {
		conn.Close()
		delete(p.connections, dstIP)
	}
}

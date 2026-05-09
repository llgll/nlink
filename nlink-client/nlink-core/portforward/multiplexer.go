package portforward

import (
	"sync"
)

// Multiplexer 隧道复用器
// 同一目标设备共享一条QUIC隧道，多条规则复用
type Multiplexer struct {
	tunnels map[string]*Tunnel
	mu      sync.RWMutex
}

// NewMultiplexer 创建复用器
func NewMultiplexer() *Multiplexer {
	return &Multiplexer{
		tunnels: make(map[string]*Tunnel),
	}
}

// GetOrCreate 获取或创建隧道
func (m *Multiplexer) GetOrCreate(targetDeviceID string) *Tunnel {
	m.mu.Lock()
	defer m.mu.Unlock()

	tunnel, ok := m.tunnels[targetDeviceID]
	if !ok {
		tunnel = NewTunnel(targetDeviceID)
		m.tunnels[targetDeviceID] = tunnel
	}
	return tunnel
}

// Get 获取隧道
func (m *Multiplexer) Get(targetDeviceID string) (*Tunnel, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tunnel, ok := m.tunnels[targetDeviceID]
	return tunnel, ok
}

// Remove 移除隧道
func (m *Multiplexer) Remove(targetDeviceID string) {
	m.mu.Lock()
	tunnel, ok := m.tunnels[targetDeviceID]
	if ok {
		delete(m.tunnels, targetDeviceID)
	}
	m.mu.Unlock()

	if ok {
		tunnel.Close()
	}
}

// CloseAll 关闭所有隧道
func (m *Multiplexer) CloseAll() {
	m.mu.Lock()
	tunnels := make(map[string]*Tunnel)
	for k, v := range m.tunnels {
		tunnels[k] = v
	}
	m.tunnels = make(map[string]*Tunnel)
	m.mu.Unlock()

	for _, tunnel := range tunnels {
		tunnel.Close()
	}
}

// Count 获取隧道数量
func (m *Multiplexer) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.tunnels)
}

// ActiveCount 获取活跃隧道数量
func (m *Multiplexer) ActiveCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	count := 0
	for _, tunnel := range m.tunnels {
		if tunnel.IsActive() {
			count++
		}
	}
	return count
}

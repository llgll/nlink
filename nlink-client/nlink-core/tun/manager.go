package tun

import (
	"fmt"
	"net"
	"sync"

	"github.com/nlink/core/logger"
)

// Manager TUN设备管理器
type Manager struct {
	device  Device
	route   Route
	name    string
	ip      net.IP
	mtu     int
	running bool
	mu      sync.RWMutex
	stopCh  chan struct{}
}

// NewManager 创建TUN管理器
func NewManager(device Device, route Route) *Manager {
	return &Manager{
		device: device,
		route:  route,
		name:   "nlink0",
		mtu:    1400,
		stopCh: make(chan struct{}),
	}
}

// Start 启动TUN设备
func (m *Manager) Start(ip net.IP) error {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return fmt.Errorf("TUN already running")
	}
	m.ip = ip
	m.mu.Unlock()

	logger.Infof("Creating TUN device %s with IP %s", m.name, ip)

	if err := m.device.Create(m.name, ip, m.mtu); err != nil {
		return fmt.Errorf("create TUN failed: %w", err)
	}

	// 添加路由
	if err := m.route.AddRoute("10.200.0.0/16", m.name); err != nil {
		logger.Warnf("Add route failed: %v", err)
	}

	m.mu.Lock()
	m.running = true
	m.mu.Unlock()

	logger.Infof("TUN device %s started", m.name)
	return nil
}

// Stop 停止TUN设备
func (m *Manager) Stop() error {
	m.mu.Lock()
	if !m.running {
		m.mu.Unlock()
		return nil
	}
	m.running = false
	m.mu.Unlock()

	logger.Infof("Stopping TUN device %s", m.name)

	// 清理路由
	if err := m.route.Cleanup(); err != nil {
		logger.Warnf("Cleanup routes failed: %v", err)
	}

	if err := m.device.Close(); err != nil {
		return fmt.Errorf("close TUN failed: %w", err)
	}

	close(m.stopCh)
	logger.Infof("TUN device %s stopped", m.name)
	return nil
}

// Read 读取数据包
func (m *Manager) Read(buf []byte) (int, error) {
	return m.device.Read(buf)
}

// Write 写入数据包
func (m *Manager) Write(buf []byte) (int, error) {
	return m.device.Write(buf)
}

// IsRunning 是否运行中
func (m *Manager) IsRunning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.running
}

// Name 获取设备名
func (m *Manager) Name() string {
	return m.name
}

// IP 获取IP地址
func (m *Manager) IP() net.IP {
	return m.ip
}

package device

import (
	"sync"

	"github.com/nlink/core/logger"
)

// Manager 设备管理器
type Manager struct {
	currentDevice *DeviceInfo
	devices       map[string]*DeviceInfo
	mu            sync.RWMutex
}

// DeviceInfo 设备信息
type DeviceInfo struct {
	DeviceCode string `json:"device_code"` // 业务Code（如 DEV_01HZXJ8K...）
	DeviceID   string `json:"device_id"`   // 内部ID
	DeviceName string `json:"device_name"`
	VirtualIP  string `json:"virtual_ip"`
	Status     string `json:"status"` // online, offline
	NATType    string `json:"nat_type"`
	PublicIP   string `json:"public_ip"`
	PublicPort int    `json:"public_port"`
	GroupName  string `json:"group_name"`
	LanIP      string `json:"lan_ip"`
}

// NewManager 创建设备管理器
func NewManager() *Manager {
	return &Manager{
		devices: make(map[string]*DeviceInfo),
	}
}

// SetCurrentDevice 设置当前设备信息
func (m *Manager) SetCurrentDevice(info *DeviceInfo) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.currentDevice = info
	logger.Infof("Current device: %s (%s)", info.DeviceID, info.VirtualIP)
}

// GetCurrentDevice 获取当前设备信息
func (m *Manager) GetCurrentDevice() *DeviceInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.currentDevice
}

// UpdateDevice 更新设备信息
func (m *Manager) UpdateDevice(info *DeviceInfo) {
	m.mu.Lock()
	defer m.mu.Unlock()
	old, exists := m.devices[info.DeviceID]
	m.devices[info.DeviceID] = info
	if !exists {
		logger.Infof("Device online: %s (%s)", info.DeviceID, info.VirtualIP)
	} else if old.Status != info.Status {
		logger.Infof("Device %s status: %s -> %s", info.DeviceID, old.Status, info.Status)
	}
}

// RemoveDevice 移除设备
func (m *Manager) RemoveDevice(deviceID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.devices, deviceID)
	logger.Infof("Device removed: %s", deviceID)
}

// GetDevice 获取设备信息
func (m *Manager) GetDevice(deviceID string) (*DeviceInfo, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	info, ok := m.devices[deviceID]
	return info, ok
}

// GetDeviceByIP 通过虚拟IP获取设备
func (m *Manager) GetDeviceByIP(virtualIP string) (*DeviceInfo, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, info := range m.devices {
		if info.VirtualIP == virtualIP {
			return info, true
		}
	}
	return nil, false
}

// GetDeviceByCode 通过业务Code获取设备
func (m *Manager) GetDeviceByCode(deviceCode string) (*DeviceInfo, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, info := range m.devices {
		if info.DeviceCode == deviceCode {
			return info, true
		}
	}
	return nil, false
}

// GetAllDevices 获取所有设备
func (m *Manager) GetAllDevices() []*DeviceInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]*DeviceInfo, 0, len(m.devices))
	for _, info := range m.devices {
		result = append(result, info)
	}
	return result
}

// GetOnlineDevices 获取在线设备
func (m *Manager) GetOnlineDevices() []*DeviceInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]*DeviceInfo, 0)
	for _, info := range m.devices {
		if info.Status == "online" {
			result = append(result, info)
		}
	}
	return result
}

// SetDeviceOffline 标记设备离线
func (m *Manager) SetDeviceOffline(deviceID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if info, ok := m.devices[deviceID]; ok {
		info.Status = "offline"
		logger.Infof("Device offline: %s", deviceID)
	}
}

// Count 获取设备总数
func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.devices)
}

// OnlineCount 获取在线设备数
func (m *Manager) OnlineCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	count := 0
	for _, info := range m.devices {
		if info.Status == "online" {
			count++
		}
	}
	return count
}

package device

import (
	"github.com/nlink/core/logger"
	"github.com/nlink/core/protocol"
)

// Sync 设备列表同步器
type Sync struct {
	manager *Manager
}

// NewSync 创建同步器
func NewSync(manager *Manager) *Sync {
	return &Sync{manager: manager}
}

// HandleDeviceList 处理设备列表消息
func (s *Sync) HandleDeviceList(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	devices, ok := payload["devices"].([]interface{})
	if !ok {
		return
	}

	for _, d := range devices {
		deviceMap, ok := d.(map[string]interface{})
		if !ok {
			continue
		}
		info := &DeviceInfo{
			DeviceCode: getString(deviceMap, "device_code"),
			DeviceID:   getString(deviceMap, "device_id"),
			DeviceName: getString(deviceMap, "device_name"),
			VirtualIP:  getString(deviceMap, "virtual_ip"),
			Status:     getString(deviceMap, "status"),
			NATType:    getString(deviceMap, "nat_type"),
			PublicIP:   getString(deviceMap, "public_ip"),
			PublicPort: getInt(deviceMap, "public_port"),
			LanIP:      getString(deviceMap, "lan_ip"),
		}
		s.manager.UpdateDevice(info)
	}

	logger.Infof("Device list synced: %d devices", s.manager.Count())
}

// HandleDeviceOnline 处理设备上线消息
func (s *Sync) HandleDeviceOnline(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}
	info := &DeviceInfo{
		DeviceCode: getString(payload, "device_code"),
		DeviceID:   getString(payload, "device_id"),
		DeviceName: getString(payload, "device_name"),
		VirtualIP:  getString(payload, "virtual_ip"),
		Status:     "online",
		NATType:    getString(payload, "nat_type"),
		LanIP:      getString(payload, "lan_ip"),
	}
	s.manager.UpdateDevice(info)
}

// HandleDeviceOffline 处理设备离线消息
func (s *Sync) HandleDeviceOffline(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}
	deviceID := getString(payload, "device_id")
	if deviceID != "" {
		s.manager.SetDeviceOffline(deviceID)
	}
}

func getString(m map[string]interface{}, key string) string {
	v, _ := m[key].(string)
	return v
}

func getInt(m map[string]interface{}, key string) int {
	v, _ := m[key].(float64)
	return int(v)
}

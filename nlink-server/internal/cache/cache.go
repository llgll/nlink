package cache

import (
	"sync"
	"time"
)

// DeviceState holds the runtime state of a device.
// DeviceState 保存设备的运行时状态。
type DeviceState struct {
	// DeviceID is the unique database ID of the device.
	// DeviceID 是设备在数据库中的唯一ID。
	DeviceID int64
	// UserID is the ID of the user who owns this device.
	// UserID 是拥有此设备的用户的ID。
	UserID int64
	// DeviceKey is the unique key used to identify the device during connection.
	// DeviceKey 是连接时用于标识设备的唯一密钥。
	DeviceKey string
	// DeviceCode is the globally unique business code for the device (format: DEV_ULID).
	// DeviceCode 是设备的全局唯一业务Code（格式: DEV_ULID）。
	DeviceCode string
	// DeviceName is the user-defined name of the device.
	// DeviceName 是用户定义的设备名称。
	DeviceName string
	// ConnID is the current WebSocket or connection identifier.
	// ConnID 是当前 WebSocket 或连接的标识符。
	ConnID string
	// AssignedIP is the VPN IP assigned to this device.
	// AssignedIP 是分配给此设备的 VPN IP。
	AssignedIP string
	// PublicAddr is the device's public network address.
	// PublicAddr 是设备的公网地址。
	PublicAddr string
	// LocalAddr is the device's local network address.
	// LocalAddr 是设备的本地地址。
	LocalAddr string
	// NATType indicates the NAT type of the device's network.
	// NATType 表示设备网络的 NAT 类型。
	NATType int
	// Online indicates whether the device is currently connected.
	// Online 表示设备当前是否在线。
	Online bool
	// LastSeen is the timestamp of the last heartbeat from the device.
	// LastSeen 是设备最后一次心跳的时间戳。
	LastSeen time.Time
}

// Cache is the application-level concurrent cache.
// Cache 是应用级别的并发缓存。
type Cache struct {
	// Device caches
	// 设备缓存
	devices       sync.Map // int64 -> *DeviceState (deviceID -> state)
	devicesByKey  sync.Map // string -> *DeviceState (deviceKey -> state)
	devicesByCode sync.Map // string -> *DeviceState (deviceCode -> state)
	userDevices   sync.Map // int64 -> *sync.Map (userID -> map[deviceID]bool)

	// Token cache
	// 令牌缓存
	tokens sync.Map // string -> int64 (token -> userID)

	// heartbeatTimeout is the duration after which a device is considered stale.
	// heartbeatTimeout 是设备被认为过期的时间阈值。
	heartbeatTimeout time.Duration
}

// New creates a new Cache with the given heartbeat timeout.
// New 使用给定的心跳超时时间创建一个新的 Cache。
func New(heartbeatTimeout time.Duration) *Cache {
	return &Cache{
		heartbeatTimeout: heartbeatTimeout,
	}
}

// --- Device methods ---
// --- 设备方法 ---

// GetDevice retrieves a device state by device ID.
// GetDevice 根据设备ID获取设备状态。
func (c *Cache) GetDevice(deviceID int64) (*DeviceState, bool) {
	val, ok := c.devices.Load(deviceID)
	if !ok {
		return nil, false
	}
	return val.(*DeviceState), true
}

// SetDevice stores or updates a device state in the cache.
// SetDevice 在缓存中存储或更新设备状态。
func (c *Cache) SetDevice(state *DeviceState) {
	c.devices.Store(state.DeviceID, state)
	if state.DeviceKey != "" {
		c.devicesByKey.Store(state.DeviceKey, state)
	}
	if state.DeviceCode != "" {
		c.devicesByCode.Store(state.DeviceCode, state)
	}
}

// MarkDeviceOnline marks a device as online with the given connection ID.
// MarkDeviceOnline 将设备标记为在线，并设置给定的连接ID。
func (c *Cache) MarkDeviceOnline(deviceID int64, connID string) {
	if state, ok := c.GetDevice(deviceID); ok {
		state.Online = true
		state.ConnID = connID
		state.LastSeen = time.Now()
	}
}

// MarkDeviceOffline marks a device as offline.
// MarkDeviceOffline 将设备标记为离线。
func (c *Cache) MarkDeviceOffline(deviceID int64) {
	if state, ok := c.GetDevice(deviceID); ok {
		state.Online = false
		state.ConnID = ""
	}
}

// UpdateHeartbeat updates the last seen time for a device.
// UpdateHeartbeat 更新设备的最后心跳时间。
func (c *Cache) UpdateHeartbeat(deviceID int64) {
	if state, ok := c.GetDevice(deviceID); ok {
		state.LastSeen = time.Now()
	}
}

// UpdateHeartbeatByCode updates the last seen time for a device by its DeviceCode.
// UpdateHeartbeatByCode 根据设备业务Code更新设备的最后心跳时间。
func (c *Cache) UpdateHeartbeatByCode(deviceCode string) {
	if state, ok := c.GetDeviceByCode(deviceCode); ok {
		state.LastSeen = time.Now()
	}
}

// GetDeviceByCode retrieves a device state by its business code.
// GetDeviceByCode 根据设备业务Code获取设备状态。
func (c *Cache) GetDeviceByCode(deviceCode string) (*DeviceState, bool) {
	val, ok := c.devicesByCode.Load(deviceCode)
	if !ok {
		return nil, false
	}
	return val.(*DeviceState), true
}

// StaleDevices returns device IDs that have exceeded the heartbeat timeout.
// StaleDevices 返回超过心跳超时时间的设备ID列表。
func (c *Cache) StaleDevices() []int64 {
	var stale []int64
	now := time.Now()
	c.devices.Range(func(key, value any) bool {
		state := value.(*DeviceState)
		if state.Online && now.Sub(state.LastSeen) > c.heartbeatTimeout {
			stale = append(stale, state.DeviceID)
		}
		return true
	})
	return stale
}

// GetDeviceByKey retrieves a device state by its unique key.
// GetDeviceByKey 根据设备的唯一密钥获取设备状态。
func (c *Cache) GetDeviceByKey(key string) (*DeviceState, bool) {
	val, ok := c.devicesByKey.Load(key)
	if !ok {
		return nil, false
	}
	return val.(*DeviceState), true
}

// SetDeviceKeyMapping stores a mapping from device key to device state.
// SetDeviceKeyMapping 存储设备密钥到设备状态的映射。
func (c *Cache) SetDeviceKeyMapping(key string, state *DeviceState) {
	c.devicesByKey.Store(key, state)
}

// AddUserDevice associates a device ID with a user ID.
// AddUserDevice 将设备ID与用户ID关联。
func (c *Cache) AddUserDevice(userID, deviceID int64) {
	val, _ := c.userDevices.LoadOrStore(userID, &sync.Map{})
	deviceMap := val.(*sync.Map)
	deviceMap.Store(deviceID, true)
}

// GetUserDevices returns all device IDs belonging to a user.
// GetUserDevices 返回属于某用户的所有设备ID列表。
func (c *Cache) GetUserDevices(userID int64) []int64 {
	val, ok := c.userDevices.Load(userID)
	if !ok {
		return nil
	}
	deviceMap := val.(*sync.Map)
	var ids []int64
	deviceMap.Range(func(key, value any) bool {
		ids = append(ids, key.(int64))
		return true
	})
	return ids
}

// RemoveDevice removes a device from all caches.
// RemoveDevice 从所有缓存中移除设备。
func (c *Cache) RemoveDevice(deviceID int64) {
	if state, ok := c.GetDevice(deviceID); ok {
		if state.DeviceKey != "" {
			c.devicesByKey.Delete(state.DeviceKey)
		}
		if state.DeviceCode != "" {
			c.devicesByCode.Delete(state.DeviceCode)
		}
		// Remove from user devices
		// 从用户设备缓存中移除
		if devices, ok := c.userDevices.Load(state.UserID); ok {
			devices.(*sync.Map).Delete(deviceID)
		}
		c.devices.Delete(deviceID)
	}
}

// GetOnlineDevices returns all online device IDs.
// GetOnlineDevices 返回所有在线设备的ID列表。
func (c *Cache) GetOnlineDevices() []int64 {
	var online []int64
	c.devices.Range(func(key, value any) bool {
		state := value.(*DeviceState)
		if state.Online {
			online = append(online, state.DeviceID)
		}
		return true
	})
	return online
}

// --- Token methods ---
// --- 令牌方法 ---

// GetUserIDByToken retrieves the user ID associated with a token.
// GetUserIDByToken 根据令牌获取关联的用户ID。
func (c *Cache) GetUserIDByToken(token string) (int64, bool) {
	val, ok := c.tokens.Load(token)
	if !ok {
		return 0, false
	}
	return val.(int64), true
}

// SetToken stores a token -> userID mapping.
// SetToken 存储 令牌 -> 用户ID 的映射。
func (c *Cache) SetToken(token string, userID int64) {
	c.tokens.Store(token, userID)
}

// RemoveToken removes a token from the cache.
// RemoveToken 从缓存中移除令牌。
func (c *Cache) RemoveToken(token string) {
	c.tokens.Delete(token)
}

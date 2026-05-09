package cache

import (
	"sync"
	"time"
)

// DeviceStatus represents the online status of a device.
type DeviceStatus int

const (
	DeviceStatusOffline DeviceStatus = iota
	DeviceStatusOnline
)

// String returns the string representation of DeviceStatus.
func (s DeviceStatus) String() string {
	switch s {
	case DeviceStatusOnline:
		return "online"
	case DeviceStatusOffline:
		return "offline"
	default:
		return "unknown"
	}
}

// CacheItem holds cached information about a device.
type CacheItem struct {
	DeviceID  string
	UserID    string
	Status    DeviceStatus
	PublicIP  string
	PublicPort int
	NATType   string
	LanSubnet string
	LastSeen  time.Time
}

// DeviceCache provides a concurrent device cache with DeviceID as key.
type DeviceCache struct {
	data sync.Map
}

// NewDeviceCache creates a new DeviceCache instance.
func NewDeviceCache() *DeviceCache {
	return &DeviceCache{}
}

// Set stores or updates a device cache item.
func (c *DeviceCache) Set(item *CacheItem) {
	c.data.Store(item.DeviceID, item)
}

// Get retrieves a device cache item by DeviceID.
// Returns nil if not found.
func (c *DeviceCache) Get(deviceID string) *CacheItem {
	val, ok := c.data.Load(deviceID)
	if !ok {
		return nil
	}
	item, _ := val.(*CacheItem)
	return item
}

// Delete removes a device cache item by DeviceID.
func (c *DeviceCache) Delete(deviceID string) {
	c.data.Delete(deviceID)
}

// Has checks if a device exists in the cache.
func (c *DeviceCache) Has(deviceID string) bool {
	_, ok := c.data.Load(deviceID)
	return ok
}

// UpdateStatus updates only the status and LastSeen time of a device.
func (c *DeviceCache) UpdateStatus(deviceID string, status DeviceStatus) {
	if item := c.Get(deviceID); item != nil {
		item.Status = status
		item.LastSeen = time.Now()
	}
}

// UpdateLastSeen updates the LastSeen timestamp for a device.
func (c *DeviceCache) UpdateLastSeen(deviceID string) {
	if item := c.Get(deviceID); item != nil {
		item.LastSeen = time.Now()
	}
}

// GetByUser returns all device cache items belonging to a given user.
func (c *DeviceCache) GetByUser(userID string) []*CacheItem {
	var items []*CacheItem
	c.data.Range(func(_, val any) bool {
		item, _ := val.(*CacheItem)
		if item != nil && item.UserID == userID {
			items = append(items, item)
		}
		return true
	})
	return items
}

// GetOnlineDevices returns all devices with online status.
func (c *DeviceCache) GetOnlineDevices() []*CacheItem {
	var items []*CacheItem
	c.data.Range(func(_, val any) bool {
		item, _ := val.(*CacheItem)
		if item != nil && item.Status == DeviceStatusOnline {
			items = append(items, item)
		}
		return true
	})
	return items
}

// Range iterates over all device cache items.
func (c *DeviceCache) Range(fn func(deviceID string, item *CacheItem) bool) {
	c.data.Range(func(key, val any) bool {
		deviceID, _ := key.(string)
		item, _ := val.(*CacheItem)
		return fn(deviceID, item)
	})
}

// Len returns the number of devices in the cache.
func (c *DeviceCache) Len() int {
	count := 0
	c.data.Range(func(_, _ any) bool {
		count++
		return true
	})
	return count
}

// Clear removes all devices from the cache.
func (c *DeviceCache) Clear() {
	c.data.Range(func(key, _ any) bool {
		c.data.Delete(key)
		return true
	})
}

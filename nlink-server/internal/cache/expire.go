package cache

import (
	"sync"
	"time"

	"github.com/nlink/nlink-server/pkg/logger"
	"go.uber.org/zap"
)

// ExpiryManager manages background expiration cleanup for device and port forward caches.
type ExpiryManager struct {
	deviceCache      *DeviceCache
	portForwardCache *PortForwardCache
	heartbeatTimeout time.Duration
	ipRecycleInterval time.Duration
	stopCh           chan struct{}
	wg               sync.WaitGroup
	running          bool
	mu               sync.Mutex
}

// NewExpiryManager creates a new ExpiryManager.
func NewExpiryManager(
	deviceCache *DeviceCache,
	portForwardCache *PortForwardCache,
	heartbeatTimeout time.Duration,
	ipRecycleInterval time.Duration,
) *ExpiryManager {
	return &ExpiryManager{
		deviceCache:       deviceCache,
		portForwardCache:  portForwardCache,
		heartbeatTimeout:  heartbeatTimeout,
		ipRecycleInterval: ipRecycleInterval,
		stopCh:            make(chan struct{}),
	}
}

// Start launches the background expiration cleanup goroutines.
func (em *ExpiryManager) Start() {
	em.mu.Lock()
	defer em.mu.Unlock()

	if em.running {
		return
	}

	em.running = true
	em.stopCh = make(chan struct{})

	em.wg.Add(2)
	go em.heartbeatCleanupLoop()
	go em.ipRecycleLoop()

	logger.Get().Info("expiry manager started",
		zap.Duration("heartbeat_timeout", em.heartbeatTimeout),
		zap.Duration("ip_recycle_interval", em.ipRecycleInterval),
	)
}

// Stop halts all background expiration cleanup goroutines.
func (em *ExpiryManager) Stop() {
	em.mu.Lock()
	defer em.mu.Unlock()

	if !em.running {
		return
	}

	em.running = false
	close(em.stopCh)
	em.wg.Wait()

	logger.Get().Info("expiry manager stopped")
}

// IsRunning returns whether the expiry manager is running.
func (em *ExpiryManager) IsRunning() bool {
	em.mu.Lock()
	defer em.mu.Unlock()
	return em.running
}

// heartbeatCleanupLoop periodically removes devices that haven't sent a heartbeat
// within the configured timeout. It also removes their associated port forwarding rules.
func (em *ExpiryManager) heartbeatCleanupLoop() {
	defer em.wg.Done()

	ticker := time.NewTicker(em.heartbeatTimeout)
	defer ticker.Stop()

	for {
		select {
		case <-em.stopCh:
			return
		case <-ticker.C:
			em.cleanExpiredDevices()
		}
	}
}

// ipRecycleLoop periodically checks for devices whose IP addresses
// should be recycled (e.g., devices that have been offline for too long).
func (em *ExpiryManager) ipRecycleLoop() {
	defer em.wg.Done()

	ticker := time.NewTicker(em.ipRecycleInterval)
	defer ticker.Stop()

	for {
		select {
		case <-em.stopCh:
			return
		case <-ticker.C:
			em.recycleExpiredIPs()
		}
	}
}

// cleanExpiredDevices removes devices that have exceeded the heartbeat timeout.
func (em *ExpiryManager) cleanExpiredDevices() {
	now := time.Now()
	var expiredDevices []string

	em.deviceCache.Range(func(deviceID string, item *CacheItem) bool {
		if item != nil && now.Sub(item.LastSeen) > em.heartbeatTimeout {
			expiredDevices = append(expiredDevices, deviceID)
		}
		return true
	})

	for _, deviceID := range expiredDevices {
		// Mark device as offline before removal
		em.deviceCache.UpdateStatus(deviceID, DeviceStatusOffline)

		// Remove associated port forwarding rules
		if em.portForwardCache.Has(deviceID) {
			em.portForwardCache.Delete(deviceID)
			logger.Get().Info("removed port forward rules for expired device",
				zap.String("device_id", deviceID),
			)
		}

		// Remove the device from cache
		em.deviceCache.Delete(deviceID)

		logger.Get().Info("removed expired device",
			zap.String("device_id", deviceID),
			zap.Duration("heartbeat_timeout", em.heartbeatTimeout),
		)
	}

	if len(expiredDevices) > 0 {
		logger.Get().Debug("heartbeat cleanup completed",
			zap.Int("expired_count", len(expiredDevices)),
		)
	}
}

// recycleExpiredIPs handles IP address recycling for offline devices.
func (em *ExpiryManager) recycleExpiredIPs() {
	now := time.Now()
	var recycledCount int

	em.deviceCache.Range(func(deviceID string, item *CacheItem) bool {
		if item == nil {
			return true
		}

		// Only recycle IPs for offline devices
		if item.Status == DeviceStatusOffline &&
			now.Sub(item.LastSeen) > em.ipRecycleInterval {
			// Clear the public IP to signal it can be reused
			item.PublicIP = ""
			item.PublicPort = 0
			recycledCount++
		}
		return true
	})

	if recycledCount > 0 {
		logger.Get().Info("IP recycling completed",
			zap.Int("recycled_count", recycledCount),
		)
	}
}

package device

import (
	"context"
	"database/sql"
	"net"
	"strconv"
	"time"

	"github.com/nlink/nlink-server/internal/cache"
	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/repository"
	"go.uber.org/zap"
)

// LifecycleManager handles device online/offline transitions.
// LifecycleManager 处理设备上下线状态转换。
type LifecycleManager struct {
	deviceRepo repository.DeviceRepository // deviceRepo handles device persistence in MySQL.
	// deviceRepo 处理设备在 MySQL 中的持久化。
	cache *cache.Cache // cache stores device states in memory.
	// cache 在内存中存储设备状态。
	logger *zap.Logger // logger is the structured logger instance.
	// logger 是结构化日志实例。

	// onlineHandler is called when a device comes online.
	// onlineHandler 在设备上线时被调用。
	onlineHandler func(deviceID int64)
	// offlineHandler is called when a device goes offline.
	// offlineHandler 在设备下线时被调用。
	offlineHandler func(deviceID int64)
}

// NewLifecycleManager creates a new LifecycleManager.
// NewLifecycleManager 创建一个新的 LifecycleManager。
func NewLifecycleManager(deviceRepo repository.DeviceRepository, c *cache.Cache, logger *zap.Logger) *LifecycleManager {
	return &LifecycleManager{
		deviceRepo: deviceRepo,
		cache:      c,
		logger:     logger.Named("lifecycle"),
	}
}

// SetOnlineHandler sets the callback for device online events.
// SetOnlineHandler 设置设备上线事件的回调函数。
func (lm *LifecycleManager) SetOnlineHandler(handler func(deviceID int64)) {
	lm.onlineHandler = handler
}

// SetOfflineHandler sets the callback for device offline events.
// SetOfflineHandler 设置设备下线事件的回调函数。
func (lm *LifecycleManager) SetOfflineHandler(handler func(deviceID int64)) {
	lm.offlineHandler = handler
}

// DeviceOnline marks a device as online and triggers associated actions.
// DeviceOnline 将设备标记为上线并触发相关操作。
func (lm *LifecycleManager) DeviceOnline(deviceID int64, connID, deviceName, publicAddr, localAddr string) error {
	// Update cache.
	// 更新缓存。
	lm.cache.MarkDeviceOnline(deviceID, connID)

	// Update device state in cache.
	// 更新缓存中的设备状态。
	if state, ok := lm.cache.GetDevice(deviceID); ok {
		if deviceName != "" {
			state.DeviceName = deviceName
		}
		if publicAddr != "" {
			state.PublicAddr = publicAddr
		}
		if localAddr != "" {
			state.LocalAddr = localAddr
		}
		lm.cache.SetDevice(state)

		// Update database to mark online and refresh addresses.
		// 更新数据库以标记上线并刷新地址。
		publicIP, publicPort, ipv6Addr := parseAddr(publicAddr)

		if err := lm.deviceRepo.UpdateHeartbeat(context.Background(), state.DeviceKey, deviceName, localAddr, publicIP, publicPort, ipv6Addr); err != nil {
			lm.logger.Error("failed to update device online status in db",
				zap.Int64("deviceID", deviceID),
				zap.Error(err),
			)
		}
	}

	lm.logger.Info("device online",
		zap.Int64("deviceID", deviceID),
		zap.String("deviceName", deviceName),
		zap.String("publicAddr", publicAddr),
		zap.String("localAddr", localAddr),
	)

	// Trigger online handler (e.g., load port forward rules).
	// 触发上线回调（例如加载端口转发规则）。
	if lm.onlineHandler != nil {
		go lm.onlineHandler(deviceID)
	}

	return nil
}

// DeviceOffline marks a device as offline and triggers cleanup.
// DeviceOffline 将设备标记为离线并触发清理操作。
func (lm *LifecycleManager) DeviceOffline(deviceID int64) error {
	// Update cache.
	// 更新缓存。
	lm.cache.MarkDeviceOffline(deviceID)

	// Get device key from cache to update database.
	// 从缓存获取设备密钥以更新数据库。
	if state, ok := lm.cache.GetDevice(deviceID); ok {
		// Update database: set status to offline.
		// 更新数据库：设置状态为离线。
		// Parse public address to extract IP and port, handling both IPv4 and IPv6.
		// 解析公网地址以提取 IP 和端口，兼容 IPv4 和 IPv6。
		publicIP, publicPort, ipv6Addr := parseAddr(state.PublicAddr)

		device := &domain.Device{
			ID:         deviceID,
			UserID:     state.UserID,
			DeviceKey:  state.DeviceKey,
			Status:     domain.DeviceStatusOffline,
			VirtualIP:  sql.NullString{String: state.AssignedIP, Valid: state.AssignedIP != ""},
			LanIP:      sql.NullString{String: state.LocalAddr, Valid: state.LocalAddr != ""},
			PublicIP:   sql.NullString{String: publicIP, Valid: publicIP != ""},
			PublicPort: sql.NullInt64{Int64: int64(publicPort), Valid: publicPort > 0},
			IPv6:       sql.NullString{String: ipv6Addr, Valid: ipv6Addr != ""},
		}
		if err := lm.deviceRepo.Update(context.Background(), device); err != nil {
			lm.logger.Error("failed to update device offline status in db",
				zap.Int64("deviceID", deviceID),
				zap.Error(err),
			)
		}
	}

	lm.logger.Info("device offline", zap.Int64("deviceID", deviceID))

	// Trigger offline handler (e.g., close tunnels).
	// 触发下线回调（例如关闭隧道）。
	if lm.offlineHandler != nil {
		go lm.offlineHandler(deviceID)
	}

	return nil
}

// CheckStaleDevices finds and marks stale devices as offline.
// CheckStaleDevices 查找并将超时设备标记为离线。
func (lm *LifecycleManager) CheckStaleDevices() {
	stale := lm.cache.StaleDevices()
	for _, deviceID := range stale {
		lm.logger.Warn("device heartbeat timeout, marking offline",
			zap.Int64("deviceID", deviceID),
		)
		_ = lm.DeviceOffline(deviceID)
	}
}

// StartStaleChecker runs a periodic check for stale devices.
// StartStaleChecker 启动定期检查超时设备的协程。
func (lm *LifecycleManager) StartStaleChecker(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			lm.CheckStaleDevices()
		}
	}()
}

// parseAddr extracts the IP, port, and IPv6 address from a network address string.
// For IPv4 addresses (e.g., "1.2.3.4:8080"), it returns the IP, port, and empty IPv6.
// For IPv6 addresses (e.g., "[2001:db8::1]:8080"), it returns empty IPv4, port, and the IPv6 address.
// parseAddr 从网络地址字符串中提取 IP、端口和 IPv6 地址。
func parseAddr(addr string) (publicIP string, publicPort int, ipv6Addr string) {
	if addr == "" {
		return "", 0, ""
	}
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		// addr may be a bare IP without port.
		host = addr
	} else {
		p, _ := strconv.Atoi(portStr)
		publicPort = p
	}

	ip := net.ParseIP(host)
	if ip == nil {
		return "", publicPort, ""
	}
	if ip.To4() != nil {
		return host, publicPort, ""
	}
	return "", publicPort, host
}

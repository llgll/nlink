package device

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nlink/nlink-server/internal/cache"
	"github.com/nlink/nlink-server/internal/repository"
	"go.uber.org/zap"
)

// HeartbeatProcessor handles device heartbeat updates.
// HeartbeatProcessor 处理设备心跳更新。
type HeartbeatProcessor struct {
	deviceRepo repository.DeviceRepository // deviceRepo handles device persistence in MySQL.
	// deviceRepo 处理设备在 MySQL 中的持久化。
	cache *cache.Cache // cache stores device states in memory.
	// cache 在内存中存储设备状态。
	timeout time.Duration // timeout is the heartbeat expiration duration.
	// timeout 是心跳超时过期时间。
	logger *zap.Logger // logger is the structured logger instance.
	// logger 是结构化日志实例。
}

// NewHeartbeatProcessor creates a new HeartbeatProcessor.
// NewHeartbeatProcessor 创建一个新的 HeartbeatProcessor。
func NewHeartbeatProcessor(deviceRepo repository.DeviceRepository, c *cache.Cache, timeout time.Duration, logger *zap.Logger) *HeartbeatProcessor {
	return &HeartbeatProcessor{
		deviceRepo: deviceRepo,
		cache:      c,
		timeout:    timeout,
		logger:     logger.Named("heartbeat"),
	}
}

// ProcessHeartbeat updates the last seen time for a device in cache and database.
// ProcessHeartbeat 更新设备在缓存和数据库中的最后在线时间。
func (hp *HeartbeatProcessor) ProcessHeartbeat(deviceID int64, deviceName, lanIP string) bool {
	state, ok := hp.cache.GetDevice(deviceID)
	if !ok {
		hp.logger.Warn("heartbeat for unknown device", zap.Int64("deviceID", deviceID))
		return false
	}

	// Update cache.
	// 更新缓存。
	hp.cache.UpdateHeartbeat(deviceID)

	// Update device name and LAN IP in cache if provided.
	// 如果提供了设备名和内网IP，更新缓存。
	if deviceName != "" {
		state.DeviceName = deviceName
	}
	if lanIP != "" {
		state.LocalAddr = lanIP
	}
	hp.cache.SetDevice(state)

	// Update database heartbeat.
	// 更新数据库心跳记录。
	publicIP := ""
	publicPort := 0
	if state.PublicAddr != "" {
		parts := strings.SplitN(state.PublicAddr, ":", 2)
		if len(parts) == 2 {
			publicIP = parts[0]
			fmt.Sscanf(parts[1], "%d", &publicPort)
		}
	}

	if err := hp.deviceRepo.UpdateHeartbeat(context.Background(), state.DeviceKey, deviceName, lanIP, publicIP, publicPort, ""); err != nil {
		hp.logger.Error("failed to update heartbeat in db",
			zap.Int64("deviceID", deviceID),
			zap.Error(err),
		)
	}

	hp.logger.Debug("heartbeat processed", zap.Int64("deviceID", deviceID))
	return true
}

// ProcessHeartbeatWithAddr updates heartbeat and optionally refreshes the public address.
// ProcessHeartbeatWithAddr 更新心跳并可选地刷新公网地址。
func (hp *HeartbeatProcessor) ProcessHeartbeatWithAddr(deviceID int64, publicAddr string) bool {
	state, ok := hp.cache.GetDevice(deviceID)
	if !ok {
		hp.logger.Warn("heartbeat for unknown device", zap.Int64("deviceID", deviceID))
		return false
	}

	state.LastSeen = time.Now()
	// Check if the public address has changed and update it.
	// 检查公网地址是否变化并更新。
	if publicAddr != "" && publicAddr != state.PublicAddr {
		hp.logger.Info("device public address changed",
			zap.Int64("deviceID", deviceID),
			zap.String("oldAddr", state.PublicAddr),
			zap.String("newAddr", publicAddr),
		)
		state.PublicAddr = publicAddr
	}

	hp.cache.SetDevice(state)

	// Update database heartbeat with new address.
	// 使用新地址更新数据库心跳记录。
	publicIP := ""
	publicPort := 0
	if publicAddr != "" {
		parts := strings.SplitN(publicAddr, ":", 2)
		if len(parts) == 2 {
			publicIP = parts[0]
			fmt.Sscanf(parts[1], "%d", &publicPort)
		}
	}

	if err := hp.deviceRepo.UpdateHeartbeat(context.Background(), state.DeviceKey, state.DeviceName, state.LocalAddr, publicIP, publicPort, ""); err != nil {
		hp.logger.Error("failed to update heartbeat in db",
			zap.Int64("deviceID", deviceID),
			zap.Error(err),
		)
	}

	return true
}

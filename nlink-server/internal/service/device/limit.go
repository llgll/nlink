package device

import (
	"context"
	"fmt"

	"github.com/nlink/nlink-server/internal/repository"
	"go.uber.org/zap"
)

// LimitChecker enforces the maximum number of devices per user.
// LimitChecker 强制执行每用户的最大设备数量限制。
type LimitChecker struct {
	deviceRepo repository.DeviceRepository // deviceRepo handles device persistence in MySQL.
	// deviceRepo 处理设备在 MySQL 中的持久化。
	maxDevices int                     // maxDevices is the maximum number of devices allowed per user.
	// maxDevices 是每用户允许的最大设备数量。
	logger     *zap.Logger             // logger is the structured logger instance.
	// logger 是结构化日志实例。
}

// NewLimitChecker creates a new LimitChecker.
// NewLimitChecker 创建一个新的 LimitChecker。
func NewLimitChecker(deviceRepo repository.DeviceRepository, maxDevices int, logger *zap.Logger) *LimitChecker {
	return &LimitChecker{
		deviceRepo: deviceRepo,
		maxDevices: maxDevices,
		logger:     logger.Named("limit-checker"),
	}
}

// CheckLimit returns true if the user has reached or exceeded the device limit.
// CheckLimit 如果用户已达到或超过设备限制则返回 true。
func (lc *LimitChecker) CheckLimit(ctx context.Context, userID int64) (bool, error) {
	count, err := lc.GetCount(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("get device count: %w", err)
	}

	if count >= lc.maxDevices {
		lc.logger.Warn("device limit reached",
			zap.Int64("userID", userID),
			zap.Int("count", count),
			zap.Int("limit", lc.maxDevices),
		)
		return true, nil
	}

	return false, nil
}

// GetCount returns the current number of devices for a user.
// GetCount 返回用户当前的设备数量。
func (lc *LimitChecker) GetCount(ctx context.Context, userID int64) (int, error) {
	devices, err := lc.deviceRepo.GetByUserID(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("query device count: %w", err)
	}
	return len(devices), nil
}

// MaxDevices returns the configured maximum number of devices per user.
// MaxDevices 返回配置的每用户最大设备数量。
func (lc *LimitChecker) MaxDevices() int {
	return lc.maxDevices
}

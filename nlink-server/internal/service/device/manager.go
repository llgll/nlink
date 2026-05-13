package device

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"github.com/nlink/nlink-server/config"
	"github.com/nlink/nlink-server/internal/cache"
	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/repository"
	"github.com/nlink/nlink-server/pkg/codegen"
	"go.uber.org/zap"
)

// Manager defines the interface for device management operations.
// Manager 定义了设备管理操作的接口。
type Manager interface {
	// RegisterDevice registers a new device for a user.
	// RegisterDevice 为用户注册一个新设备。
	RegisterDevice(ctx context.Context, userID int64, name, deviceKey string) (*domain.Device, error)
	// GetDevice retrieves a device by ID.
	// GetDevice 通过 ID 获取设备信息。
	GetDevice(ctx context.Context, deviceID int64) (*domain.Device, error)
	// GetDeviceByCode retrieves a device by its business code.
	// GetDeviceByCode 通过业务Code获取设备信息。
	GetDeviceByCode(ctx context.Context, code string) (*domain.Device, error)
	// GetDeviceByKey retrieves a device by its unique key.
	// GetDeviceByKey 通过设备唯一密钥获取设备信息。
	GetDeviceByKey(ctx context.Context, key string) (*domain.Device, error)
	// GetUserDevices returns all devices for a user.
	// GetUserDevices 返回用户的所有设备。
	GetUserDevices(ctx context.Context, userID int64) ([]*domain.Device, error)
	// UpdateDevice updates device information.
	// UpdateDevice 更新设备信息。
	UpdateDevice(ctx context.Context, device *domain.Device) error
	// DeleteDevice removes a device.
	// DeleteDevice 删除一个设备。
	DeleteDevice(ctx context.Context, deviceID int64) error
	// GetDeviceCount returns the number of devices for a user.
	// GetDeviceCount 返回用户的设备数量。
	GetDeviceCount(ctx context.Context, userID int64) (int, error)
	// DeviceOnline marks a device as online and updates its info in cache and DB.
	// DeviceOnline 将设备标记为上线，并更新缓存和数据库中的设备信息。
	DeviceOnline(ctx context.Context, deviceID int64, connID, deviceName, publicAddr, localAddr string) error
	// DeviceOffline marks a device as offline and updates cache and DB.
	// DeviceOffline 将设备标记为离线，并更新缓存和数据库。
	DeviceOffline(ctx context.Context, deviceID int64) error
	// StartStaleChecker starts a background goroutine that periodically checks
	// for devices whose heartbeat has timed out, and marks them offline.
	// StartStaleChecker 启动后台协程，定期检查心跳超时的设备并标记为离线。
	StartStaleChecker(interval time.Duration)
	// AssignVirtualIP assigns a virtual IP to a device (mesh join).
	// AssignVirtualIP 为设备分配虚拟 IP（加入组网）。
	AssignVirtualIP(ctx context.Context, deviceID int64, virtualIP string) error
	// ReleaseVirtualIP removes the virtual IP from a device (mesh leave).
	// ReleaseVirtualIP 移除设备的虚拟 IP（退出组网）。
	ReleaseVirtualIP(ctx context.Context, deviceID int64) error
	// GetMeshDevices returns all devices that have a virtual IP assigned.
	// GetMeshDevices 返回所有已分配虚拟 IP 的设备。
	GetMeshDevices(ctx context.Context) ([]*domain.Device, error)
}

// DeviceEventHandler is called when device state changes.
// DeviceEventHandler 在设备状态变化时被调用。
type DeviceEventHandler interface {
	// OnDeviceOnline is triggered when a device comes online.
	// OnDeviceOnline 在设备上线时触发。
	OnDeviceOnline(deviceID int64)
	// OnDeviceOffline is triggered when a device goes offline.
	// OnDeviceOffline 在设备下线时触发。
	OnDeviceOffline(deviceID int64)
}

// manager is the concrete implementation of Manager.
// manager 是 Manager 接口的具体实现。
type manager struct {
	deviceRepo repository.DeviceRepository // deviceRepo handles device persistence in MySQL.
	// deviceRepo 处理设备在 MySQL 中的持久化。
	cache *cache.Cache // cache stores device states in memory.
	// cache 在内存中存储设备状态。
	config config.Config // config holds application configuration.
	// config 持有应用程序配置。
	logger *zap.Logger // logger is the structured logger instance.
	// logger 是结构化日志实例。
	limit *LimitChecker // limit enforces per-user device count limits.
	// limit 执行每用户设备数量限制。
	lifecycle *LifecycleManager // lifecycle manages device online/offline transitions.
	// lifecycle 管理设备上下线状态转换。
}

// NewManager creates a new device Manager.
// NewManager 创建一个新的设备管理器。
func NewManager(deviceRepo repository.DeviceRepository, c *cache.Cache, cfg config.Config, logger *zap.Logger) Manager {
	m := &manager{
		deviceRepo: deviceRepo,
		cache:      c,
		config:     cfg,
		logger:     logger.Named("device-manager"),
	}
	m.limit = NewLimitChecker(deviceRepo, cfg.User.MaxDevices, logger)
	m.lifecycle = NewLifecycleManager(deviceRepo, c, logger)
	return m
}

func (m *manager) RegisterDevice(ctx context.Context, userID int64, name, deviceKey string) (*domain.Device, error) {
	// Check device limit.
	// 检查设备数量限制。
	exceeded, err := m.limit.CheckLimit(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("check device limit: %w", err)
	}
	if exceeded {
		return nil, fmt.Errorf("device limit exceeded for user %d", userID)
	}

	now := time.Now()
	device := &domain.Device{
		DeviceCode: codegen.Generate(codegen.EntityDevice),
		UserID:     userID,
		DeviceKey:  deviceKey,
		DeviceName: name,
		Status:     domain.DeviceStatusOffline,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	// Insert into database.
	// 插入数据库。
	if err := m.deviceRepo.Create(ctx, device); err != nil {
		return nil, fmt.Errorf("create device in db: %w", err)
	}

	// Cache device.
	// 缓存设备信息。
	state := deviceToCache(device)
	m.cache.SetDevice(state)
	m.cache.SetDeviceKeyMapping(deviceKey, state)
	m.cache.AddUserDevice(userID, device.ID)

	m.logger.Info("device registered",
		zap.Int64("userID", userID),
		zap.String("name", name),
		zap.Int64("deviceID", device.ID),
	)
	return device, nil
}

// deviceFromCache converts a cache DeviceState to a domain.Device.
// deviceFromCache 将缓存中的 DeviceState 转换为 domain.Device。
func deviceFromCache(state *cache.DeviceState) *domain.Device {
	d := &domain.Device{
		ID:         state.DeviceID,
		DeviceCode: state.DeviceCode,
		UserID:     state.UserID,
		DeviceKey:  state.DeviceKey,
		DeviceName: state.DeviceName,
	}
	if state.Online {
		d.Status = domain.DeviceStatusOnline
	} else {
		d.Status = domain.DeviceStatusOffline
	}
	if state.AssignedIP != "" {
		d.VirtualIP = sql.NullString{String: state.AssignedIP, Valid: true}
	}
	if state.LocalAddr != "" {
		d.LanIP = sql.NullString{String: state.LocalAddr, Valid: true}
	}
	if state.PublicAddr != "" {
		d.PublicIP = sql.NullString{String: state.PublicAddr, Valid: true}
	}
	if state.NATType != 0 {
		d.NatType = sql.NullString{String: fmt.Sprintf("%d", state.NATType), Valid: true}
	}
	return d
}

// deviceToCache converts a domain.Device to a cache DeviceState.
// deviceToCache 将 domain.Device 转换为缓存中的 DeviceState。
func deviceToCache(d *domain.Device) *cache.DeviceState {
	state := &cache.DeviceState{
		DeviceID:   d.ID,
		DeviceCode: d.DeviceCode,
		UserID:     d.UserID,
		DeviceKey:  d.DeviceKey,
		DeviceName: d.DeviceName,
		Online:     d.Status == domain.DeviceStatusOnline,
	}
	if d.VirtualIP.Valid {
		state.AssignedIP = d.VirtualIP.String
	}
	if d.LanIP.Valid {
		state.LocalAddr = d.LanIP.String
	}
	if d.PublicIP.Valid {
		state.PublicAddr = d.PublicIP.String
	}
	if d.NatType.Valid {
		// Parse NAT type string to int
		fmt.Sscanf(d.NatType.String, "%d", &state.NATType)
	}
	if d.LastHeartbeat.Valid {
		state.LastSeen = d.LastHeartbeat.Time
	}
	return state
}

func (m *manager) GetDevice(ctx context.Context, deviceID int64) (*domain.Device, error) {
	// Check cache first.
	// 优先检查缓存。
	if state, ok := m.cache.GetDevice(deviceID); ok {
		return deviceFromCache(state), nil
	}

	// Query database.
	// 查询数据库。
	device, err := m.deviceRepo.GetByID(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("get device from db: %w", err)
	}
	if device == nil {
		return nil, fmt.Errorf("device not found: %d", deviceID)
	}

	// Update cache with DB result.
	// 用数据库结果更新缓存。
	state := deviceToCache(device)
	m.cache.SetDevice(state)
	m.cache.SetDeviceKeyMapping(device.DeviceKey, state)
	m.cache.AddUserDevice(device.UserID, device.ID)

	return device, nil
}

func (m *manager) GetDeviceByCode(ctx context.Context, code string) (*domain.Device, error) {
	// Query database by device_code.
	// 通过 device_code 查询数据库。
	device, err := m.deviceRepo.GetByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("get device by code from db: %w", err)
	}
	if device == nil {
		return nil, fmt.Errorf("device not found: %s", code)
	}

	// Update cache with DB result.
	state := deviceToCache(device)
	m.cache.SetDevice(state)
	m.cache.SetDeviceKeyMapping(device.DeviceKey, state)
	m.cache.AddUserDevice(device.UserID, device.ID)

	return device, nil
}

func (m *manager) GetDeviceByKey(ctx context.Context, key string) (*domain.Device, error) {
	// Check cache first.
	// 优先检查缓存。
	if state, ok := m.cache.GetDeviceByKey(key); ok {
		return deviceFromCache(state), nil
	}

	// Query database by device_key.
	// 通过 device_key 查询数据库。
	device, err := m.deviceRepo.GetByDeviceKey(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("get device by key from db: %w", err)
	}
	if device == nil {
		return nil, fmt.Errorf("device not found by key: %s", key)
	}

	// Update cache with DB result.
	// 用数据库结果更新缓存。
	state := deviceToCache(device)
	m.cache.SetDevice(state)
	m.cache.SetDeviceKeyMapping(device.DeviceKey, state)
	m.cache.AddUserDevice(device.UserID, device.ID)

	return device, nil
}

func (m *manager) GetUserDevices(ctx context.Context, userID int64) ([]*domain.Device, error) {
	// Try cache first.
	// 优先尝试缓存。
	deviceIDs := m.cache.GetUserDevices(userID)
	if len(deviceIDs) > 0 {
		devices := make([]*domain.Device, 0, len(deviceIDs))
		for _, id := range deviceIDs {
			if d, err := m.GetDevice(ctx, id); err == nil {
				devices = append(devices, d)
			}
		}
		if len(devices) > 0 {
			return devices, nil
		}
	}

	// Cache is empty, query database.
	// 缓存为空，查询数据库。
	dbDevices, err := m.deviceRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get devices from db: %w", err)
	}

	// Populate cache with DB results.
	// 用数据库结果填充缓存。
	for _, d := range dbDevices {
		state := deviceToCache(d)
		m.cache.SetDevice(state)
		m.cache.SetDeviceKeyMapping(d.DeviceKey, state)
		m.cache.AddUserDevice(d.UserID, d.ID)
	}
	// TODO dbDevices 根据 status 倒叙排序
	sort.Slice(dbDevices, func(i, j int) bool {
		return dbDevices[i].Status > dbDevices[j].Status
	})
	return dbDevices, nil
}

func (m *manager) UpdateDevice(ctx context.Context, device *domain.Device) error {
	// Update database.
	// 更新数据库。
	if err := m.deviceRepo.Update(ctx, device); err != nil {
		return fmt.Errorf("update device in db: %w", err)
	}

	// Update cache.
	// 更新缓存。
	state := deviceToCache(device)
	m.cache.SetDevice(state)
	m.cache.SetDeviceKeyMapping(device.DeviceKey, state)

	return nil
}

func (m *manager) DeleteDevice(ctx context.Context, deviceID int64) error {
	// Delete from database.
	// 从数据库中删除。
	if err := m.deviceRepo.Delete(ctx, deviceID); err != nil {
		return fmt.Errorf("delete device from db: %w", err)
	}

	// Remove from cache.
	// 从缓存中移除。
	m.cache.RemoveDevice(deviceID)

	m.logger.Info("device deleted", zap.Int64("deviceID", deviceID))
	return nil
}

func (m *manager) GetDeviceCount(ctx context.Context, userID int64) (int, error) {
	return m.limit.GetCount(ctx, userID)
}

func (m *manager) DeviceOnline(ctx context.Context, deviceID int64, connID, deviceName, publicAddr, localAddr string) error {
	return m.lifecycle.DeviceOnline(deviceID, connID, deviceName, publicAddr, localAddr)
}

func (m *manager) DeviceOffline(ctx context.Context, deviceID int64) error {
	return m.lifecycle.DeviceOffline(deviceID)
}

func (m *manager) StartStaleChecker(interval time.Duration) {
	m.lifecycle.StartStaleChecker(interval)
}

func (m *manager) AssignVirtualIP(ctx context.Context, deviceID int64, virtualIP string) error {
	device, err := m.GetDevice(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("get device: %w", err)
	}

	device.VirtualIP = sql.NullString{String: virtualIP, Valid: true}
	if err := m.UpdateDevice(ctx, device); err != nil {
		return fmt.Errorf("update device virtual_ip: %w", err)
	}

	m.logger.Info("virtual IP assigned",
		zap.Int64("deviceID", deviceID),
		zap.String("virtualIP", virtualIP),
	)
	return nil
}

func (m *manager) ReleaseVirtualIP(ctx context.Context, deviceID int64) error {
	device, err := m.GetDevice(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("get device: %w", err)
	}

	device.VirtualIP = sql.NullString{String: "", Valid: false}
	if err := m.UpdateDevice(ctx, device); err != nil {
		return fmt.Errorf("update device virtual_ip: %w", err)
	}

	m.logger.Info("virtual IP released",
		zap.Int64("deviceID", deviceID),
	)
	return nil
}

func (m *manager) GetMeshDevices(ctx context.Context) ([]*domain.Device, error) {
	return m.deviceRepo.ListByVirtualIP(ctx)
}

package platform

import "net"

// TUNInterface 虚拟网卡接口（各平台实现）
type TUNInterface interface {
	Create(name string, ip net.IP, mtu int) error
	Read(buf []byte) (int, error)
	Write(buf []byte) (int, error)
	Close() error
}

// RouteInterface 路由管理接口（各平台实现）
type RouteInterface interface {
	AddRoute(cidr string, tunName string) error
	DeleteRoute(cidr string) error
	GetRoutes() ([]Route, error)
	Cleanup() error
}

// Route 路由条目
type Route struct {
	CIDR    string
	TunName string
}

// ServiceInterface 服务管理接口（各平台实现）
type ServiceInterface interface {
	Install() error
	Uninstall() error
	Start() error
	Stop() error
	Restart() error
	Status() (ServiceStatus, error)
}

// ServiceStatus 服务状态
type ServiceStatus int

const (
	ServiceUnknown ServiceStatus = iota
	ServiceRunning
	ServiceStopped
	ServiceError
)

// StorageInterface 存储路径接口（各平台实现）
type StorageInterface interface {
	GetDataDir() string
	GetConfigPath() string
	GetLogPath() string
}

// DeviceIdentity 设备唯一标识接口（各平台实现）
// 同一设备每次调用返回的值必须一致
// Windows: BIOS UUID
// Linux: /etc/machine-id
// macOS: IOPlatformUUID
// Android/iOS: 系统分配的唯一标识
type DeviceIdentity interface {
	// GetDeviceKey 获取设备唯一标识符
	// 返回值在同一物理设备上必须始终相同
	GetDeviceKey() (string, error)
}

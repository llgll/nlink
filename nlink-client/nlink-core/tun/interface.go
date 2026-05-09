package tun

import "net"

// Device TUN设备接口（由平台层实现）
type Device interface {
	Create(name string, ip net.IP, mtu int) error
	Read(buf []byte) (int, error)
	Write(buf []byte) (int, error)
	Close() error
}

// Route 路由接口（由平台层实现）
type Route interface {
	AddRoute(cidr string, tunName string) error
	DeleteRoute(cidr string) error
	GetRoutes() ([]RouteEntry, error)
	Cleanup() error
}

// RouteEntry 路由条目
type RouteEntry struct {
	CIDR    string
	TunName string
}

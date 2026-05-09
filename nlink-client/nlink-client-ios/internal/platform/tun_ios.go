package platform

import "net"

// iOSNetworkExtension iOS NetworkExtension TUN实现
type iOSNetworkExtension struct {
	name    string
	ip      net.IP
	mtu     int
	running bool
}

// NewiOSNetworkExtension 创建iOS NetworkExtension实例
func NewiOSNetworkExtension() *iOSNetworkExtension {
	return &iOSNetworkExtension{}
}

// Create 创建虚拟网卡
func (n *iOSNetworkExtension) Create(name string, ip net.IP, mtu int) error {
	n.name = name
	n.ip = ip
	n.mtu = mtu
	// TODO: 通过Swift桥接调用NEPacketTunnelProvider
	return nil
}

// Read 读取数据包
func (n *iOSNetworkExtension) Read(buf []byte) (int, error) {
	return 0, nil
}

// Write 写入数据包
func (n *iOSNetworkExtension) Write(buf []byte) (int, error) {
	return 0, nil
}

// Close 关闭
func (n *iOSNetworkExtension) Close() error {
	n.running = false
	return nil
}

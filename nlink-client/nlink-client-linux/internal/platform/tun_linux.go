package platform

import "net"

// LinuxTUN Linux TUN设备实现
type LinuxTUN struct {
	fd   int
	name string
	ip   net.IP
	mtu  int
}

// NewLinuxTUN 创建Linux TUN设备实例
func NewLinuxTUN() *LinuxTUN {
	return &LinuxTUN{}
}

// Create 创建虚拟网卡
func (t *LinuxTUN) Create(name string, ip net.IP, mtu int) error {
	t.name = name
	t.ip = ip
	t.mtu = mtu
	// TODO: 打开/dev/net/tun，配置IFF_TUN
	return nil
}

// Read 读取数据包
func (t *LinuxTUN) Read(buf []byte) (int, error) {
	// TODO: syscall.Read
	return 0, nil
}

// Write 写入数据包
func (t *LinuxTUN) Write(buf []byte) (int, error) {
	// TODO: syscall.Write
	return 0, nil
}

// Close 关闭设备
func (t *LinuxTUN) Close() error {
	// TODO: syscall.Close
	return nil
}

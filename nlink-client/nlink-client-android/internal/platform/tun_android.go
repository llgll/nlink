package platform

import "net"

// AndroidVPN Android VpnService TUN实现
type AndroidVPN struct {
	name    string
	ip      net.IP
	mtu     int
	running bool
}

// NewAndroidVPN 创建Android VPN实例
func NewAndroidVPN() *AndroidVPN {
	return &AndroidVPN{}
}

// Create 创建虚拟网卡
func (v *AndroidVPN) Create(name string, ip net.IP, mtu int) error {
	v.name = name
	v.ip = ip
	v.mtu = mtu
	// TODO: 通过JNI调用VpnService.Builder
	return nil
}

// Read 读取数据包
func (v *AndroidVPN) Read(buf []byte) (int, error) {
	// TODO: 从VpnService ParcelFileDescriptor读取
	return 0, nil
}

// Write 写入数据包
func (v *AndroidVPN) Write(buf []byte) (int, error) {
	// TODO: 写入VpnService ParcelFileDescriptor
	return 0, nil
}

// Close 关闭
func (v *AndroidVPN) Close() error {
	v.running = false
	return nil
}

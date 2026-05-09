package nat

import (
	"fmt"
	"net"
	"time"

	"github.com/nlink/core/logger"
)

// NATType NAT类型
type NATType int

const (
	NATUnknown NATType = iota
	NATSymmetric
	NATPortRestricted
	NATCone
	NATNone
)

func (t NATType) String() string {
	switch t {
	case NATNone:
		return "None"
	case NATCone:
		return "Cone"
	case NATPortRestricted:
		return "PortRestricted"
	case NATSymmetric:
		return "Symmetric"
	default:
		return "Unknown"
	}
}

// PunchStrategy 打洞策略
type PunchStrategy struct {
	UseUDP    bool
	UseTCP    bool
	RelayOnly bool
}

// Detector NAT探测器
type Detector struct {
	stunServers []string
	timeout     time.Duration
}

// NewDetector 创建NAT探测器
func NewDetector(stunServers []string, timeout time.Duration) *Detector {
	return &Detector{
		stunServers: stunServers,
		timeout:     timeout,
	}
}

// Detect 探测NAT类型
func (d *Detector) Detect() (NATType, error) {
	if len(d.stunServers) == 0 {
		return NATUnknown, fmt.Errorf("no STUN servers configured")
	}

	logger.Infof("Starting NAT detection...")

	// TODO: 实现STUN协议探测
	// 1. 向STUN服务器A发送绑定请求，获取公网IP1
	// 2. 向STUN服务器B发送绑定请求，获取公网IP2
	// 3. 比较IP1和IP2判断NAT类型

	return NATCone, nil
}

// GetStrategy 根据NAT类型获取打洞策略
func GetStrategy(natType NATType) PunchStrategy {
	switch natType {
	case NATCone:
		return PunchStrategy{UseUDP: true, UseTCP: false, RelayOnly: false}
	case NATPortRestricted:
		return PunchStrategy{UseUDP: true, UseTCP: true, RelayOnly: false}
	case NATSymmetric:
		return PunchStrategy{UseUDP: false, UseTCP: true, RelayOnly: false}
	default:
		return PunchStrategy{UseUDP: false, UseTCP: false, RelayOnly: true}
	}
}

// GetLocalIP 获取本机局域网IP
func GetLocalIP() (string, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).IP.String(), nil
}

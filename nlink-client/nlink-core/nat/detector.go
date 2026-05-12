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
		return NATUnknown, fmt.Errorf("未配置 STUN 服务器")
	}
	logger.Infof("开始 NAT 探测...")
	client := NewSTUNClient(d.stunServers[0], d.timeout)
	result, err := client.Bind()
	if err != nil {
		return NATUnknown, fmt.Errorf("STUN 绑定失败: %w", err)
	}
	logger.Infof("STUN 结果: %s:%d", result.PublicIP, result.PublicPort)
	localIP, err := GetLocalIP()
	if err != nil {
		return NATUnknown, fmt.Errorf("获取本地IP失败: %w", err)
	}
	if localIP == result.PublicIP.String() {
		logger.Infof("未检测到 NAT")
		return NATNone, nil
	}
	if len(d.stunServers) > 1 {
		client2 := NewSTUNClient(d.stunServers[1], d.timeout)
		result2, err := client2.Bind()
		if err == nil {
			if result.PublicIP.Equal(result2.PublicIP) && result.PublicPort == result2.PublicPort {
				return NATCone, nil
			} else if result.PublicIP.Equal(result2.PublicIP) {
				return NATPortRestricted, nil
			} else {
				return NATSymmetric, nil
			}
		}
	}
	return NATCone, nil
}

// DetectWithResult 探测NAT类型并返回公网地址
func (d *Detector) DetectWithResult() (NATType, string, int, error) {
	if len(d.stunServers) == 0 {
		return NATUnknown, "", 0, fmt.Errorf("未配置 STUN 服务器")
	}
	client := NewSTUNClient(d.stunServers[0], d.timeout)
	result, err := client.Bind()
	if err != nil {
		return NATUnknown, "", 0, err
	}
	natType, err := d.Detect()
	return natType, result.PublicIP.String(), result.PublicPort, err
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

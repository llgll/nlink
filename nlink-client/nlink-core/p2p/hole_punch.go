package p2p

import (
	"fmt"
	"net"
	"time"

	"github.com/nlink/core/logger"
)

// HolePuncher 打洞协调器
type HolePuncher struct {
	udpPuncher *UDPPuncher
	tcpPuncher *TCPPuncher
	timeout    time.Duration
}

// NewHolePuncher 创建打洞协调器
func NewHolePuncher(timeout time.Duration) *HolePuncher {
	return &HolePuncher{
		udpPuncher: NewUDPPuncher(timeout),
		tcpPuncher: NewTCPPuncher(timeout),
		timeout:    timeout,
	}
}

// PunchResult 打洞结果
type PunchResult struct {
	ConnType string
	Conn     net.Conn
	Success  bool
}

// Execute 执行打洞（UDP优先，TCP兜底）
func (h *HolePuncher) Execute(targetDeviceID string, remoteIP net.IP, remotePort int, useUDP, useTCP bool) (*PunchResult, error) {
	logger.Infof("开始打洞到 %s (UDP: %v, TCP: %v)", targetDeviceID, useUDP, useTCP)

	// 尝试UDP打洞
	if useUDP {
		conn, err := h.udpPuncher.Punch(0, remoteIP, remotePort)
		if err == nil {
			return &PunchResult{
				ConnType: "udp",
				Conn:     conn,
				Success:  true,
			}, nil
		}
		logger.Warnf("UDP 打洞失败: %v", err)
	}

	// 尝试TCP打洞
	if useTCP {
		conn, err := h.tcpPuncher.Punch(0, remoteIP, remotePort)
		if err == nil {
			return &PunchResult{
				ConnType: "tcp",
				Conn:     conn,
				Success:  true,
			}, nil
		}
		logger.Warnf("TCP 打洞失败: %v", err)
	}

	return &PunchResult{Success: false}, fmt.Errorf("所有打洞方式均失败")
}

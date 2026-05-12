package p2p

import (
	"fmt"
	"net"
	"time"

	"github.com/nlink/core/logger"
)

// UDPPuncher UDP打洞器
type UDPPuncher struct {
	timeout time.Duration
}

// NewUDPPuncher 创建UDP打洞器
func NewUDPPuncher(timeout time.Duration) *UDPPuncher {
	return &UDPPuncher{timeout: timeout}
}

// Punch 执行UDP打洞
func (p *UDPPuncher) Punch(localPort int, remoteIP net.IP, remotePort int) (*net.UDPConn, error) {
	logger.Infof("UDP 打洞: 本地:%d -> %s:%d", localPort, remoteIP, remotePort)

	// 绑定本地端口
	localAddr := &net.UDPAddr{Port: localPort}
	conn, err := net.ListenUDP("udp", localAddr)
	if err != nil {
		return nil, fmt.Errorf("UDP 监听失败: %w", err)
	}

	// 设置超时
	conn.SetDeadline(time.Now().Add(p.timeout))

	// 发送打洞包
	remoteAddr := &net.UDPAddr{IP: remoteIP, Port: remotePort}
	punchData := []byte("NLINK_PUNCH")

	for i := 0; i < 3; i++ {
		if _, err := conn.WriteToUDP(punchData, remoteAddr); err != nil {
			logger.Warnf("发送打洞包失败: %v", err)
		}
		time.Sleep(500 * time.Millisecond)
	}

	// 等待响应
	buf := make([]byte, 1024)
	n, addr, err := conn.ReadFromUDP(buf)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("UDP 打洞超时: %w", err)
	}

	logger.Infof("UDP 打洞成功，来源: %s，接收 %d 字节", addr, n)
	return conn, nil
}

package p2p

import (
	"fmt"
	"net"
	"time"

	"github.com/nlink/core/logger"
)

// TCPPuncher TCP打洞器
type TCPPuncher struct {
	timeout time.Duration
}

// NewTCPPuncher 创建TCP打洞器
func NewTCPPuncher(timeout time.Duration) *TCPPuncher {
	return &TCPPuncher{timeout: timeout}
}

// Punch 执行TCP打洞
func (p *TCPPuncher) Punch(localPort int, remoteIP net.IP, remotePort int) (*net.TCPConn, error) {
	logger.Infof("TCP punch: local:%d -> %s:%d", localPort, remoteIP, remotePort)

	// 创建TCP监听
	localAddr := &net.TCPAddr{Port: localPort}
	listener, err := net.ListenTCP("tcp", localAddr)
	if err != nil {
		return nil, fmt.Errorf("listen TCP failed: %w", err)
	}
	defer listener.Close()

	// 设置超时
	listener.SetDeadline(time.Now().Add(p.timeout))

	// 同时发起连接（SYN打洞）
	remoteAddr := &net.TCPAddr{IP: remoteIP, Port: remotePort}
	go func() {
		conn, err := net.DialTimeout("tcp", remoteAddr.String(), p.timeout)
		if err == nil {
			conn.Close()
		}
	}()

	// 等待对方连接进来
	conn, err := listener.Accept()
	if err != nil {
		return nil, fmt.Errorf("TCP punch timeout: %w", err)
	}

	tcpConn := conn.(*net.TCPConn)
	logger.Infof("TCP punch success from %s", conn.RemoteAddr())
	return tcpConn, nil
}

package p2p

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/nlink/core/logger"
)

// Engine P2P引擎
type Engine struct {
	sessions map[string]*Session
	mu       sync.RWMutex
	stopCh   chan struct{}
}

// NewEngine 创建P2P引擎
func NewEngine() *Engine {
	return &Engine{
		sessions: make(map[string]*Session),
		stopCh:   make(chan struct{}),
	}
}

// Punch 执行P2P打洞
func (e *Engine) Punch(targetDeviceID string, remoteIP net.IP, remotePort int) (*Session, error) {
	logger.Infof("Starting P2P punch to %s (%s:%d)", targetDeviceID, remoteIP, remotePort)

	// 检查是否已有会话
	if session, ok := e.GetSession(targetDeviceID); ok && session.Established {
		return session, nil
	}

	// 创建新会话
	session := NewSession(targetDeviceID)

	// 尝试UDP打洞
	if err := e.udpPunch(session, remoteIP, remotePort); err == nil {
		session.Established = true
		session.ConnType = "udp"
		e.SetSession(targetDeviceID, session)
		logger.Infof("P2P UDP punch success to %s", targetDeviceID)
		return session, nil
	}

	// 尝试TCP打洞
	if err := e.tcpPunch(session, remoteIP, remotePort); err == nil {
		session.Established = true
		session.ConnType = "tcp"
		e.SetSession(targetDeviceID, session)
		logger.Infof("P2P TCP punch success to %s", targetDeviceID)
		return session, nil
	}

	return nil, fmt.Errorf("P2P punch failed to %s", targetDeviceID)
}

func (e *Engine) udpPunch(session *Session, remoteIP net.IP, remotePort int) error {
	// TODO: 实现UDP打洞
	// 1. 本地监听UDP端口
	// 2. 向远程发送UDP打洞包
	// 3. 等待远程响应
	// 4. 建立双向UDP通信
	time.Sleep(100 * time.Millisecond) // 模拟打洞
	return fmt.Errorf("UDP punch not implemented")
}

func (e *Engine) tcpPunch(session *Session, remoteIP net.IP, remotePort int) error {
	// TODO: 实现TCP打洞
	// 1. 本地监听TCP端口
	// 2. 同时向远程发起TCP连接
	// 3. 利用SYN包打穿NAT
	// 4. 建立TCP连接
	time.Sleep(100 * time.Millisecond) // 模拟打洞
	return fmt.Errorf("TCP punch not implemented")
}

// GetSession 获取P2P会话
func (e *Engine) GetSession(deviceID string) (*Session, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	session, ok := e.sessions[deviceID]
	return session, ok
}

// SetSession 设置P2P会话
func (e *Engine) SetSession(deviceID string, session *Session) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.sessions[deviceID] = session
}

// CloseSession 关闭会话
func (e *Engine) CloseSession(deviceID string) {
	e.mu.Lock()
	session, ok := e.sessions[deviceID]
	if ok {
		delete(e.sessions, deviceID)
	}
	e.mu.Unlock()

	if ok && session.Conn != nil {
		session.Conn.Close()
	}
}

// Stop 停止引擎
func (e *Engine) Stop() {
	close(e.stopCh)
	e.mu.Lock()
	for _, session := range e.sessions {
		if session.Conn != nil {
			session.Conn.Close()
		}
	}
	e.sessions = make(map[string]*Session)
	e.mu.Unlock()
}

// GetSessionCount 获取会话数量
func (e *Engine) GetSessionCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.sessions)
}

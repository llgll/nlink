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
	logger.Infof("开始 P2P 打洞到 %s (%s:%d)", targetDeviceID, remoteIP, remotePort)

	if session, ok := e.GetSession(targetDeviceID); ok && session.Established {
		return session, nil
	}

	session := NewSession(targetDeviceID)
	puncher := NewHolePuncher(10 * time.Second)
	result, err := puncher.Execute(targetDeviceID, remoteIP, remotePort, true, true)
	if err == nil && result.Success {
		session.Established = true
		session.ConnType = result.ConnType
		session.Conn = result.Conn
		session.RemoteIP = remoteIP.String()
		session.RemotePort = remotePort
		e.SetSession(targetDeviceID, session)
		logger.Infof("P2P 打洞成功到 %s，方式: %s", targetDeviceID, result.ConnType)
		return session, nil
	}
	return nil, fmt.Errorf("P2P 打洞失败到 %s", targetDeviceID)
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

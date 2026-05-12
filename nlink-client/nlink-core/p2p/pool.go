package p2p

import (
	"net"
	"sync"
	"time"

	"github.com/nlink/core/logger"
)

// ConnMode 连接模式
type ConnMode int

const (
	ConnModeNone     ConnMode = iota // 无连接
	ConnModeDirect                   // P2P直连
	ConnModeRelay                    // 中转模式
	ConnModeWaiting                  // 等待目标上线
	ConnModePunching                 // 正在打洞
)

func (m ConnMode) String() string {
	switch m {
	case ConnModeNone:
		return "None"
	case ConnModeDirect:
		return "Direct"
	case ConnModeRelay:
		return "Relay"
	case ConnModeWaiting:
		return "Waiting"
	case ConnModePunching:
		return "Punching"
	default:
		return "Unknown"
	}
}

// SharedP2PConn 共享P2P连接
type SharedP2PConn struct {
	TargetDeviceCode string
	TargetDeviceID   int64
	Mode             ConnMode
	Conn             net.Conn
	ConnType         string // "udp", "tcp"
	RefCount         int
	refMu            sync.Mutex
	readyCh          chan struct{} // 打洞完成信号
	mu               sync.RWMutex
	LastActive       time.Time
	CreatedAt        time.Time
}

// Pool 共享P2P连接池
type Pool struct {
	connections map[string]*SharedP2PConn // targetDeviceCode -> conn
	mu          sync.RWMutex
	engine      *Engine
	stopCh      chan struct{}
}

// NewPool 创建连接池
func NewPool(engine *Engine) *Pool {
	return &Pool{
		connections: make(map[string]*SharedP2PConn),
		engine:      engine,
		stopCh:      make(chan struct{}),
	}
}

// GetOrCreate 获取或创建到目标设备的连接
// 返回值：连接、是否新建、错误
func (p *Pool) GetOrCreate(targetCode string, targetID int64, remoteIP net.IP, remotePort int) (*SharedP2PConn, error) {
	p.mu.RLock()
	conn, exists := p.connections[targetCode]
	p.mu.RUnlock()

	if exists {
		conn.refMu.Lock()
		conn.RefCount++
		conn.refMu.Unlock()

		// 如果正在打洞，等待完成
		if conn.Mode == ConnModePunching {
			logger.Infof("等待打洞完成: %s", targetCode)
			select {
			case <-conn.readyCh:
				// 打洞完成
			case <-time.After(35 * time.Second):
				// 超时
				conn.mu.Lock()
				conn.Mode = ConnModeRelay
				conn.mu.Unlock()
				logger.Warnf("打洞超时，降级为中转: %s", targetCode)
			}
		}

		conn.mu.Lock()
		conn.LastActive = time.Now()
		conn.mu.Unlock()

		logger.Infof("复用到 %s 的连接 (模式=%s, 引用计数=%d)", targetCode, conn.Mode, conn.RefCount)
		return conn, nil
	}

	// 创建新连接
	conn = &SharedP2PConn{
		TargetDeviceCode: targetCode,
		TargetDeviceID:   targetID,
		Mode:             ConnModePunching,
		RefCount:         1,
		readyCh:          make(chan struct{}),
		LastActive:       time.Now(),
		CreatedAt:        time.Now(),
	}

	p.mu.Lock()
	p.connections[targetCode] = conn
	p.mu.Unlock()

	// 异步打洞
	go p.punch(conn, remoteIP, remotePort)

	return conn, nil
}

// punch 执行P2P打洞
func (p *Pool) punch(conn *SharedP2PConn, remoteIP net.IP, remotePort int) {
	targetCode := conn.TargetDeviceCode
	logger.Infof("开始打洞到 %s (%s:%d)", targetCode, remoteIP, remotePort)

	if remoteIP == nil || remoteIP.String() == "0.0.0.0" {
		// 目标地址无效，标记等待
		conn.mu.Lock()
		conn.Mode = ConnModeWaiting
		conn.mu.Unlock()
		close(conn.readyCh)
		logger.Warnf("%s 的远程IP无效，标记为等待中", targetCode)
		return
	}

	// 执行打洞
	session, err := p.engine.Punch(targetCode, remoteIP, remotePort)
	if err != nil {
		// 打洞失败，降级中转
		conn.mu.Lock()
		conn.Mode = ConnModeRelay
		conn.mu.Unlock()
		close(conn.readyCh)
		logger.Warnf("向 %s 打洞失败，降级为中转: %v", targetCode, err)
		return
	}

	// 打洞成功
	conn.mu.Lock()
	conn.Mode = ConnModeDirect
	conn.Conn = session.Conn
	conn.ConnType = session.ConnType
	conn.LastActive = time.Now()
	conn.mu.Unlock()
	close(conn.readyCh)

	logger.Infof("已建立到 %s 的 P2P 连接，方式: %s", targetCode, session.ConnType)
}

// Release 释放到目标设备的连接
func (p *Pool) Release(targetCode string) {
	p.mu.RLock()
	conn, exists := p.connections[targetCode]
	p.mu.RUnlock()

	if !exists {
		return
	}

	conn.refMu.Lock()
	conn.RefCount--
	refs := conn.RefCount
	conn.refMu.Unlock()

	logger.Infof("已释放到 %s 的连接 (引用计数=%d)", targetCode, refs)

	// 引用计数归零时不立即关闭，等待空闲超时回收
}

// Get 获取到目标设备的连接
func (p *Pool) Get(targetCode string) (*SharedP2PConn, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	conn, ok := p.connections[targetCode]
	return conn, ok
}

// Remove 移除连接
func (p *Pool) Remove(targetCode string) {
	p.mu.Lock()
	conn, exists := p.connections[targetCode]
	if exists {
		delete(p.connections, targetCode)
	}
	p.mu.Unlock()

	if exists && conn.Conn != nil {
		conn.Conn.Close()
	}
	logger.Infof("连接已移除: %s", targetCode)
}

// OnDeviceOnline 设备上线事件
func (p *Pool) OnDeviceOnline(deviceCode string, deviceID int64, remoteIP net.IP, remotePort int) {
	p.mu.RLock()
	conn, exists := p.connections[deviceCode]
	p.mu.RUnlock()

	if exists && conn.Mode == ConnModeWaiting {
		logger.Infof("设备 %s 上线，触发打洞", deviceCode)
		conn.mu.Lock()
		conn.Mode = ConnModePunching
		conn.readyCh = make(chan struct{})
		conn.TargetDeviceID = deviceID
		conn.mu.Unlock()

		go p.punch(conn, remoteIP, remotePort)
	}
}

// OnDeviceOffline 设备下线事件
func (p *Pool) OnDeviceOffline(deviceCode string) {
	p.mu.RLock()
	conn, exists := p.connections[deviceCode]
	p.mu.RUnlock()

	if exists {
		conn.mu.Lock()
		conn.Mode = ConnModeWaiting
		if conn.Conn != nil {
			conn.Conn.Close()
			conn.Conn = nil
		}
		conn.mu.Unlock()
		logger.Infof("设备 %s 离线，连接标记为等待中", deviceCode)
	}
}

// StartIdleCleanup 启动空闲连接回收
func (p *Pool) StartIdleCleanup() {
	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-p.stopCh:
				return
			case <-ticker.C:
				p.cleanupIdle()
			}
		}
	}()
}

// cleanupIdle 清理空闲连接
func (p *Pool) cleanupIdle() {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	for code, conn := range p.connections {
		conn.refMu.Lock()
		refs := conn.RefCount
		conn.refMu.Unlock()

		conn.mu.RLock()
		idle := now.Sub(conn.LastActive)
		mode := conn.Mode
		conn.mu.RUnlock()

		if refs == 0 && idle > 5*time.Minute && mode != ConnModePunching {
			delete(p.connections, code)
			if conn.Conn != nil {
				conn.Conn.Close()
			}
			logger.Infof("空闲连接已清理: %s (空闲=%v)", code, idle)
		}
	}
}

// Stop 停止连接池
func (p *Pool) Stop() {
	close(p.stopCh)
	p.mu.Lock()
	for code, conn := range p.connections {
		if conn.Conn != nil {
			conn.Conn.Close()
		}
		delete(p.connections, code)
	}
	p.mu.Unlock()
	logger.Infof("连接池已停止")
}

// Stats 返回连接池统计
func (p *Pool) Stats() (total, direct, relay, waiting, punching int) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, conn := range p.connections {
		total++
		switch conn.Mode {
		case ConnModeDirect:
			direct++
		case ConnModeRelay:
			relay++
		case ConnModeWaiting:
			waiting++
		case ConnModePunching:
			punching++
		}
	}
	return
}

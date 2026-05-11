package portforward

import (
	"fmt"
	"net"
	"sync"

	"github.com/nlink/core/logger"
)

// Listener 本地端口监听器
type Listener struct {
	rule     *ForwardRule
	listener net.Listener
	running  bool
	mu       sync.Mutex
	stopCh   chan struct{}
}

// NewListener 创建监听器
func NewListener(rule *ForwardRule) *Listener {
	return &Listener{
		rule:   rule,
		stopCh: make(chan struct{}),
	}
}

// Start 启动监听
func (l *Listener) Start() error {
	l.mu.Lock()
	if l.running {
		l.mu.Unlock()
		return fmt.Errorf("listener already running for port %d", l.rule.LocalPort)
	}
	l.mu.Unlock()

	addr := fmt.Sprintf("127.0.0.1:%d", l.rule.LocalPort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s failed: %w", addr, err)
	}

	l.listener = listener
	l.mu.Lock()
	l.running = true
	l.mu.Unlock()

	logger.Infof("Port forward listener started: %s:%d -> %s:%d",
		l.rule.Protocol, l.rule.LocalPort, l.rule.TargetDeviceCode, l.rule.TargetPort)

	// 接受连接
	go l.acceptLoop()

	return nil
}

// Stop 停止监听
func (l *Listener) Stop() error {
	l.mu.Lock()
	if !l.running {
		l.mu.Unlock()
		return nil
	}
	l.running = false
	l.mu.Unlock()

	close(l.stopCh)
	if l.listener != nil {
		return l.listener.Close()
	}
	return nil
}

func (l *Listener) acceptLoop() {
	for {
		select {
		case <-l.stopCh:
			return
		default:
		}

		conn, err := l.listener.Accept()
		if err != nil {
			select {
			case <-l.stopCh:
				return
			default:
				logger.Errorf("Accept connection failed: %v", err)
				continue
			}
		}

		// TODO: 查找目标设备隧道，转发数据
		go l.handleConnection(conn)
	}
}

func (l *Listener) handleConnection(conn net.Conn) {
	defer conn.Close()
	logger.Debugf("New connection from %s for rule %s", conn.RemoteAddr(), l.rule.RuleCode)

	// TODO: 1. 查找目标设备的隧道
	// TODO: 2. 发送OPEN帧
	// TODO: 3. 双向数据转发
	// TODO: 4. 连接断开时清理资源
}

package connection

import (
	"sync"
	"time"

	"github.com/nlink/core/logger"
	"github.com/nlink/core/protocol"
)

// HeartbeatMgr 心跳管理器
type HeartbeatMgr struct {
	client     *WSClient
	interval   time.Duration
	timeout    time.Duration
	mu         sync.Mutex
	stopCh     chan struct{}
	running    bool
	lastResp   time.Time
	deviceName string
	lanIP      string
}

// NewHeartbeatMgr 创建心跳管理器
func NewHeartbeatMgr(client *WSClient, deviceName, lanIP string) *HeartbeatMgr {
	return &HeartbeatMgr{
		client:     client,
		interval:   3 * time.Second,
		timeout:    9 * time.Second,
		stopCh:     make(chan struct{}),
		deviceName: deviceName,
		lanIP:      lanIP,
	}
}

// Start 启动心跳
func (m *HeartbeatMgr) Start() {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	m.running = true
	m.lastResp = time.Now()
	m.mu.Unlock()

	logger.Debugf("Heartbeat started (interval: %v, timeout: %v)", m.interval, m.timeout)

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			if err := m.sendHeartbeat(); err != nil {
				logger.Errorf("Heartbeat send failed: %v", err)
			}
			// 检查超时
			if time.Since(m.lastResp) > m.timeout {
				logger.Warnf("Heartbeat timeout, triggering reconnect")
				m.client.setState(StateDisconnected)
				if m.client.reconnectMgr != nil {
					go m.client.reconnectMgr.Reconnect()
				}
				return
			}
		}
	}
}

// Stop 停止心跳
func (m *HeartbeatMgr) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		close(m.stopCh)
		m.running = false
	}
}

// OnHeartbeatResp 收到心跳响应
func (m *HeartbeatMgr) OnHeartbeatResp() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastResp = time.Now()
	m.client.setState(StateOnline)
}

func (m *HeartbeatMgr) sendHeartbeat() error {
	msg := &protocol.Message{
		Version:    "1.0",
		Type:       protocol.MsgTypeHeartbeat,
		DeviceCode: m.client.deviceCode,
		Timestamp:  time.Now().UnixMilli(),
		Payload: &protocol.HeartbeatPayload{
			Timestamp: time.Now().UnixMilli(),
		},
	}
	return m.client.Send(msg)
}

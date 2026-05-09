package connection

import (
	"sync"
	"time"

	"github.com/nlink/core/logger"
)

// ReconnectMgr 重连管理器
type ReconnectMgr struct {
	client      *WSClient
	interval    time.Duration
	maxInterval time.Duration
	mu          sync.Mutex
	retrying    bool
}

// NewReconnectMgr 创建重连管理器
func NewReconnectMgr(client *WSClient) *ReconnectMgr {
	return &ReconnectMgr{
		client:      client,
		interval:    1 * time.Second,
		maxInterval: 30 * time.Second,
	}
}

// Reconnect 执行重连
func (m *ReconnectMgr) Reconnect() {
	m.mu.Lock()
	if m.retrying {
		m.mu.Unlock()
		return
	}
	m.retrying = true
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		m.retrying = false
		m.mu.Unlock()
	}()

	currentInterval := m.interval

	for {
		select {
		case <-m.client.stopCh:
			return
		default:
		}

		m.client.setState(StateReconnecting)
		logger.Infof("Reconnecting in %v...", currentInterval)
		time.Sleep(currentInterval)

		if err := m.client.ReconnectNow(); err != nil {
			logger.Errorf("Reconnect failed: %v", err)
			// 指数退避
			currentInterval *= 2
			if currentInterval > m.maxInterval {
				currentInterval = m.maxInterval
			}
			continue
		}

		logger.Infof("Reconnected successfully")
		m.client.setState(StateConnected)
		return
	}
}

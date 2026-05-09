package portforward

import (
	"sync"
	"time"

	"github.com/nlink/core/logger"
)

// Tunnel P2P隧道
type Tunnel struct {
	TargetDeviceID string
	ConnType       string // "p2p", "relay"
	Established    bool
	CreatedAt      time.Time
	LastActive     time.Time
	mu             sync.RWMutex
	stopCh         chan struct{}
}

// NewTunnel 创建隧道
func NewTunnel(targetDeviceID string) *Tunnel {
	now := time.Now()
	return &Tunnel{
		TargetDeviceID: targetDeviceID,
		CreatedAt:      now,
		LastActive:     now,
		stopCh:         make(chan struct{}),
	}
}

// SetEstablished 标记隧道已建立
func (t *Tunnel) SetEstablished(connType string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Established = true
	t.ConnType = connType
	t.LastActive = time.Now()
	logger.Infof("Tunnel established: %s (%s)", t.TargetDeviceID, connType)
}

// IsActive 隧道是否活跃
func (t *Tunnel) IsActive() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.Established
}

// Close 关闭隧道
func (t *Tunnel) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Established = false
	close(t.stopCh)
	logger.Infof("Tunnel closed: %s", t.TargetDeviceID)
}

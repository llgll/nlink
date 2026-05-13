package portforward

import (
	"sync"
	"time"

	"github.com/nlink/nlink-server/config"
	"github.com/nlink/nlink-server/internal/domain"
	"go.uber.org/zap"
)

// TunnelState represents the state of a P2P tunnel.
type TunnelState int

const (
	TunnelStateInit TunnelState = iota
	TunnelStateConnecting
	TunnelStateConnected
	TunnelStateReconnecting
	TunnelStateClosed
)

// Tunnel represents a QUIC-based P2P tunnel between two devices.
type Tunnel struct {
	rule   *domain.PortForwardRule
	config config.TunnelConfig
	logger *zap.Logger

	state  TunnelState
	mu     sync.RWMutex
	stopCh chan struct{}
	closed bool

	// Remote endpoint info (set after punch).
	remoteAddr string
}

// NewTunnel creates a new Tunnel for the given rule.
func NewTunnel(rule *domain.PortForwardRule, cfg config.TunnelConfig, logger *zap.Logger) *Tunnel {
	return &Tunnel{
		rule:   rule,
		config: cfg,
		logger: logger.Named("tunnel").With(
			zap.Int64("ruleID", rule.ID),
			zap.String("source", rule.LocalDeviceCode),
			zap.String("target", rule.TargetDeviceCode),
		),
		state:  TunnelStateInit,
		stopCh: make(chan struct{}),
	}
}

// State returns the current tunnel state.
func (t *Tunnel) State() TunnelState {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.state
}

// SetState updates the tunnel state.
func (t *Tunnel) SetState(state TunnelState) {
	t.mu.Lock()
	defer t.mu.Unlock()
	old := t.state
	t.state = state
	if old != state {
		t.logger.Info("tunnel state changed",
			zap.Int("from", int(old)),
			zap.Int("to", int(state)),
		)
	}
}

// SetRemoteAddr sets the remote endpoint address.
func (t *Tunnel) SetRemoteAddr(addr string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.remoteAddr = addr
}

// RemoteAddr returns the remote endpoint address.
func (t *Tunnel) RemoteAddr() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.remoteAddr
}

// Connect initiates the tunnel connection.
func (t *Tunnel) Connect() error {
	t.SetState(TunnelStateConnecting)

	// TODO: Establish QUIC connection to the remote device.
	// 1. Use hole_punch module to punch through NAT.
	// 2. Establish QUIC connection over the punched UDP path.
	// 3. Open a signaling stream to confirm connection.

	t.SetState(TunnelStateConnected)
	return nil
}

// Close shuts down the tunnel.
func (t *Tunnel) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.closed {
		return
	}
	t.closed = true
	close(t.stopCh)
	t.state = TunnelStateClosed

	t.logger.Info("tunnel closed")
}

// StartHeartbeat begins sending periodic heartbeats over the tunnel.
func (t *Tunnel) StartHeartbeat() {
	go func() {
		ticker := time.NewTicker(t.config.HeartbeatInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				// TODO: Send heartbeat over the tunnel.
				t.logger.Debug("tunnel heartbeat sent")
			case <-t.stopCh:
				return
			}
		}
	}()
}

// StartReconnect attempts to reconnect when the tunnel drops.
func (t *Tunnel) StartReconnect() {
	go func() {
		attempts := 0
		for {
			if attempts >= t.config.MaxReconnect {
				t.logger.Error("max reconnect attempts reached")
				t.SetState(TunnelStateClosed)
				return
			}

			t.SetState(TunnelStateReconnecting)
			attempts++

			t.logger.Info("attempting reconnect", zap.Int("attempt", attempts))

			// TODO: Re-establish connection.
			// if err := t.Connect(); err != nil {
			//     t.logger.Error("reconnect failed", zap.Error(err))
			//     time.Sleep(t.config.ReconnectInterval)
			//     continue
			// }
			// return

			time.Sleep(t.config.ReconnectInterval)
		}
	}()
}

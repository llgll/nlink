package p2p

import (
	"fmt"
	"sync"

	"github.com/nlink/nlink-server/internal/cache"
	"go.uber.org/zap"
)

// SignalMessage represents a signaling message between devices.
type SignalMessage struct {
	Type       string `json:"type"` // "offer", "answer", "candidate", "punch_start", "punch_result"
	FromDevice int64  `json:"from_device"`
	ToDevice   int64  `json:"to_device"`
	Payload    []byte `json:"payload"`
}

// SignalSender is the interface for sending signals to devices.
type SignalSender interface {
	SendToDevice(deviceID int64, msg *SignalMessage) error
}

// Signaler handles P2P signaling - exchanging addresses between devices.
type Signaler struct {
	cache     *cache.Cache
	sender    SignalSender
	mu        sync.RWMutex
	callbacks map[string]func(msg *SignalMessage) // message type -> handler
	logger    *zap.Logger
}

// NewSignaler creates a new Signaler.
func NewSignaler(c *cache.Cache, logger *zap.Logger) *Signaler {
	return &Signaler{
		cache:     c,
		callbacks: make(map[string]func(msg *SignalMessage)),
		logger:    logger.Named("signaler"),
	}
}

// SetSender sets the signal sender (for sending messages via QUIC).
func (s *Signaler) SetSender(sender SignalSender) {
	s.sender = sender
}

// RegisterHandler registers a handler for a specific signal message type.
func (s *Signaler) RegisterHandler(msgType string, handler func(msg *SignalMessage)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.callbacks[msgType] = handler
}

// SendSignal sends a signal message to a specific device.
func (s *Signaler) SendSignal(msg *SignalMessage) error {
	if s.sender == nil {
		return fmt.Errorf("signal sender not configured")
	}

	// Check if target device is online.
	if _, ok := s.cache.GetDevice(msg.ToDevice); !ok {
		return fmt.Errorf("target device %d is not online", msg.ToDevice)
	}

	s.logger.Debug("sending signal",
		zap.String("type", msg.Type),
		zap.Int64("from", msg.FromDevice),
		zap.Int64("to", msg.ToDevice),
	)

	return s.sender.SendToDevice(msg.ToDevice, msg)
}

// HandleSignal processes an incoming signal message.
func (s *Signaler) HandleSignal(msg *SignalMessage) {
	s.mu.RLock()
	handler, ok := s.callbacks[msg.Type]
	s.mu.RUnlock()

	if !ok {
		s.logger.Warn("no handler for signal type", zap.String("type", msg.Type))
		return
	}

	s.logger.Debug("handling signal",
		zap.String("type", msg.Type),
		zap.Int64("from", msg.FromDevice),
		zap.Int64("to", msg.ToDevice),
	)

	handler(msg)
}

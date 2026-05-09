package relay

import (
	"fmt"
	"sync"

	"github.com/nlink/nlink-server/config"
	"go.uber.org/zap"
)

// Service manages relay sessions for devices that cannot punch through NAT.
type Service struct {
	config config.RelayConfig
	logger *zap.Logger

	mu       sync.RWMutex
	sessions map[string]*RelaySession // sessionKey -> session
	enabled  bool
}

// RelaySession represents an active relay forwarding session.
type RelaySession struct {
	ID        string
	DeviceAID int64
	DeviceBID int64
	RuleID    int64
	Forwarder *Forwarder
	Limiter   *RateLimiter
}

// NewService creates a new relay Service.
func NewService(cfg config.RelayConfig, logger *zap.Logger) *Service {
	return &Service{
		config:   cfg,
		logger:   logger.Named("relay-service"),
		sessions: make(map[string]*RelaySession),
		enabled:  cfg.Enable,
	}
}

// IsEnabled returns whether the relay service is enabled.
func (s *Service) IsEnabled() bool {
	return s.enabled
}

// CreateSession creates a new relay session between two devices.
func (s *Service) CreateSession(deviceAID, deviceBID, ruleID int64) (*RelaySession, error) {
	if !s.enabled {
		return nil, fmt.Errorf("relay service is disabled")
	}

	key := sessionKey(deviceAID, deviceBID)

	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if session already exists.
	if session, ok := s.sessions[key]; ok {
		return session, nil
	}

	session := &RelaySession{
		ID:        key,
		DeviceAID: deviceAID,
		DeviceBID: deviceBID,
		RuleID:    ruleID,
		Forwarder: NewForwarder(s.logger),
		Limiter:   NewRateLimiter(s.config.BandwidthLimit, s.logger),
	}

	s.sessions[key] = session
	s.logger.Info("relay session created",
		zap.Int64("deviceA", deviceAID),
		zap.Int64("deviceB", deviceBID),
		zap.Int64("ruleID", ruleID),
	)

	return session, nil
}

// GetSession returns an existing relay session.
func (s *Service) GetSession(deviceAID, deviceBID int64) (*RelaySession, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := sessionKey(deviceAID, deviceBID)
	session, ok := s.sessions[key]
	return session, ok
}

// CloseSession closes and removes a relay session.
func (s *Service) CloseSession(deviceAID, deviceBID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := sessionKey(deviceAID, deviceBID)
	if session, ok := s.sessions[key]; ok {
		session.Forwarder.Stop()
		delete(s.sessions, key)
		s.logger.Info("relay session closed",
			zap.Int64("deviceA", deviceAID),
			zap.Int64("deviceB", deviceBID),
		)
	}
}

// ActiveSessions returns the number of active relay sessions.
func (s *Service) ActiveSessions() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.sessions)
}

// CloseAll closes all relay sessions.
func (s *Service) CloseAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, session := range s.sessions {
		session.Forwarder.Stop()
	}
	s.sessions = make(map[string]*RelaySession)
	s.logger.Info("all relay sessions closed")
}

func sessionKey(a, b int64) string {
	if a > b {
		a, b = b, a
	}
	return fmt.Sprintf("%d:%d", a, b)
}

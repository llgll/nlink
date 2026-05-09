package p2p

import (
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
)

// PunchStatus represents the status of a hole punch session.
type PunchStatus int

const (
	PunchStatusPending PunchStatus = iota
	PunchStatusInProgress
	PunchStatusSuccess
	PunchStatusFailed
	PunchStatusRelaying
)

// PunchSessionState tracks the state of a hole punch session between two devices.
type PunchSessionState struct {
	DeviceAID   int64
	DeviceBID   int64
	Status      PunchStatus
	StartedAt   time.Time
	CompletedAt time.Time
	RetryCount  int
	LastError   string
}

// SessionManager manages active punch sessions.
type SessionManager struct {
	mu       sync.RWMutex
	sessions map[string]*PunchSessionState // key: "deviceA:deviceB"
	logger   *zap.Logger
}

// NewSessionManager creates a new SessionManager.
func NewSessionManager(logger *zap.Logger) *SessionManager {
	return &SessionManager{
		sessions: make(map[string]*PunchSessionState),
		logger:   logger.Named("punch-session"),
	}
}

// sessionKey generates a consistent key for a device pair.
func sessionKey(deviceA, deviceB int64) string {
	if deviceA > deviceB {
		deviceA, deviceB = deviceB, deviceA
	}
	return fmt.Sprintf("%d:%d", deviceA, deviceB)
}

// GetSession returns the punch session state for a device pair.
func (sm *SessionManager) GetSession(deviceA, deviceB int64) (*PunchSessionState, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	key := sessionKey(deviceA, deviceB)
	s, ok := sm.sessions[key]
	return s, ok
}

// CreateSession creates a new punch session.
func (sm *SessionManager) CreateSession(deviceA, deviceB int64) *PunchSessionState {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	key := sessionKey(deviceA, deviceB)
	session := &PunchSessionState{
		DeviceAID: deviceA,
		DeviceBID: deviceB,
		Status:    PunchStatusPending,
		StartedAt: time.Now(),
	}
	sm.sessions[key] = session
	sm.logger.Info("punch session created",
		zap.Int64("deviceA", deviceA),
		zap.Int64("deviceB", deviceB),
	)
	return session
}

// UpdateStatus updates the status of a punch session.
func (sm *SessionManager) UpdateStatus(deviceA, deviceB int64, status PunchStatus) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	key := sessionKey(deviceA, deviceB)
	if session, ok := sm.sessions[key]; ok {
		session.Status = status
		if status == PunchStatusSuccess || status == PunchStatusFailed {
			session.CompletedAt = time.Now()
		}
	}
}

// RemoveSession deletes a punch session.
func (sm *SessionManager) RemoveSession(deviceA, deviceB int64) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	key := sessionKey(deviceA, deviceB)
	delete(sm.sessions, key)
	sm.logger.Info("punch session removed",
		zap.Int64("deviceA", deviceA),
		zap.Int64("deviceB", deviceB),
	)
}

// ActiveSessions returns all active (pending/in-progress) sessions.
func (sm *SessionManager) ActiveSessions() []*PunchSessionState {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	var result []*PunchSessionState
	for _, s := range sm.sessions {
		if s.Status == PunchStatusPending || s.Status == PunchStatusInProgress {
			result = append(result, s)
		}
	}
	return result
}

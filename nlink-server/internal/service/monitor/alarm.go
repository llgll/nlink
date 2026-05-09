package monitor

import (
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
)

// AlarmLevel represents the severity of an alarm.
type AlarmLevel int

const (
	AlarmLevelInfo AlarmLevel = iota
	AlarmLevelWarning
	AlarmLevelCritical
)

// String returns a human-readable name for the alarm level.
func (l AlarmLevel) String() string {
	switch l {
	case AlarmLevelInfo:
		return "info"
	case AlarmLevelWarning:
		return "warning"
	case AlarmLevelCritical:
		return "critical"
	default:
		return "unknown"
	}
}

// Alarm represents a triggered alarm event.
type Alarm struct {
	Level     AlarmLevel
	Message   string
	Source    string
	Timestamp time.Time
	Metadata  map[string]interface{}
}

// AlarmHandler is called when an alarm is triggered.
type AlarmHandler func(alarm *Alarm)

// AlarmManager monitors thresholds and triggers alarms.
type AlarmManager struct {
	mu       sync.RWMutex
	handlers []AlarmHandler
	logger   *zap.Logger

	// Thresholds.
	maxOnlineDevices    int
	maxConnections      int
	maxBandwidth        int64 // bytes/sec
	maxRelaySessions    int
}

// NewAlarmManager creates a new AlarmManager.
func NewAlarmManager(logger *zap.Logger) *AlarmManager {
	return &AlarmManager{
		logger: logger.Named("alarm-manager"),
	}
}

// RegisterHandler adds an alarm handler.
func (am *AlarmManager) RegisterHandler(handler AlarmHandler) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.handlers = append(am.handlers, handler)
}

// SetThresholds configures alarm thresholds.
func (am *AlarmManager) SetThresholds(maxDevices, maxConns, maxRelay int, maxBW int64) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.maxOnlineDevices = maxDevices
	am.maxConnections = maxConns
	am.maxBandwidth = maxBW
	am.maxRelaySessions = maxRelay
}

// CheckOnlineDevices checks if online device count exceeds threshold.
func (am *AlarmManager) CheckOnlineDevices(count int) {
	am.mu.RLock()
	threshold := am.maxOnlineDevices
	am.mu.RUnlock()

	if threshold <= 0 {
		return
	}

	usage := float64(count) / float64(threshold)
	if usage >= 0.9 {
		am.trigger(&Alarm{
			Level:     AlarmLevelCritical,
			Message:   fmt.Sprintf("online devices at %.0f%% capacity (%d/%d)", usage*100, count, threshold),
			Source:    "device_monitor",
			Timestamp: time.Now(),
		})
	} else if usage >= 0.7 {
		am.trigger(&Alarm{
			Level:     AlarmLevelWarning,
			Message:   fmt.Sprintf("online devices at %.0f%% capacity (%d/%d)", usage*100, count, threshold),
			Source:    "device_monitor",
			Timestamp: time.Now(),
		})
	}
}

// CheckConnections checks if connection count exceeds threshold.
func (am *AlarmManager) CheckConnections(count int) {
	am.mu.RLock()
	threshold := am.maxConnections
	am.mu.RUnlock()

	if threshold <= 0 {
		return
	}

	usage := float64(count) / float64(threshold)
	if usage >= 0.9 {
		am.trigger(&Alarm{
			Level:     AlarmLevelCritical,
			Message:   fmt.Sprintf("connections at %.0f%% capacity (%d/%d)", usage*100, count, threshold),
			Source:    "connection_monitor",
			Timestamp: time.Now(),
		})
	} else if usage >= 0.7 {
		am.trigger(&Alarm{
			Level:     AlarmLevelWarning,
			Message:   fmt.Sprintf("connections at %.0f%% capacity (%d/%d)", usage*100, count, threshold),
			Source:    "connection_monitor",
			Timestamp: time.Now(),
		})
	}
}

// CheckRelaySessions checks if relay session count exceeds threshold.
func (am *AlarmManager) CheckRelaySessions(count int) {
	am.mu.RLock()
	threshold := am.maxRelaySessions
	am.mu.RUnlock()

	if threshold <= 0 {
		return
	}

	usage := float64(count) / float64(threshold)
	if usage >= 0.9 {
		am.trigger(&Alarm{
			Level:     AlarmLevelCritical,
			Message:   fmt.Sprintf("relay sessions at %.0f%% capacity (%d/%d)", usage*100, count, threshold),
			Source:    "relay_monitor",
			Timestamp: time.Now(),
		})
	} else if usage >= 0.7 {
		am.trigger(&Alarm{
			Level:     AlarmLevelWarning,
			Message:   fmt.Sprintf("relay sessions at %.0f%% capacity (%d/%d)", usage*100, count, threshold),
			Source:    "relay_monitor",
			Timestamp: time.Now(),
		})
	}
}

// trigger sends an alarm to all registered handlers.
func (am *AlarmManager) trigger(alarm *Alarm) {
	am.logger.Warn("alarm triggered",
		zap.String("level", alarm.Level.String()),
		zap.String("source", alarm.Source),
		zap.String("message", alarm.Message),
	)

	am.mu.RLock()
	handlers := make([]AlarmHandler, len(am.handlers))
	copy(handlers, am.handlers)
	am.mu.RUnlock()

	for _, handler := range handlers {
		go func(h AlarmHandler) {
			defer func() {
				if r := recover(); r != nil {
					am.logger.Error("alarm handler panic", zap.Any("recover", r))
				}
			}()
			h(alarm)
		}(handler)
	}
}

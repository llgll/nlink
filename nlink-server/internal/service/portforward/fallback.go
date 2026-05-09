package portforward

import (
	"go.uber.org/zap"
)

// Fallback handles relay fallback when P2P punching fails.
type Fallback struct {
	relayAddr string
	logger    *zap.Logger
}

// NewFallback creates a new Fallback handler.
func NewFallback(relayAddr string, logger *zap.Logger) *Fallback {
	return &Fallback{
		relayAddr: relayAddr,
		logger:    logger.Named("fallback"),
	}
}

// ShouldFallback determines if a relay fallback is needed based on punch results.
func (f *Fallback) ShouldFallback(sourceDeviceID, targetDeviceID int64, punchAttempts int, maxRetry int) bool {
	if punchAttempts >= maxRetry {
		f.logger.Info("punch attempts exhausted, falling back to relay",
			zap.Int64("source", sourceDeviceID),
			zap.Int64("target", targetDeviceID),
			zap.Int("attempts", punchAttempts),
		)
		return true
	}
	return false
}

// RelayForward establishes a relay connection and forwards data.
func (f *Fallback) RelayForward(sourceDeviceID, targetDeviceID int64, ruleID int64) error {
	f.logger.Info("initiating relay fallback",
		zap.Int64("source", sourceDeviceID),
		zap.Int64("target", targetDeviceID),
		zap.Int64("ruleID", ruleID),
		zap.String("relayAddr", f.relayAddr),
	)

	// TODO: Connect to relay server.
	// 1. Establish QUIC connection to relay server.
	// 2. Open a relay stream with source and target device IDs.
	// 3. Forward data between local listener and relay stream.

	return nil
}

// RelayAddr returns the relay server address.
func (f *Fallback) RelayAddr() string {
	return f.relayAddr
}

package relay

import (
	"fmt"
	"sync"

	"go.uber.org/zap"
)

// RateLimiter enforces bandwidth limits on relay traffic.
type RateLimiter struct {
	limit    int64 // bytes per second, 0 = unlimited
	mu       sync.Mutex
	logger   *zap.Logger
}

// NewRateLimiter creates a new RateLimiter with the given bandwidth limit string.
// The limit string should be like "10Mbps", "1MBps", etc.
func NewRateLimiter(limitStr string, logger *zap.Logger) *RateLimiter {
	limit := parseBandwidthLimit(limitStr)
	return &RateLimiter{
		limit:  limit,
		logger: logger.Named("rate-limiter"),
	}
}

// Allow checks if n bytes can be sent within the current rate limit.
// Returns true if allowed, false if rate limited.
func (rl *RateLimiter) Allow(n int) bool {
	if rl.limit <= 0 {
		return true // unlimited
	}
	// TODO: Implement token bucket or sliding window rate limiting.
	return true
}

// Wait blocks until n bytes can be sent within the rate limit.
func (rl *RateLimiter) Wait(n int) {
	// TODO: Implement wait with backoff.
}

// SetLimit updates the bandwidth limit.
func (rl *RateLimiter) SetLimit(limitStr string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.limit = parseBandwidthLimit(limitStr)
	rl.logger.Info("rate limit updated",
		zap.String("limit", limitStr),
		zap.Int64("bytesPerSec", rl.limit),
	)
}

// Limit returns the current bandwidth limit in bytes per second.
func (rl *RateLimiter) Limit() int64 {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return rl.limit
}

// parseBandwidthLimit converts a human-readable bandwidth string to bytes/sec.
func parseBandwidthLimit(s string) int64 {
	if s == "" {
		return 0 // unlimited
	}

	var value int64
	var unit string
	_, err := fmt.Sscanf(s, "%d%s", &value, &unit)
	if err != nil {
		return 0
	}

	switch unit {
	case "Mbps", "mbps":
		return value * 1000 * 1000 / 8
	case "MBps", "MB/s":
		return value * 1000 * 1000
	case "Kbps", "kbps":
		return value * 1000 / 8
	case "KBps", "KB/s":
		return value * 1000
	case "Gbps", "gbps":
		return value * 1000 * 1000 * 1000 / 8
	default:
		return value
	}
}

package monitor

import (
	"sync/atomic"
	"time"

	"github.com/nlink/nlink-server/internal/cache"
	"go.uber.org/zap"
)

// Stats holds server statistics.
type Stats struct {
	// Connection stats.
	TotalConnections  atomic.Int64
	ActiveConnections atomic.Int64
	ConnectionsPerSec atomic.Int64

	// Device stats.
	TotalDevices  atomic.Int64
	OnlineDevices atomic.Int64

	// Traffic stats.
	BytesSent     atomic.Int64
	BytesReceived atomic.Int64

	// Relay stats.
	ActiveRelaySessions atomic.Int64
	TotalRelaySessions  atomic.Int64

	// P2P stats.
	SuccessfulPunches atomic.Int64
	FailedPunches     atomic.Int64

	// Port forward stats.
	ActiveRules   atomic.Int64
	ActiveTunnels atomic.Int64

	// Timestamps.
	StartedAt   time.Time
	LastResetAt time.Time
}

// Collector periodically collects and reports statistics.
type Collector struct {
	cache  *cache.Cache
	stats  *Stats
	logger *zap.Logger
	stopCh chan struct{}
}

// NewCollector creates a new statistics Collector.
func NewCollector(c *cache.Cache, logger *zap.Logger) *Collector {
	stats := &Stats{
		StartedAt:   time.Now(),
		LastResetAt: time.Now(),
	}
	return &Collector{
		cache:  c,
		stats:  stats,
		logger: logger.Named("stats-collector"),
		stopCh: make(chan struct{}),
	}
}

// Stats returns the current statistics snapshot.
func (c *Collector) Stats() *Stats {
	return c.stats
}

// Start begins periodic stats collection.
func (c *Collector) Start(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c.collect()
			case <-c.stopCh:
				return
			}
		}
	}()
	c.logger.Info("stats collector started", zap.Duration("interval", interval))
}

// Stop halts the stats collector.
func (c *Collector) Stop() {
	close(c.stopCh)
	c.logger.Info("stats collector stopped")
}

// collect gathers current stats from the cache.
func (c *Collector) collect() {
	// Count online devices.
	online := c.cache.GetOnlineDevices()
	c.stats.OnlineDevices.Store(int64(len(online)))

	c.logger.Debug("stats collected",
		zap.Int64("onlineDevices", c.stats.OnlineDevices.Load()),
		zap.Int64("activeConns", c.stats.ActiveConnections.Load()),
		zap.Int64("bytesSent", c.stats.BytesSent.Load()),
		zap.Int64("bytesRecv", c.stats.BytesReceived.Load()),
	)
}

// Reset resets traffic counters.
func (c *Collector) Reset() {
	c.stats.BytesSent.Store(0)
	c.stats.BytesReceived.Store(0)
	c.stats.LastResetAt = time.Now()
	c.logger.Info("stats reset")
}

// Snapshot returns a copy of the current stats for reporting.
func (c *Collector) Snapshot() map[string]interface{} {
	return map[string]interface{}{
		"total_connections":  c.stats.TotalConnections.Load(),
		"active_connections": c.stats.ActiveConnections.Load(),
		"online_devices":     c.stats.OnlineDevices.Load(),
		"bytes_sent":         c.stats.BytesSent.Load(),
		"bytes_received":     c.stats.BytesReceived.Load(),
		"relay_sessions":     c.stats.ActiveRelaySessions.Load(),
		"successful_punches": c.stats.SuccessfulPunches.Load(),
		"failed_punches":     c.stats.FailedPunches.Load(),
		"active_rules":       c.stats.ActiveRules.Load(),
		"active_tunnels":     c.stats.ActiveTunnels.Load(),
		"uptime_seconds":     time.Since(c.stats.StartedAt).Seconds(),
	}
}

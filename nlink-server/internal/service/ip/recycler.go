package ip

import (
	"time"

	"github.com/nlink/nlink-server/internal/cache"
	"go.uber.org/zap"
)

// Recycler periodically reclaims IPs from offline devices.
type Recycler struct {
	cache    *cache.Cache
	alloc    Allocator
	interval time.Duration
	logger   *zap.Logger
	stopCh   chan struct{}
}

// NewRecycler creates a new Recycler.
func NewRecycler(c *cache.Cache, alloc Allocator, interval time.Duration, logger *zap.Logger) *Recycler {
	return &Recycler{
		cache:    c,
		alloc:    alloc,
		interval: interval,
		logger:   logger.Named("ip-recycler"),
		stopCh:   make(chan struct{}),
	}
}

// Start begins the periodic recycling loop.
func (r *Recycler) Start() {
	go func() {
		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				r.recycle()
			case <-r.stopCh:
				return
			}
		}
	}()
	r.logger.Info("IP recycler started", zap.Duration("interval", r.interval))
}

// Stop halts the recycling loop.
func (r *Recycler) Stop() {
	close(r.stopCh)
	r.logger.Info("IP recycler stopped")
}

// recycle scans for offline devices and releases their IPs.
func (r *Recycler) recycle() {
	stale := r.cache.StaleDevices()
	for _, deviceID := range stale {
		ip, ok := r.alloc.GetDeviceIP(deviceID)
		if !ok {
			continue
		}
		r.logger.Info("recycling IP from stale device",
			zap.Int64("deviceID", deviceID),
			zap.String("ip", ip),
		)
		if err := r.alloc.Release(ip); err != nil {
			r.logger.Error("failed to release IP",
				zap.String("ip", ip),
				zap.Error(err),
			)
		}
	}
	if len(stale) > 0 {
		r.logger.Info("IP recycle complete", zap.Int("recycled", len(stale)))
	}
}

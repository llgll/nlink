package ip

import (
	"fmt"
	"sync"

	"go.uber.org/zap"
)

// Allocator defines the interface for IP address allocation.
type Allocator interface {
	// Allocate assigns an IP to a device. Returns the allocated IP.
	Allocate(deviceID int64) (string, error)
	// Release frees an IP address.
	Release(ip string) error
	// ReleaseByDevice frees the IP assigned to a device.
	ReleaseByDevice(deviceID int64) error
	// GetDeviceIP returns the IP assigned to a device.
	GetDeviceIP(deviceID int64) (string, bool)
	// GetIPDevice returns the device ID for an IP.
	GetIPDevice(ip string) (int64, bool)
	// AvailableCount returns the number of available IPs.
	AvailableCount() int
}

// allocator is the concrete implementation of Allocator.
type allocator struct {
	mu       sync.RWMutex
	pool     *Pool
	validator *Validator
	devToIP  map[int64]string // deviceID -> IP
	logger   *zap.Logger
}

// NewAllocator creates a new IP Allocator.
func NewAllocator(cidr string, logger *zap.Logger) (Allocator, error) {
	pool, err := NewPool(cidr)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	validator, err := NewValidator()
	if err != nil {
		return nil, fmt.Errorf("create validator: %w", err)
	}

	return &allocator{
		pool:      pool,
		validator: validator,
		devToIP:   make(map[int64]string),
		logger:    logger.Named("ip-allocator"),
	}, nil
}

func (a *allocator) Allocate(deviceID int64) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Check if device already has an IP.
	if ip, ok := a.devToIP[deviceID]; ok {
		return ip, nil
	}

	ip, err := a.pool.Allocate(deviceID)
	if err != nil {
		return "", fmt.Errorf("pool allocate: %w", err)
	}

	a.devToIP[deviceID] = ip
	a.logger.Info("IP allocated",
		zap.Int64("deviceID", deviceID),
		zap.String("ip", ip),
	)
	return ip, nil
}

func (a *allocator) Release(ip string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	deviceID, ok := a.pool.GetDeviceID(ip)
	if !ok {
		return fmt.Errorf("IP %s not assigned", ip)
	}

	a.pool.Release(ip)
	delete(a.devToIP, deviceID)

	a.logger.Info("IP released",
		zap.Int64("deviceID", deviceID),
		zap.String("ip", ip),
	)
	return nil
}

func (a *allocator) ReleaseByDevice(deviceID int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	ip, ok := a.devToIP[deviceID]
	if !ok {
		return fmt.Errorf("device %d has no assigned IP", deviceID)
	}

	a.pool.Release(ip)
	delete(a.devToIP, deviceID)

	a.logger.Info("IP released by device",
		zap.Int64("deviceID", deviceID),
		zap.String("ip", ip),
	)
	return nil
}

func (a *allocator) GetDeviceIP(deviceID int64) (string, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	ip, ok := a.devToIP[deviceID]
	return ip, ok
}

func (a *allocator) GetIPDevice(ip string) (int64, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.pool.GetDeviceID(ip)
}

func (a *allocator) AvailableCount() int {
	return a.pool.AvailableCount()
}

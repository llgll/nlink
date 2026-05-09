package ip

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
)

// Pool manages a pool of available IP addresses within a subnet.
type Pool struct {
	mu       sync.Mutex
	subnet   *net.IPNet
	assigned map[string]int64 // ip -> deviceID
	gateway  net.IP           // reserved gateway address
	start    net.IP           // first allocatable IP
	end      net.IP           // last allocatable IP
}

// NewPool creates an IP pool for the given subnet.
// The first usable IP (network+1) is reserved as the gateway.
func NewPool(cidr string) (*Pool, error) {
	_, subnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("parse CIDR: %w", err)
	}

	// Calculate start (network+1 = gateway) and end (broadcast-1).
	ip := make(net.IP, len(subnet.IP))
	copy(ip, subnet.IP)

	// Increment to get first usable IP (gateway).
	gateway := nextIP(ip)
	start := nextIP(gateway) // first allocatable
	end := broadcastAddr(subnet)
	end = prevIP(end) // last allocatable

	return &Pool{
		subnet:   subnet,
		assigned: make(map[string]int64),
		gateway:  gateway,
		start:    start,
		end:      end,
	}, nil
}

// Allocate finds the next available IP and assigns it to the given deviceID.
// Returns the allocated IP string.
func (p *Pool) Allocate(deviceID int64) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Scan from start to end for an unassigned IP.
	for ip := make(net.IP, len(p.start)); ; {
		copy(ip, p.start)
		ipStr := ip.String()

		if _, taken := p.assigned[ipStr]; !taken {
			if ip.Equal(p.end) && p.assigned[ipStr] != 0 {
				break
			}
			p.assigned[ipStr] = deviceID
			return ipStr, nil
		}

		incIP(ip)
		if compareIP(ip, p.end) > 0 {
			break
		}
		// Update start to next IP for next allocation attempt.
		copy(p.start, ip)
	}

	return "", fmt.Errorf("no available IPs in pool")
}

// Release frees an IP address back to the pool.
func (p *Pool) Release(ipStr string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.assigned, ipStr)
}

// IsAssigned checks if an IP is currently assigned.
func (p *Pool) IsAssigned(ipStr string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.assigned[ipStr]
	return ok
}

// GetDeviceID returns the device ID an IP is assigned to.
func (p *Pool) GetDeviceID(ipStr string) (int64, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	id, ok := p.assigned[ipStr]
	return id, ok
}

// Gateway returns the reserved gateway IP.
func (p *Pool) Gateway() string {
	return p.gateway.String()
}

// AvailableCount returns the number of unassigned IPs.
func (p *Pool) AvailableCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	total := ipDiff(p.end, p.start) + 1
	return int(total) - len(p.assigned)
}

// AssignedIPs returns a map of all currently assigned IPs and their device IDs.
func (p *Pool) AssignedIPs() map[string]int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	result := make(map[string]int64, len(p.assigned))
	for k, v := range p.assigned {
		result[k] = v
	}
	return result
}

// --- helper functions ---

func nextIP(ip net.IP) net.IP {
	next := make(net.IP, len(ip))
	copy(next, ip)
	incIP(next)
	return next
}

func prevIP(ip net.IP) net.IP {
	prev := make(net.IP, len(ip))
	copy(prev, ip)
	for i := len(prev) - 1; i >= 0; i-- {
		prev[i]--
		if prev[i] < 255 {
			break
		}
	}
	return prev
}

func incIP(ip net.IP) {
	for i := len(ip) - 1; i >= 0; i-- {
		ip[i]++
		if ip[i] > 0 {
			break
		}
	}
}

func broadcastAddr(n *net.IPNet) net.IP {
	ip := make(net.IP, len(n.IP))
	for i := range ip {
		ip[i] = n.IP[i] | ^n.Mask[i]
	}
	return ip
}

func compareIP(a, b net.IP) int {
	return int(int64(binary.BigEndian.Uint32(a.To4())) - int64(binary.BigEndian.Uint32(b.To4())))
}

func ipDiff(a, b net.IP) int {
	return int(binary.BigEndian.Uint32(a.To4()) - binary.BigEndian.Uint32(b.To4()))
}

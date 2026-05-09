package ip

import (
	"fmt"
	"net"
)

// Validator checks whether an IP address is within allowed private ranges.
type Validator struct {
	allowedRanges []*net.IPNet
}

// NewValidator creates a Validator with the default private ranges:
// 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16.
func NewValidator() (*Validator, error) {
	cidrs := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	}
	ranges := make([]*net.IPNet, 0, len(cidrs))
	for _, cidr := range cidrs {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			return nil, fmt.Errorf("parse CIDR %s: %w", cidr, err)
		}
		ranges = append(ranges, network)
	}
	return &Validator{allowedRanges: ranges}, nil
}

// IsAllowed checks if the given IP is within one of the allowed private ranges.
func (v *Validator) IsAllowed(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	for _, network := range v.allowedRanges {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// Validate returns an error if the IP is not in an allowed range.
func (v *Validator) Validate(ipStr string) error {
	if !v.IsAllowed(ipStr) {
		return fmt.Errorf("IP %s is not in an allowed private range", ipStr)
	}
	return nil
}

// AllowedRanges returns the configured CIDR ranges.
func (v *Validator) AllowedRanges() []string {
	result := make([]string, len(v.allowedRanges))
	for i, r := range v.allowedRanges {
		result[i] = r.String()
	}
	return result
}

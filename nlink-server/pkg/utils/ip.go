package utils

import (
	"fmt"
	"net"
	"strings"
)

// IsPrivateIP checks if an IP address is in a private range (RFC 1918).
func IsPrivateIP(ip net.IP) bool {
	if ip == nil {
		return false
	}

	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"127.0.0.0/8",    // loopback
		"169.254.0.0/16", // link-local
		"::1/128",        // IPv6 loopback
		"fc00::/7",       // IPv6 unique local
		"fe80::/10",      // IPv6 link-local
	}

	for _, cidr := range privateRanges {
		_, network, _ := net.ParseCIDR(cidr)
		if network != nil && network.Contains(ip) {
			return true
		}
	}
	return false
}

// IsPublicIP checks if an IP address is a public (non-private) address.
func IsPublicIP(ip net.IP) bool {
	return ip != nil && !IsPrivateIP(ip)
}

// IsIPv4 checks if the given IP is an IPv4 address.
func IsIPv4(ip net.IP) bool {
	return ip != nil && ip.To4() != nil
}

// IsIPv6 checks if the given IP is an IPv6 address.
func IsIPv6(ip net.IP) bool {
	return ip != nil && ip.To4() == nil && ip.To16() != nil
}

// ParseIP parses a string and returns a net.IP. Returns nil if invalid.
func ParseIP(s string) net.IP {
	return net.ParseIP(strings.TrimSpace(s))
}

// ParseIPPort parses a "host:port" or "ip:port" string.
// Returns the IP and port separately.
func ParseIPPort(addr string) (net.IP, int, error) {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to split host:port %q: %w", addr, err)
	}

	ip := net.ParseIP(host)
	if ip == nil {
		return nil, 0, fmt.Errorf("invalid IP address: %s", host)
	}

	var port int
	if _, err := fmt.Sscanf(portStr, "%d", &port); err != nil {
		return nil, 0, fmt.Errorf("invalid port %q: %w", portStr, err)
	}

	if port < 0 || port > 65535 {
		return nil, 0, fmt.Errorf("port out of range: %d", port)
	}

	return ip, port, nil
}

// GetLocalIP returns the first non-loopback IPv4 address of the local machine.
func GetLocalIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", fmt.Errorf("failed to get interface addresses: %w", err)
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		if ipNet.IP.IsLoopback() {
			continue
		}
		if IsIPv4(ipNet.IP) && !IsPrivateIP(ipNet.IP) {
			continue
		}
		if IsIPv4(ipNet.IP) {
			return ipNet.IP.String(), nil
		}
	}

	return "", fmt.Errorf("no suitable local IPv4 address found")
}

// GetPublicIP attempts to determine the machine's public IP by
// checking all network interfaces.
func GetPublicIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", fmt.Errorf("failed to get interface addresses: %w", err)
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		if IsPublicIP(ipNet.IP) && IsIPv4(ipNet.IP) {
			return ipNet.IP.String(), nil
		}
	}

	return "", fmt.Errorf("no public IPv4 address found")
}

// IPInRange checks if an IP is within a given CIDR range.
func IPInRange(ipStr, cidr string) (bool, error) {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false, fmt.Errorf("invalid IP: %s", ipStr)
	}

	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return false, fmt.Errorf("invalid CIDR %q: %w", cidr, err)
	}

	return network.Contains(ip), nil
}

// GetSubnet returns the network address for a given IP and subnet mask.
func GetSubnet(ip net.IP, mask net.IPMask) string {
	if ip == nil || mask == nil {
		return ""
	}
	network := ip.Mask(mask)
ones, _ := mask.Size()
	return fmt.Sprintf("%s/%d", network.String(), ones)
}

// IsValidPort checks if a port number is valid (1-65535).
func IsValidPort(port int) bool {
	return port > 0 && port <= 65535
}

// NormalizeIP normalizes an IP address string.
// For IPv6, it returns the canonical form.
func NormalizeIP(ipStr string) string {
	ip := ParseIP(ipStr)
	if ip == nil {
		return ipStr
	}
	return ip.String()
}

// IPToString safely converts a net.IP to string.
func IPToString(ip net.IP) string {
	if ip == nil {
		return ""
	}
	return ip.String()
}

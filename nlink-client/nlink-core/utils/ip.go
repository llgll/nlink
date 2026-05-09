package utils

import (
	"net"
	"strings"
)

// IsSameSubnet 判断两个IP是否在同一子网
func IsSameSubnet(ip1, ip2 net.IP, mask net.IPMask) bool {
	return ip1.Mask(mask).Equal(ip2.Mask(mask))
}

// IsValidVirtualIP 校验虚拟IP是否合法
func IsValidVirtualIP(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	// 必须是10.200.x.x网段
	return strings.HasPrefix(ip, "10.200.")
}

// ParseCIDR 解析CIDR
func ParseCIDR(cidr string) (*net.IPNet, error) {
	_, ipNet, err := net.ParseCIDR(cidr)
	return ipNet, err
}

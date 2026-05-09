package platform

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/nlink/core/tun"
)

// WindowsRoute Windows路由管理
type WindowsRoute struct {
	tunName string
}

// NewWindowsRoute 创建路由管理实例
func NewWindowsRoute() *WindowsRoute {
	return &WindowsRoute{}
}

// SetTunName 设置TUN设备名
func (r *WindowsRoute) SetTunName(name string) {
	r.tunName = name
}

// AddRoute 添加路由
func (r *WindowsRoute) AddRoute(cidr string, tunName string) error {
	parts := strings.Split(cidr, "/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid CIDR: %s", cidr)
	}
	dest := parts[0]
	mask := cidrToMask(parts[1])

	cmd := fmt.Sprintf(`netsh interface ip add route %s %s "%s" store=persistent`, dest, mask, tunName)
	out, err := exec.Command("cmd", "/c", cmd).CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "exists") {
			return nil
		}
		return fmt.Errorf("add route failed: %s, %v", string(out), err)
	}
	return nil
}

// DeleteRoute 删除路由
func (r *WindowsRoute) DeleteRoute(cidr string) error {
	parts := strings.Split(cidr, "/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid CIDR: %s", cidr)
	}
	dest := parts[0]
	mask := cidrToMask(parts[1])

	cmd := fmt.Sprintf(`netsh interface ip delete route %s %s "%s" store=persistent`, dest, mask, r.tunName)
	out, err := exec.Command("cmd", "/c", cmd).CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "not find") {
			return nil
		}
		return fmt.Errorf("delete route failed: %s, %v", string(out), err)
	}
	return nil
}

// GetRoutes 获取NLink相关路由
func (r *WindowsRoute) GetRoutes() ([]tun.RouteEntry, error) {
	cmd := `netsh interface ip show routes`
	out, err := exec.Command("cmd", "/c", cmd).CombinedOutput()
	if err != nil {
		return nil, err
	}

	var routes []tun.RouteEntry
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		if strings.Contains(line, "10.200.") && strings.Contains(line, r.tunName) {
			routes = append(routes, tun.RouteEntry{
				CIDR:    extractCIDR(line),
				TunName: r.tunName,
			})
		}
	}
	return routes, nil
}

// Cleanup 清理所有NLink路由
func (r *WindowsRoute) Cleanup() error {
	routes, err := r.GetRoutes()
	if err != nil {
		return err
	}
	for _, route := range routes {
		if err := r.DeleteRoute(route.CIDR); err != nil {
			// 忽略删除失败
		}
	}
	return nil
}

// cidrToMask 将CIDR前缀长度转为子网掩码
func cidrToMask(prefix string) string {
	switch prefix {
	case "8":
		return "255.0.0.0"
	case "16":
		return "255.255.0.0"
	case "24":
		return "255.255.255.0"
	default:
		return "255.255.0.0"
	}
}

// extractCIDR 从netsh输出中提取CIDR
func extractCIDR(line string) string {
	fields := strings.Fields(line)
	if len(fields) >= 3 {
		return fields[1] + "/" + maskToCIDR(fields[2])
	}
	return ""
}

// maskToCIDR 将子网掩码转为CIDR前缀长度
func maskToCIDR(mask string) string {
	switch mask {
	case "255.0.0.0":
		return "8"
	case "255.255.0.0":
		return "16"
	case "255.255.255.0":
		return "24"
	default:
		return "16"
	}
}

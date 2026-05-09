package platform

// LinuxRoute Linux路由管理
type LinuxRoute struct{}

// NewLinuxRoute 创建路由管理实例
func NewLinuxRoute() *LinuxRoute {
	return &LinuxRoute{}
}

// AddRoute 添加路由
func (r *LinuxRoute) AddRoute(cidr string, tunName string) error {
	// TODO: ip route add
	return nil
}

// DeleteRoute 删除路由
func (r *LinuxRoute) DeleteRoute(cidr string) error {
	// TODO: ip route del
	return nil
}

// GetRoutes 获取路由列表
func (r *LinuxRoute) GetRoutes() ([]Route, error) {
	return nil, nil
}

// Cleanup 清理路由
func (r *LinuxRoute) Cleanup() error {
	return nil
}

// Route 路由条目
type Route struct {
	CIDR    string
	TunName string
}

package platform

// LinuxService systemd服务管理
type LinuxService struct {
	serviceName string
}

// NewLinuxService 创建服务管理实例
func NewLinuxService() *LinuxService {
	return &LinuxService{
		serviceName: "nlink",
	}
}

// Install 安装systemd服务
func (s *LinuxService) Install() error {
	// TODO: 复制nlink.service到/etc/systemd/system/
	return nil
}

// Uninstall 卸载服务
func (s *LinuxService) Uninstall() error {
	return nil
}

// Start 启动服务
func (s *LinuxService) Start() error {
	return nil
}

// Stop 停止服务
func (s *LinuxService) Stop() error {
	return nil
}

// Restart 重启服务
func (s *LinuxService) Restart() error {
	return nil
}

// Status 获取服务状态
func (s *LinuxService) Status() (string, error) {
	return "stopped", nil
}

package platform

// iOSService iOS服务管理
type iOSService struct{}

// NewIOSService 创建iOS服务管理实例
func NewIOSService() *iOSService {
	return &iOSService{}
}

// Start 启动
func (s *iOSService) Start() error {
	return nil
}

// Stop 停止
func (s *iOSService) Stop() error {
	return nil
}

package platform

// AndroidService Android服务管理
type AndroidService struct{}

// NewAndroidService 创建服务管理实例
func NewAndroidService() *AndroidService {
	return &AndroidService{}
}

// Start 启动前台Service
func (s *AndroidService) Start() error {
	// TODO: 通过JNI启动前台Service
	return nil
}

// Stop 停止Service
func (s *AndroidService) Stop() error {
	return nil
}

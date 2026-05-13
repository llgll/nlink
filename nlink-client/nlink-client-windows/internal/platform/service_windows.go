package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// WindowsService Windows服务管理
type WindowsService struct {
	serviceName string
	displayName string
}

// NewWindowsService 创建服务管理实例
func NewWindowsService() *WindowsService {
	return &WindowsService{
		serviceName: "NLink",
		displayName: "NLink P2P 虚拟内网客户端",
	}
}

// Install 安装为Windows服务
func (s *WindowsService) Install() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取可执行文件路径失败: %w", err)
	}
	exePath, err := filepath.Abs(exe)
	if err != nil {
		return err
	}

	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("连接服务管理器失败: %w", err)
	}
	defer m.Disconnect()

	// 检查服务是否已存在
	svcExists, err := m.OpenService(s.serviceName)
	if err == nil {
		svcExists.Close()
		return fmt.Errorf("服务 %s 已存在", s.serviceName)
	}

	// 创建服务
	// 第二个参数是完整命令行（exe + 参数），SCM 会按此调用
	cmdLine := fmt.Sprintf(`"%s" service run`, exePath)
	svcCreate, err := m.CreateService(s.serviceName, cmdLine, mgr.Config{
		DisplayName: s.displayName,
		StartType:   mgr.StartAutomatic,
		Description: "NLink 去中心化P2P虚拟内网客户端",
	})
	if err != nil {
		return fmt.Errorf("创建服务失败: %w", err)
	}
	defer svcCreate.Close()

	fmt.Printf("服务 '%s' 安装成功\n", s.serviceName)
	fmt.Printf("  可执行文件: %s\n", exePath)
	fmt.Printf("  启动类型: 自动\n")
	return nil
}

// Uninstall 卸载服务
func (s *WindowsService) Uninstall() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("连接服务管理器失败: %w", err)
	}
	defer m.Disconnect()

	service, err := m.OpenService(s.serviceName)
	if err != nil {
		return fmt.Errorf("服务 %s 不存在", s.serviceName)
	}
	defer service.Close()

	// 先停止服务
	status, err := service.Query()
	if err == nil && status.State != svc.Stopped {
		_, _ = service.Control(svc.Stop)
		time.Sleep(2 * time.Second)
	}

	if err := service.Delete(); err != nil {
		return fmt.Errorf("删除服务失败: %w", err)
	}

	fmt.Printf("服务 '%s' 卸载成功\n", s.serviceName)
	return nil
}

// Start 启动服务
func (s *WindowsService) Start() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	service, err := m.OpenService(s.serviceName)
	if err != nil {
		return fmt.Errorf("服务 %s 不存在: %w", s.serviceName, err)
	}
	defer service.Close()

	if err := service.Start(); err != nil {
		return fmt.Errorf("启动服务失败: %w", err)
	}

	fmt.Printf("服务 '%s' 已启动\n", s.serviceName)
	return nil
}

// Stop 停止服务
func (s *WindowsService) Stop() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	service, err := m.OpenService(s.serviceName)
	if err != nil {
		return fmt.Errorf("服务 %s 不存在: %w", s.serviceName, err)
	}
	defer service.Close()

	status, err := service.Query()
	if err != nil {
		return err
	}
	if status.State == svc.Stopped {
		fmt.Printf("服务 '%s' 已经停止\n", s.serviceName)
		return nil
	}

	if _, err := service.Control(svc.Stop); err != nil {
		return fmt.Errorf("停止服务失败: %w", err)
	}

	// 等待停止
	for i := 0; i < 10; i++ {
		time.Sleep(1 * time.Second)
		status, _ = service.Query()
		if status.State == svc.Stopped {
			break
		}
	}

	fmt.Printf("服务 '%s' 已停止\n", s.serviceName)
	return nil
}

// Restart 重启服务
func (s *WindowsService) Restart() error {
	if err := s.Stop(); err != nil {
		// 忽略停止失败（可能已经停止）
	}
	time.Sleep(1 * time.Second)
	return s.Start()
}

// Status 获取服务状态
func (s *WindowsService) Status() (string, error) {
	m, err := mgr.Connect()
	if err != nil {
		return "", err
	}
	defer m.Disconnect()

	service, err := m.OpenService(s.serviceName)
	if err != nil {
		return "未安装", nil
	}
	defer service.Close()

	status, err := service.Query()
	if err != nil {
		return "未知", err
	}

	switch status.State {
	case svc.Stopped:
		return "已停止", nil
	case svc.StartPending:
		return "启动中", nil
	case svc.StopPending:
		return "停止中", nil
	case svc.Running:
		return "运行中", nil
	case svc.ContinuePending:
		return "恢复中", nil
	case svc.PausePending:
		return "暂停中", nil
	case svc.Paused:
		return "已暂停", nil
	default:
		return "未知", nil
	}
}

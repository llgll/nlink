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
		displayName: "NLink P2P Virtual Network Client",
	}
}

// Install 安装为Windows服务
func (s *WindowsService) Install() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("get executable path failed: %w", err)
	}
	exePath, err := filepath.Abs(exe)
	if err != nil {
		return err
	}

	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect service manager failed: %w", err)
	}
	defer m.Disconnect()

	// 检查服务是否已存在
	svcExists, err := m.OpenService(s.serviceName)
	if err == nil {
		svcExists.Close()
		return fmt.Errorf("service %s already exists", s.serviceName)
	}

	// 创建服务
	svcCreate, err := m.CreateService(s.serviceName, exePath, mgr.Config{
		DisplayName: s.displayName,
		StartType:   mgr.StartAutomatic,
		Description: "NLink decentralized P2P virtual network client",
	})
	if err != nil {
		return fmt.Errorf("create service failed: %w", err)
	}
	defer svcCreate.Close()

	fmt.Printf("Service '%s' installed successfully\n", s.serviceName)
	fmt.Printf("  Executable: %s\n", exePath)
	fmt.Printf("  Start type: Automatic\n")
	return nil
}

// Uninstall 卸载服务
func (s *WindowsService) Uninstall() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect service manager failed: %w", err)
	}
	defer m.Disconnect()

	service, err := m.OpenService(s.serviceName)
	if err != nil {
		return fmt.Errorf("service %s not found", s.serviceName)
	}
	defer service.Close()

	// 先停止服务
	status, err := service.Query()
	if err == nil && status.State != svc.Stopped {
		_, _ = service.Control(svc.Stop)
		time.Sleep(2 * time.Second)
	}

	if err := service.Delete(); err != nil {
		return fmt.Errorf("delete service failed: %w", err)
	}

	fmt.Printf("Service '%s' uninstalled successfully\n", s.serviceName)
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
		return fmt.Errorf("service %s not found: %w", s.serviceName, err)
	}
	defer service.Close()

	if err := service.Start(); err != nil {
		return fmt.Errorf("start service failed: %w", err)
	}

	fmt.Printf("Service '%s' started\n", s.serviceName)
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
		return fmt.Errorf("service %s not found: %w", s.serviceName, err)
	}
	defer service.Close()

	status, err := service.Query()
	if err != nil {
		return err
	}
	if status.State == svc.Stopped {
		fmt.Printf("Service '%s' is already stopped\n", s.serviceName)
		return nil
	}

	if _, err := service.Control(svc.Stop); err != nil {
		return fmt.Errorf("stop service failed: %w", err)
	}

	// 等待停止
	for i := 0; i < 10; i++ {
		time.Sleep(1 * time.Second)
		status, _ = service.Query()
		if status.State == svc.Stopped {
			break
		}
	}

	fmt.Printf("Service '%s' stopped\n", s.serviceName)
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
		return "not installed", nil
	}
	defer service.Close()

	status, err := service.Query()
	if err != nil {
		return "unknown", err
	}

	switch status.State {
	case svc.Stopped:
		return "stopped", nil
	case svc.StartPending:
		return "starting", nil
	case svc.StopPending:
		return "stopping", nil
	case svc.Running:
		return "running", nil
	case svc.ContinuePending:
		return "resuming", nil
	case svc.PausePending:
		return "pausing", nil
	case svc.Paused:
		return "paused", nil
	default:
		return "unknown", nil
	}
}

package platform

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

// WintunDevice Windows TUN设备实现
type WintunDevice struct {
	name    string
	ip      net.IP
	mtu     int
	running bool
	adapter uintptr
	session uintptr
	mu      sync.Mutex
	stopCh  chan struct{}
}

// NewWintunDevice 创建Wintun设备实例
func NewWintunDevice() *WintunDevice {
	return &WintunDevice{
		stopCh: make(chan struct{}),
	}
}

// Create 创建虚拟网卡
func (d *WintunDevice) Create(name string, ip net.IP, mtu int) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.name = name
	d.ip = ip
	d.mtu = mtu

	// 1. 加载wintun.dll
	dllPath := findWintunDLL()
	if dllPath == "" {
		return fmt.Errorf("wintun.dll not found")
	}

	dll, err := windows.LoadDLL(dllPath)
	if err != nil {
		return fmt.Errorf("load wintun.dll failed: %w", err)
	}
	defer dll.Release()

	// 2. 创建适配器
	createAdapter := dll.MustFindProc("WintunCreateAdapter")
	adapter, _, err := createAdapter.Call(
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(name))),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("NLink"))),
		0,
	)
	if adapter == 0 {
		return fmt.Errorf("create adapter failed: %w", err)
	}
	d.adapter = adapter

	// 3. 启动会话
	startSession := dll.MustFindProc("WintunStartSession")
	session, _, err := startSession.Call(adapter, 0)
	if session == 0 {
		return fmt.Errorf("start session failed: %w", err)
	}
	d.session = session

	// 4. 配置IP地址
	if err := configureIP(name, ip, mtu); err != nil {
		return fmt.Errorf("configure IP failed: %w", err)
	}

	d.running = true
	return nil
}

// Read 读取数据包
func (d *WintunDevice) Read(buf []byte) (int, error) {
	if !d.running {
		return 0, fmt.Errorf("device not running")
	}

	dll, err := windows.LoadDLL(findWintunDLL())
	if err != nil {
		return 0, err
	}
	defer dll.Release()

	receivePacket := dll.MustFindProc("WintunReceivePacket")
	packetSize := uint32(0)
	packet, _, err := receivePacket.Call(d.session, uintptr(unsafe.Pointer(&packetSize)))
	if packet == 0 {
		return 0, fmt.Errorf("receive packet failed: %w", err)
	}

	//nolint:govet // packet is a valid pointer returned from wintun DLL call, safe to convert
	n := copy(buf, unsafe.Slice((*byte)(unsafe.Pointer(packet)), int(packetSize)))

	endSession := dll.MustFindProc("WintunReleaseReceivePacket")
	endSession.Call(d.session, packet)

	return n, nil
}

// Write 写入数据包
func (d *WintunDevice) Write(buf []byte) (int, error) {
	if !d.running {
		return 0, fmt.Errorf("device not running")
	}

	dll, err := windows.LoadDLL(findWintunDLL())
	if err != nil {
		return 0, err
	}
	defer dll.Release()

	allocateSendPacket := dll.MustFindProc("WintunAllocateSendPacket")
	packet, _, err := allocateSendPacket.Call(d.session, uintptr(len(buf)))
	if packet == 0 {
		return 0, fmt.Errorf("allocate send packet failed: %w", err)
	}

	//nolint:govet // packet is a valid pointer returned from wintun DLL call, safe to convert
	copy(unsafe.Slice((*byte)(unsafe.Pointer(packet)), len(buf)), buf)

	sendPacket := dll.MustFindProc("WintunSendPacket")
	sendPacket.Call(d.session, packet)

	return len(buf), nil
}

// Close 关闭设备
func (d *WintunDevice) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.running {
		return nil
	}
	d.running = false
	close(d.stopCh)

	dllPath := findWintunDLL()
	if dllPath == "" {
		return nil
	}

	dll, err := windows.LoadDLL(dllPath)
	if err != nil {
		return nil
	}
	defer dll.Release()

	if d.session != 0 {
		endSession := dll.MustFindProc("WintunEndSession")
		endSession.Call(d.session)
	}

	if d.adapter != 0 {
		closeAdapter := dll.MustFindProc("WintunCloseAdapter")
		closeAdapter.Call(d.adapter)
	}

	return nil
}

// findWintunDLL 查找wintun.dll
func findWintunDLL() string {
	// 1. 当前目录
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exe)
		path := filepath.Join(dir, "wintun.dll")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	// 2. 系统PATH
	return "wintun.dll"
}

// configureIP 配置IP地址和路由
func configureIP(name string, ip net.IP, mtu int) error {
	// 使用netsh配置IP
	ipStr := ip.String()
	mask := "255.255.0.0"

	// netsh interface ip set address name="nlink0" static 10.200.1.100 255.255.0.0
	cmd := fmt.Sprintf(`netsh interface ip set address name="%s" static %s %s`, name, ipStr, mask)
	if err := runCommand(cmd); err != nil {
		return err
	}

	// 设置MTU
	cmd = fmt.Sprintf(`netsh interface ipv4 set subinterface "%s" mtu=%d store=persistent`, name, mtu)
	return runCommand(cmd)
}

func runCommand(cmd string) error {
	var procInfo windows.ProcessInformation
	err := windows.CreateProcess(
		nil,
		windows.StringToUTF16Ptr("cmd /c "+cmd),
		nil, nil, false,
		windows.CREATE_NO_WINDOW,
		nil, nil, &windows.StartupInfo{}, &procInfo,
	)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(procInfo.Process)
	defer windows.CloseHandle(procInfo.Thread)

	windows.WaitForSingleObject(procInfo.Process, windows.INFINITE)
	return nil
}

// RunAsService 以Windows服务方式运行
func RunAsService(kernel interface {
	Start() error
	Stop() error
}) error {
	return svc.Run("NLink", &serviceHandler{kernel: kernel})
}

type serviceHandler struct {
	kernel interface {
		Start() error
		Stop() error
	}
}

func (s *serviceHandler) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown
	changes <- svc.Status{State: svc.StartPending}

	if err := s.kernel.Start(); err != nil {
		return true, 1
	}

	changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}

	for c := range r {
		switch c.Cmd {
		case svc.Interrogate:
			changes <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			changes <- svc.Status{State: svc.StopPending}
			s.kernel.Stop()
			return false, 0
		}
	}
	return false, 0
}

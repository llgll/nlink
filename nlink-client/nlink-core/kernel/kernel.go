package kernel

import (
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/nlink/core/config"
	"github.com/nlink/core/connection"
	"github.com/nlink/core/crypto"
	"github.com/nlink/core/device"
	"github.com/nlink/core/event"
	"github.com/nlink/core/logger"
	"github.com/nlink/core/nat"
	"github.com/nlink/core/p2p"
	"github.com/nlink/core/platform"
	"github.com/nlink/core/portforward"
	"github.com/nlink/core/storage"
	"github.com/nlink/core/storage/badger"
	"github.com/nlink/core/traffic"
	"github.com/nlink/core/tun"
	"github.com/nlink/core/utils"
)

// ConnState 连接状态
type ConnState int

const (
	StateInit ConnState = iota
	StateConnecting
	StateConnected
	StateOnline
	StateReconnecting
	StateDisconnected
)

func (s ConnState) String() string {
	switch s {
	case StateInit:
		return "Init"
	case StateConnecting:
		return "Connecting"
	case StateConnected:
		return "Connected"
	case StateOnline:
		return "Online"
	case StateReconnecting:
		return "Reconnecting"
	case StateDisconnected:
		return "Disconnected"
	default:
		return "Unknown"
	}
}

// Kernel 内核主控
type Kernel struct {
	// 配置
	token      string
	serverURL  string
	deviceID   string
	deviceCode string // 业务Code（展示用，格式 DEV_ULID）
	state      ConnState
	running    bool
	mu         sync.RWMutex
	stopCh     chan struct{}

	// 平台依赖（由调用方注入）
	tunDevice      tun.Device
	tunRoute       tun.Route
	deviceIdentity platform.DeviceIdentity // 平台设备标识（Windows: BIOS UUID）
	osType         int                     // 操作系统类型: 0=unknown, 1=windows, 2=linux, 3=macos, 4=android, 5=ios

	// 子模块
	cfg         *config.Config
	store       storage.Storage
	client      connection.SignalClient
	deviceMgr   *device.Manager
	deviceSync  *device.Sync
	tunMgr      *tun.Manager
	natDetector *nat.Detector
	p2pEngine   *p2p.Engine
	puncher     *p2p.HolePuncher
	scheduler   *traffic.Scheduler
	portFwdMgr  *portforward.Manager
	portFwdMux  *portforward.Multiplexer
	eventBus    *event.EventBus

	// 每对端加密会话
	cryptoSessions map[string]*crypto.Session
}

// New 创建内核实例（平台层注入 TUN 和路由实现）
func New(tunDevice tun.Device, tunRoute tun.Route) *Kernel {
	return &Kernel{
		state:          StateInit,
		stopCh:         make(chan struct{}),
		tunDevice:      tunDevice,
		tunRoute:       tunRoute,
		cryptoSessions: make(map[string]*crypto.Session),
	}
}

// SetToken 设置认证Token
func (k *Kernel) SetToken(token string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.token = token
}

// SetServerURL 设置服务端地址
func (k *Kernel) SetServerURL(url string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.serverURL = url
}

// SetDeviceIdentity 设置平台设备标识
// 必须在 Start() 之前调用
func (k *Kernel) SetDeviceIdentity(identity platform.DeviceIdentity) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.deviceIdentity = identity
}

// SetOSType 设置操作系统类型
// 必须在 Start() 之前调用
func (k *Kernel) SetOSType(osType int) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.osType = osType
}

// Token 获取Token
func (k *Kernel) Token() string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.token
}

// ServerURL 获取服务端地址
func (k *Kernel) ServerURL() string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.serverURL
}

// DeviceID 获取设备ID
func (k *Kernel) DeviceID() string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.deviceID
}

// DeviceCode 获取设备业务Code
func (k *Kernel) DeviceCode() string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.deviceCode
}

// GetAllDevices 获取所有已知设备列表
func (k *Kernel) GetAllDevices() []*device.DeviceInfo {
	return k.deviceMgr.GetAllDevices()
}

// State 获取连接状态
func (k *Kernel) State() ConnState {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.state
}

// IsRunning 是否运行中
func (k *Kernel) IsRunning() bool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.running
}

// StopCh 获取停止信号通道
func (k *Kernel) StopCh() <-chan struct{} {
	return k.stopCh
}

// Start 启动内核
func (k *Kernel) Start() error {
	k.mu.Lock()
	if k.running {
		k.mu.Unlock()
		return fmt.Errorf("kernel already running")
	}
	k.running = true
	k.stopCh = make(chan struct{})
	k.mu.Unlock()

	logger.Infof("NLink kernel starting...")

	// ── 1. 加载配置 ──────────────────────────────────────────
	k.setState(StateConnecting)

	cfg, err := config.Load()
	if err != nil {
		k.running = false
		return fmt.Errorf("load config failed: %w", err)
	}
	k.cfg = cfg

	// 命令行参数优先于配置文件
	if k.serverURL == "" {
		k.serverURL = cfg.Server.SignalURL
	}
	if k.token == "" {
		k.token = cfg.Auth.Token
	}
	if k.token == "" {
		k.running = false
		return fmt.Errorf("token is required: use --token flag or config file")
	}

	// ── 2. 初始化存储 ────────────────────────────────────────
	store, err := badger.New("data")
	if err != nil {
		logger.Warnf("Storage init failed (non-fatal): %v", err)
	} else {
		k.store = store
	}

	// ── 3. 设备唯一标识 ────────────────────────────────────
	var deviceKey string
	if k.deviceIdentity != nil {
		deviceKey, err = k.deviceIdentity.GetDeviceKey()
		if err != nil {
			k.running = false
			return fmt.Errorf("get device key failed: %w", err)
		}
	} else {
		k.running = false
		return fmt.Errorf("device identity not set, call SetDeviceIdentity() before Start()")
	}
	logger.Infof("Device key: %s", deviceKey)

	// ── 4. 事件总线 ──────────────────────────────────────────
	k.eventBus = event.NewEventBus()

	// ── 5. 设备管理 ──────────────────────────────────────────
	k.deviceMgr = device.NewManager()
	k.deviceSync = device.NewSync(k.deviceMgr)

	// ── 6. NAT 探测 ──────────────────────────────────────────
	stunServers := []string{"stun.l.google.com:19302", "stun1.l.google.com:19302"}
	k.natDetector = nat.NewDetector(stunServers, 5*time.Second)

	lanIP, err := nat.GetLocalIP()
	if err != nil {
		logger.Warnf("Get local IP failed: %v", err)
		lanIP = "0.0.0.0"
	}
	logger.Infof("LAN IP: %s", lanIP)

	// ── 7. P2P 引擎 ──────────────────────────────────────────
	punchTimeout := time.Duration(cfg.P2P.PunchTimeout) * time.Second
	k.puncher = p2p.NewHolePuncher(punchTimeout)
	k.p2pEngine = p2p.NewEngine()

	// ── 8. 连接信令服务器 ────────────────────────────────────
	k.client = connection.NewQUICClient(k.serverURL, k.token, deviceKey, cfg.Client.DeviceAlias, lanIP, k.osType)
	k.registerHandlers()

	// 设置重连回调：清理旧会话 + 重新注册
	k.client.SetOnReconnect(func() {
		logger.Infof("Reconnected, cleaning up stale sessions...")

		// 清理旧的 P2P 会话
		k.p2pEngine.Stop()
		k.p2pEngine = p2p.NewEngine()

		// 清理加密会话
		k.mu.Lock()
		k.cryptoSessions = make(map[string]*crypto.Session)
		k.mu.Unlock()

		// 清理设备列表（服务端会重新推送）
		for _, dev := range k.deviceMgr.GetAllDevices() {
			if dev.DeviceID != k.deviceID {
				k.deviceMgr.RemoveDevice(dev.DeviceID)
			}
		}

		// Auth 已处理设备注册，更新设备信息
		if k.client.DeviceID() != "" {
			k.mu.Lock()
			k.deviceID = k.client.DeviceID()
			k.deviceCode = k.client.DeviceCode()
			k.mu.Unlock()
			vip := k.client.VirtualIP()
			if cfg.Network.VirtualIP != "" {
				vip = cfg.Network.VirtualIP
			}

			displayName := k.client.DeviceName()
			if displayName == "" {
				displayName = cfg.Client.DeviceAlias
			}

			k.deviceMgr.SetCurrentDevice(&device.DeviceInfo{
				DeviceCode: k.client.DeviceCode(),
				DeviceID:   k.client.DeviceID(),
				DeviceName: displayName,
				VirtualIP:  vip,
				Status:     "online",
			})
			logger.Infof("Re-auth successful, deviceID=%s, VIP=%s", k.client.DeviceID(), vip)
		}
	})

	if err := k.client.Connect(); err != nil {
		logger.Warnf("Signal server connect failed: %v (will retry)", err)
	} else {
		logger.Infof("Connected to signal server: %s", k.serverURL)
	}

	// ── 9. 设备注册 ──────────────────────────────────────────
	// Auth 已完成设备注册（存在则返回，不存在则新建）
	if k.client.DeviceID() != "" {
		// Auth 成功，直接使用返回的 deviceID + virtualIP
		k.mu.Lock()
		k.deviceID = k.client.DeviceID()
		k.deviceCode = k.client.DeviceCode()
		k.mu.Unlock()

		virtualIP := k.client.VirtualIP()
		if cfg.Network.VirtualIP != "" {
			virtualIP = cfg.Network.VirtualIP
		}

		// 优先用 auth_resp 返回的 deviceName，其次用配置文件 alias
		displayName := k.client.DeviceName()
		if displayName == "" {
			displayName = cfg.Client.DeviceAlias
		}

		k.deviceMgr.SetCurrentDevice(&device.DeviceInfo{
			DeviceCode: k.client.DeviceCode(),
			DeviceID:   k.client.DeviceID(),
			DeviceName: displayName,
			VirtualIP:  virtualIP,
			Status:     "online",
		})
		logger.Infof("Device registered via auth: id=%s, vip=%s", k.client.DeviceID(), virtualIP)
	} else if cfg.Network.VirtualIP != "" {
		// 配置文件已指定虚拟IP，直接使用
		k.deviceMgr.SetCurrentDevice(&device.DeviceInfo{
			DeviceName: cfg.Client.DeviceAlias,
			VirtualIP:  cfg.Network.VirtualIP,
			Status:     "online",
		})
		logger.Infof("Using configured virtual IP: %s", cfg.Network.VirtualIP)
	} else {
		logger.Infof("Auth did not return deviceID, waiting for virtual_ip_assigned from server")
	}

	if cfg.Client.DeviceAlias != "" && k.client.DeviceID() == "" {
		k.deviceMgr.SetCurrentDevice(&device.DeviceInfo{
			DeviceName: cfg.Client.DeviceAlias,
			Status:     "online",
		})
	}

	// ── 10. 虚拟网卡 ────────────────────────────────────────
	tunIP := net.ParseIP(cfg.Network.VirtualIP)
	if tunIP == nil {
		// 等待服务端分配（最多 5 秒）
		logger.Infof("Waiting for virtual IP assignment...")
		for i := 0; i < 50; i++ {
			time.Sleep(100 * time.Millisecond)
			if cur := k.deviceMgr.GetCurrentDevice(); cur != nil && cur.VirtualIP != "" {
				tunIP = net.ParseIP(cur.VirtualIP)
				if tunIP != nil {
					break
				}
			}
		}
		if tunIP == nil {
			logger.Warnf("No virtual IP available, TUN not started")
		}
	}

	if tunIP != nil {
		k.tunMgr = tun.NewManager(k.tunDevice, k.tunRoute)
		if err := k.tunMgr.Start(tunIP); err != nil {
			logger.Warnf("TUN start failed: %v", err)
		} else {
			logger.Infof("TUN device started: %s / %s", k.tunMgr.Name(), tunIP)
		}
	}

	// ── 11. 流量调度器 ───────────────────────────────────────
	k.scheduler = traffic.NewScheduler()

	// ── 12. 端口转发 ────────────────────────────────────────
	k.portFwdMgr = portforward.NewManager()
	k.portFwdMux = portforward.NewMultiplexer()

	// ── 13. 数据包处理循环 ───────────────────────────────────
	if k.tunMgr != nil && k.tunMgr.IsRunning() {
		go k.packetReadLoop()
	}

	logger.Infof("NLink kernel started")
	logger.Infof("  Server:     %s", k.serverURL)
	logger.Infof("  Token:      %s...%s", k.token[:min(10, len(k.token))], k.token[max(0, len(k.token)-5):])
	if tunIP != nil {
		logger.Infof("  Virtual IP: %s", tunIP)
	}

	return nil
}

// Stop 停止内核
func (k *Kernel) Stop() error {
	k.mu.Lock()
	if !k.running {
		k.mu.Unlock()
		return fmt.Errorf("kernel not running")
	}
	k.running = false
	k.mu.Unlock()

	logger.Infof("NLink kernel stopping...")
	close(k.stopCh)

	// 按依赖顺序逆序清理
	if k.portFwdMgr != nil {
		k.portFwdMux.CloseAll()
	}
	if k.p2pEngine != nil {
		k.p2pEngine.Stop()
	}
	if k.tunMgr != nil {
		if err := k.tunMgr.Stop(); err != nil {
			logger.Warnf("TUN stop error: %v", err)
		}
	}
	if k.client != nil {
		k.client.Close()
	}
	if k.store != nil {
		k.store.Close()
	}

	k.setState(StateDisconnected)
	logger.Infof("NLink kernel stopped")
	return nil
}

// ─── TUN 数据包处理循环 ─────────────────────────────────────

// packetReadLoop 从 TUN 读取数据包并路由转发
func (k *Kernel) packetReadLoop() {
	buf := make([]byte, 1500)

	for {
		select {
		case <-k.stopCh:
			return
		default:
		}

		n, err := k.tunMgr.Read(buf)
		if err != nil {
			if err == io.EOF {
				return
			}
			select {
			case <-k.stopCh:
				return
			default:
				logger.Errorf("TUN read error: %v", err)
				time.Sleep(100 * time.Millisecond)
				continue
			}
		}

		if n < 20 {
			continue
		}

		packet := make([]byte, n)
		copy(packet, buf[:n])

		// 解析 IPv4 数据包
		srcIP, dstIP, _, _ := tun.ParseIPv4Packet(packet)
		if srcIP == nil || dstIP == nil {
			continue
		}

		// 检查是否是虚拟子网内的流量
		if !utils.IsValidVirtualIP(dstIP.String()) {
			// 不是虚拟网段流量，可能是真实网络，忽略
			continue
		}

		// 查找目标设备
		targetDev, ok := k.deviceMgr.GetDeviceByIP(dstIP.String())
		if !ok {
			logger.Debugf("Unknown destination: %s, dropping packet", dstIP)
			continue
		}

		// 流量调度：决定路由方式
		routeType := k.scheduler.GetRouteType(dstIP.String())
		switch routeType {
		case traffic.RouteLAN:
			// 局域网直连
			if err := k.scheduler.Send(dstIP, packet); err != nil {
				logger.Debugf("LAN send failed: %v", err)
			}
		case traffic.RouteP2P:
			// P2P 直连
			session, ok := k.p2pEngine.GetSession(targetDev.DeviceID)
			if ok && session.IsAlive() {
				encrypted, err := k.encryptForPeer(targetDev.DeviceID, packet)
				if err != nil {
					logger.Debugf("Encrypt failed: %v", err)
					continue
				}
				session.Send(encrypted)
			}
		default:
			// 中转或未知 → 尝试通过信令服务器转发
			logger.Debugf("No direct route to %s, relay not yet implemented", dstIP)
		}
	}
}

// ─── 加密辅助 ────────────────────────────────────────────────

// encryptForPeer 使用对端的加密会话加密数据
func (k *Kernel) encryptForPeer(deviceID string, data []byte) ([]byte, error) {
	k.mu.RLock()
	session, ok := k.cryptoSessions[deviceID]
	k.mu.RUnlock()
	if !ok {
		// 无加密会话，明文发送（降级）
		return data, nil
	}
	return session.Encrypt(data)
}

// decryptFromPeer 使用对端的加密会话解密数据
func (k *Kernel) decryptFromPeer(deviceID string, data []byte) ([]byte, error) {
	k.mu.RLock()
	session, ok := k.cryptoSessions[deviceID]
	k.mu.RUnlock()
	if !ok {
		return data, nil
	}
	return session.Decrypt(data)
}

// setState 设置连接状态（内部使用，需持锁或在锁外调用）
func (k *Kernel) setState(state ConnState) {
	k.mu.Lock()
	old := k.state
	k.state = state
	k.mu.Unlock()

	if old != state {
		logger.Infof("Connection state: %s -> %s", old, state)
		if k.eventBus != nil {
			k.eventBus.Publish(event.EventConnStateChange, &event.ConnStateChangeData{
				OldState: int(old),
				NewState: int(state),
			})
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

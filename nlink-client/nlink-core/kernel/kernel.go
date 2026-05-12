package kernel

import (
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/nlink/core/config"
	"github.com/nlink/core/connection"
	"github.com/nlink/core/crypto"
	"github.com/nlink/core/device"
	"github.com/nlink/core/event"
	httpclient "github.com/nlink/core/http"
	"github.com/nlink/core/logger"
	"github.com/nlink/core/nat"
	"github.com/nlink/core/p2p"
	"github.com/nlink/core/platform"
	"github.com/nlink/core/portforward"
	"github.com/nlink/core/storage"
	"github.com/nlink/core/storage/bbolt"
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
	httpURL    string // HTTP API 地址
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
	httpClient  *httpclient.Client // HTTP API 客户端
	deviceMgr   *device.Manager
	deviceSync  *device.Sync
	tunMgr      *tun.Manager
	natDetector *nat.Detector
	p2pEngine   *p2p.Engine
	p2pPool     *p2p.Pool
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

// SetHttpURL 设置 HTTP API 地址
func (k *Kernel) SetHttpURL(url string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.httpURL = url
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
		return fmt.Errorf("内核已在运行")
	}
	k.running = true
	k.stopCh = make(chan struct{})
	k.mu.Unlock()

	logger.Infof("NLink 内核启动中...")

	// ── 1. 加载配置 ──────────────────────────────────────────
	k.setState(StateConnecting)

	cfg, err := config.Load()
	if err != nil {
		k.running = false
		return fmt.Errorf("加载配置失败: %w", err)
	}
	k.cfg = cfg

	// 命令行参数优先于配置文件
	if k.serverURL == "" {
		k.serverURL = cfg.Server.QuicURL
	}
	if k.httpURL == "" {
		k.httpURL = cfg.Server.HttpURL
	}
	if k.token == "" {
		k.token = cfg.Auth.Token
	}
	if k.token == "" {
		k.running = false
		return fmt.Errorf("Token 不能为空: 请使用 --token 参数或配置文件")
	}

	// ── 2. 初始化存储 ────────────────────────────────────────
	store, err := bbolt.New("data")
	if err != nil {
		logger.Warnf("存储初始化失败（非致命）: %v", err)
	} else {
		k.store = store
	}

	// ── 3. 设备唯一标识 ────────────────────────────────────
	var deviceKey string
	if k.deviceIdentity != nil {
		deviceKey, err = k.deviceIdentity.GetDeviceKey()
		if err != nil {
			k.running = false
			return fmt.Errorf("获取设备标识失败: %w", err)
		}
	} else {
		k.running = false
		return fmt.Errorf("设备标识未设置，请在调用 Start() 前调用 SetDeviceIdentity()")
	}
	logger.Infof("设备标识: %s", deviceKey)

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
		logger.Warnf("获取本地IP失败: %v", err)
		lanIP = "0.0.0.0"
	}
	logger.Infof("局域网IP: %s", lanIP)

	// ── 7. P2P 引擎 ──────────────────────────────────────────
	punchTimeout := time.Duration(cfg.P2P.PunchTimeout) * time.Second
	k.puncher = p2p.NewHolePuncher(punchTimeout)
	k.p2pEngine = p2p.NewEngine()

	// ── 7.5 共享连接池 ──────────────────────────────────────
	k.p2pPool = p2p.NewPool(k.p2pEngine)
	k.p2pPool.StartIdleCleanup()

	// ── 8. 连接信令服务器 ────────────────────────────────────
	k.client = connection.NewQUICClient(k.serverURL, k.token, deviceKey, cfg.Client.DeviceAlias, lanIP, k.osType)
	k.registerHandlers()

	// 设置重连回调：清理旧会话 + 重新注册
	k.client.SetOnReconnect(func() {
		logger.Infof("已重连，正在清理过期会话...")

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
			logger.Infof("重新认证成功，设备ID=%s, VIP=%s", k.client.DeviceID(), vip)
		}
	})

	if err := k.client.Connect(); err != nil {
		logger.Warnf("信令服务器连接失败: %v (将自动重试)", err)
	} else {
		logger.Infof("已连接信令服务器: %s", k.serverURL)

		// NAT 探测
		go func() {
			natType, publicIP, publicPort, err := k.natDetector.DetectWithResult()
			if err != nil {
				logger.Warnf("NAT 探测失败: %v", err)
			} else {
				logger.Infof("NAT 类型: %s, 公网地址: %s:%d", natType, publicIP, publicPort)
			}
		}()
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
		logger.Infof("设备已通过认证注册: id=%s, vip=%s", k.client.DeviceID(), virtualIP)
	} else if cfg.Network.VirtualIP != "" {
		// 配置文件已指定虚拟IP，直接使用
		k.deviceMgr.SetCurrentDevice(&device.DeviceInfo{
			DeviceName: cfg.Client.DeviceAlias,
			VirtualIP:  cfg.Network.VirtualIP,
			Status:     "online",
		})
		logger.Infof("使用配置的虚拟IP: %s", cfg.Network.VirtualIP)
	} else {
		logger.Infof("认证未返回设备ID，等待服务端分配虚拟IP")
	}

	if cfg.Client.DeviceAlias != "" && k.client.DeviceID() == "" {
		k.deviceMgr.SetCurrentDevice(&device.DeviceInfo{
			DeviceName: cfg.Client.DeviceAlias,
			Status:     "online",
		})
	}

	// ── 9.5 HTTP 客户端初始化 ────────────────────────────────
	if k.client.DeviceID() != "" {
		httpBaseURL := k.httpURL
		if httpBaseURL == "" {
			httpBaseURL = k.quicToHTTPURL(k.serverURL)
		}
		k.httpClient = httpclient.NewClient(httpBaseURL, k.token)
	}

	// ── 10. 虚拟网卡 ────────────────────────────────────────
	tunIP := net.ParseIP(cfg.Network.VirtualIP)
	if tunIP == nil {
		// 等待服务端分配（最多 5 秒）
		logger.Infof("等待虚拟IP分配...")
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
			logger.Warnf("无可用虚拟IP，TUN 未启动")
		}
	}

	if tunIP != nil {
		k.tunMgr = tun.NewManager(k.tunDevice, k.tunRoute)
		if err := k.tunMgr.Start(tunIP); err != nil {
			logger.Warnf("TUN 启动失败: %v", err)
		} else {
			logger.Infof("TUN 设备已启动: %s / %s", k.tunMgr.Name(), tunIP)
		}
	}

	// ── 11. 流量调度器 ───────────────────────────────────────
	k.scheduler = traffic.NewScheduler()

	// ── 12. 端口转发 ────────────────────────────────────────
	k.portFwdMgr = portforward.NewManager(k.p2pPool)
	k.portFwdMux = portforward.NewMultiplexer()

	// ── 12.5 全量数据拉取 ───────────────────────────────────
	// 必须在 portFwdMgr 初始化之后启动，避免空指针
	if k.httpClient != nil {
		go k.fetchFullData()
	}

	// ── 13. 数据包处理循环 ───────────────────────────────────
	if k.tunMgr != nil && k.tunMgr.IsRunning() {
		go k.packetReadLoop()
	}

	logger.Infof("NLink 内核已启动")
	logger.Infof("  服务器:     %s", k.serverURL)
	logger.Infof("  Token:      %s...%s", k.token[:min(10, len(k.token))], k.token[max(0, len(k.token)-5):])
	if tunIP != nil {
		logger.Infof("  虚拟IP:    %s", tunIP)
	}

	return nil
}

// Stop 停止内核
func (k *Kernel) Stop() error {
	k.mu.Lock()
	if !k.running {
		k.mu.Unlock()
		return fmt.Errorf("内核未运行")
	}
	k.running = false
	k.mu.Unlock()

	logger.Infof("NLink 内核停止中...")
	close(k.stopCh)

	// 按依赖顺序逆序清理
	if k.portFwdMgr != nil {
		k.portFwdMgr.StopAllListeners()
		k.portFwdMux.CloseAll()
	}
	if k.p2pPool != nil {
		k.p2pPool.Stop()
	}
	if k.p2pEngine != nil {
		k.p2pEngine.Stop()
	}
	if k.tunMgr != nil {
		if err := k.tunMgr.Stop(); err != nil {
			logger.Warnf("TUN 停止错误: %v", err)
		}
	}
	if k.client != nil {
		k.client.Close()
	}
	if k.store != nil {
		k.store.Close()
	}

	k.setState(StateDisconnected)
	logger.Infof("NLink 内核已停止")
	return nil
}

// ─── 全量数据拉取 ───────────────────────────────────────────

// quicToHTTPURL 将 quic://host:port 转换为 http://host:port
func (k *Kernel) quicToHTTPURL(rawURL string) string {
	if strings.HasPrefix(rawURL, "quic://") {
		return "http://" + strings.TrimPrefix(rawURL, "quic://")
	}
	if strings.HasPrefix(rawURL, "https://") {
		return "http://" + strings.TrimPrefix(rawURL, "https://")
	}
	return rawURL
}

// fetchFullData 设备上线后拉取全量数据
func (k *Kernel) fetchFullData() {
	logger.Infof("正在拉取全量数据...")

	// 拉取设备列表
	devices, err := k.httpClient.FetchDevices()
	if err != nil {
		logger.Errorf("拉取设备列表失败: %v", err)
	} else {
		for _, d := range devices.Devices {
			info := &device.DeviceInfo{
				DeviceCode: d.DeviceCode,
				DeviceName: d.DeviceName,
				VirtualIP:  d.VirtualIP,
				LanIP:      d.LanIP,
				PublicIP:   d.PublicIP,
				NATType:    d.NatType,
				Status:     d.Status,
			}
			k.deviceMgr.UpdateDevice(info)
		}
		logger.Infof("设备列表已同步: %d 台", len(devices.Devices))
	}

	// 拉取端口转发规则
	rules, err := k.httpClient.FetchRules()
	if err != nil {
		logger.Errorf("拉取端口转发规则失败: %v", err)
	} else {
		for _, r := range rules.Rules {
			rule := &portforward.ForwardRule{
				RuleCode:         r.RuleCode,
				SourceDeviceCode: r.SourceDeviceCode,
				TargetDeviceCode: r.TargetDeviceCode,
				Protocol:         r.Protocol,
				LocalPort:        r.LocalPort,
				TargetPort:       r.TargetPort,
				Enabled:          r.Status == "active",
			}
			if rule.Enabled && k.portFwdMgr != nil {
				k.portFwdMgr.AddRule(rule)
			}
		}
		logger.Infof("端口转发规则已同步: %d 条", len(rules.Rules))
	}

	// 为当前设备是源设备的启用规则启动本地监听器
	if k.portFwdMgr != nil {
		for _, r := range k.portFwdMgr.GetRules() {
			if r.Enabled && r.SourceDeviceCode == k.deviceCode {
				if err := k.portFwdMgr.StartListener(r.RuleCode, k.portFwdMux); err != nil {
					logger.Errorf("启动规则 %s 的监听器失败: %v", r.RuleCode, err)
				}
			}
		}
	}

	// 拉取组网设备列表
	meshDevices, err := k.httpClient.FetchMeshDevices()
	if err != nil {
		logger.Errorf("拉取组网设备列表失败: %v", err)
	} else {
		// 存储组网设备列表到设备管理器
		for _, d := range meshDevices.Devices {
			info := &device.DeviceInfo{
				DeviceCode: d.DeviceCode,
				DeviceName: d.DeviceName,
				VirtualIP:  d.VirtualIP,
				LanIP:      d.LanIP,
				Status:     d.Status,
			}
			k.deviceMgr.UpdateDevice(info)
		}
		logger.Infof("组网设备已同步: %d 台", len(meshDevices.Devices))
	}

	// 确定需要打洞的目标设备
	k.initiateConnections()
}

// initiateConnections 确定需要打洞的目标设备并建立连接
func (k *Kernel) initiateConnections() {
	// 收集需要打洞的目标设备（去重）
	targets := make(map[string]bool)

	// 从端口转发规则中提取目标设备
	if k.portFwdMgr != nil {
		for _, target := range k.portFwdMgr.GetUniqueTargets() {
			targets[target] = true
		}
	}

	// 从组网设备中提取
	for _, dev := range k.deviceMgr.GetAllDevices() {
		if dev.VirtualIP != "" && dev.DeviceCode != k.deviceCode {
			targets[dev.DeviceCode] = true
		}
	}

	logger.Infof("需要建立 %d 个目标连接", len(targets))

	// 对每个目标设备建立连接
	for targetCode := range targets {
		if targetCode == k.deviceCode {
			continue // 跳过自己
		}

		// 检查共享P2P连接池是否已有连接
		if session, ok := k.p2pEngine.GetSession(targetCode); ok && session.Established {
			logger.Infof("已连接到 %s，跳过", targetCode)
			continue
		}

		// TODO: 检查同网段 → LAN直连
		// TODO: P2P打洞
		// TODO: 中转降级

		logger.Infof("连接到 %s: P2P 尚未实现", targetCode)
	}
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
				logger.Errorf("TUN 读取错误: %v", err)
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
			logger.Debugf("未知目标地址: %s，丢弃数据包", dstIP)
			continue
		}

		// 流量调度：决定路由方式
		routeType := k.scheduler.GetRouteType(dstIP.String())
		switch routeType {
		case traffic.RouteLAN:
			// 局域网直连
			if err := k.scheduler.Send(dstIP, packet); err != nil {
				logger.Debugf("局域网发送失败: %v", err)
			}
		case traffic.RouteP2P:
			// P2P 直连
			session, ok := k.p2pEngine.GetSession(targetDev.DeviceID)
			if ok && session.IsAlive() {
				encrypted, err := k.encryptForPeer(targetDev.DeviceID, packet)
				if err != nil {
					logger.Debugf("加密失败: %v", err)
					continue
				}
				session.Send(encrypted)
			}
		default:
			// 中转或未知 → 尝试通过信令服务器转发
			logger.Debugf("无到 %s 的直连路由，中转尚未实现", dstIP)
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
		logger.Infof("连接状态: %s -> %s", old, state)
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

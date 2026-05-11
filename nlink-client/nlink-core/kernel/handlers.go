package kernel

import (
	"fmt"
	"net"

	"github.com/nlink/core/crypto"
	"github.com/nlink/core/device"
	"github.com/nlink/core/event"
	"github.com/nlink/core/logger"
	"github.com/nlink/core/nat"
	"github.com/nlink/core/p2p"
	"github.com/nlink/core/portforward"
	"github.com/nlink/core/protocol"
	"github.com/nlink/core/tun"
)

// registerHandlers 注册所有消息处理器
func (k *Kernel) registerHandlers() {
	k.client.RegisterHandler(protocol.MsgTypeVirtualIPAssigned, k.handleVirtualIPAssigned)
	k.client.RegisterHandler(protocol.MsgTypeHeartbeatResp, k.handleHeartbeatResp)
	k.client.RegisterHandler(protocol.MsgTypeDeviceList, k.handleDeviceList)
	k.client.RegisterHandler(protocol.MsgTypeDeviceOnline, k.handleDeviceOnline)
	k.client.RegisterHandler(protocol.MsgTypeDeviceOffline, k.handleDeviceOffline)
	k.client.RegisterHandler(protocol.MsgTypeP2PRequest, k.handleP2PRequest)
	k.client.RegisterHandler(protocol.MsgTypeP2PResponse, k.handleP2PResponse)
	k.client.RegisterHandler(protocol.MsgTypeP2PPunch, k.handleP2PPunch)
	k.client.RegisterHandler(protocol.MsgTypeP2PResult, k.handleP2PResult)
	k.client.RegisterHandler(protocol.MsgTypePortFwdSync, k.handlePortForwardSync)
	k.client.RegisterHandler(protocol.MsgTypePortFwdPunch, k.handlePortForwardPunch)
}

// ─── 虚拟IP分配 ────────────────────────────────────────────

// handleVirtualIPAssigned 处理服务端推送的虚拟IP分配消息
func (k *Kernel) handleVirtualIPAssigned(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		logger.Errorf("Invalid virtual_ip_assigned payload")
		return
	}

	virtualIP, _ := payload["virtual_ip"].(string)
	if virtualIP == "" {
		logger.Errorf("virtual_ip_assigned missing virtual_ip")
		return
	}

	logger.Infof("Virtual IP assigned: %s", virtualIP)

	// 更新设备管理器中当前设备的 VirtualIP
	if cur := k.deviceMgr.GetCurrentDevice(); cur != nil {
		cur.VirtualIP = virtualIP
		k.deviceMgr.SetCurrentDevice(cur)
		k.deviceMgr.UpdateDevice(cur)
	} else {
		info := &device.DeviceInfo{
			DeviceName: k.cfg.Client.DeviceAlias,
			VirtualIP:  virtualIP,
			Status:     "online",
		}
		k.deviceMgr.SetCurrentDevice(info)
	}

	// 启动 TUN 虚拟网卡（如果尚未启动）
	if k.tunMgr == nil || !k.tunMgr.IsRunning() {
		tunIP := net.ParseIP(virtualIP)
		if tunIP != nil {
			k.tunMgr = tun.NewManager(k.tunDevice, k.tunRoute)
			if err := k.tunMgr.Start(tunIP); err != nil {
				logger.Warnf("TUN start failed: %v", err)
			} else {
				logger.Infof("TUN device started: %s / %s", k.tunMgr.Name(), tunIP)
				// 启动数据包读取循环
				go k.packetReadLoop()
			}
		}
	}

	k.setState(StateOnline)
}

// ─── 心跳 ────────────────────────────────────────────────────

// handleHeartbeatResp 处理心跳响应
func (k *Kernel) handleHeartbeatResp(msg *protocol.Message) {
	if k.client != nil {
		k.client.OnHeartbeatResp()
	}
	k.setState(StateOnline)
}

// ─── 设备同步 ────────────────────────────────────────────────

// handleDeviceList 处理设备列表（全量同步）
func (k *Kernel) handleDeviceList(msg *protocol.Message) {
	k.deviceSync.HandleDeviceList(msg)
	logger.Infof("Device list synced: %d total, %d online",
		k.deviceMgr.Count(), k.deviceMgr.OnlineCount())
}

// handleDeviceOnline 处理设备上线通知
func (k *Kernel) handleDeviceOnline(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	info := &device.DeviceInfo{
		DeviceCode: getString(payload, "device_code"), // [新增]
		DeviceID:   getString(payload, "device_id"),
		DeviceName: getString(payload, "device_name"),
		VirtualIP:  getString(payload, "virtual_ip"),
		Status:     "online",
		NATType:    getString(payload, "nat_type"),
		PublicIP:   getString(payload, "public_ip"),
		PublicPort: getInt(payload, "public_port"),
		LanIP:      getString(payload, "lan_ip"), // [新增]
	}

	k.deviceMgr.UpdateDevice(info)
	k.eventBus.Publish(event.EventDeviceOnline, &event.DeviceOnlineData{
		DeviceID:   info.DeviceID,
		DeviceName: info.DeviceName,
		VirtualIP:  info.VirtualIP,
		LanIP:      info.LanIP,
	})

	logger.Infof("Device online: %s (%s) name=%s lan=%s", info.DeviceID, info.VirtualIP, info.DeviceName, info.LanIP)
}

// handleDeviceOffline 处理设备下线通知
func (k *Kernel) handleDeviceOffline(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	deviceID := getString(payload, "device_id")
	if deviceID == "" {
		return
	}

	k.deviceMgr.SetDeviceOffline(deviceID)

	// 清理 P2P 会话
	k.p2pEngine.CloseSession(deviceID)

	// 清理加密会话
	k.mu.Lock()
	delete(k.cryptoSessions, deviceID)
	k.mu.Unlock()

	k.eventBus.Publish(event.EventDeviceOffline, deviceID)
	logger.Infof("Device offline: %s", deviceID)
}

// ─── P2P 打洞 ────────────────────────────────────────────────

// handleP2PRequest 处理 P2P 打洞请求（对端想要与我们建立 P2P）
func (k *Kernel) handleP2PRequest(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	requesterID := getString(payload, "target_device_id")
	if requesterID == "" {
		return
	}

	// 获取本机 NAT 信息，回复给对方
	natType, _ := k.natDetector.Detect()
	publicIP, _ := nat.GetLocalIP()

	resp := protocol.NewMessage(protocol.MsgTypeP2PResponse, k.deviceID, &protocol.P2PResponsePayload{
		TargetDeviceID: requesterID,
		PublicIP:       publicIP,
		PublicPort:     0, // 由服务端分配
		NATType:        natType.String(),
	})

	if err := k.client.Send(resp); err != nil {
		logger.Errorf("Send P2P response failed: %v", err)
	} else {
		logger.Infof("P2P request from %s, responded with NAT info", requesterID)
	}
}

// handleP2PResponse 处理 P2P 打洞响应（收到对端的公网信息，开始打洞）
func (k *Kernel) handleP2PResponse(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	targetID := getString(payload, "target_device_id")
	publicIP := getString(payload, "public_ip")
	publicPort := getInt(payload, "public_port")
	natTypeStr := getString(payload, "nat_type")

	if targetID == "" || publicIP == "" {
		logger.Warnf("P2P response missing fields")
		return
	}

	logger.Infof("P2P response from %s: %s:%d (NAT: %s)", targetID, publicIP, publicPort, natTypeStr)

	// 根据 NAT 类型选择打洞策略
	natType := parseNATType(natTypeStr)
	strategy := nat.GetStrategy(natType)

	remoteIP := net.ParseIP(publicIP)
	if remoteIP == nil {
		logger.Errorf("Invalid remote IP: %s", publicIP)
		return
	}

	// 异步执行打洞
	go func() {
		result, err := k.puncher.Execute(targetID, remoteIP, publicPort, strategy.UseUDP, strategy.UseTCP)
		if err != nil {
			logger.Warnf("P2P punch to %s failed: %v", targetID, err)
			k.eventBus.Publish(event.EventP2PFailed, targetID)
			return
		}

		// 创建 P2P 会话
		session := p2p.NewSession(targetID)
		session.Conn = result.Conn
		session.ConnType = result.ConnType
		session.Established = true
		session.RemoteIP = publicIP
		session.RemotePort = publicPort

		k.p2pEngine.SetSession(targetID, session)

		// 初始化加密会话（ECDH）
		k.initCryptoSession(targetID)

		k.eventBus.Publish(event.EventP2PSuccess, targetID)
		logger.Infof("P2P established with %s via %s", targetID, result.ConnType)
	}()
}

// handleP2PPunch 处理打洞包（对端发来的打洞穿透包）
func (k *Kernel) handleP2PPunch(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	sourceID := getString(payload, "target_device_id")
	sequence := getInt(payload, "sequence")
	logger.Debugf("P2P punch packet from %s (seq=%d)", sourceID, sequence)

	// 回复打洞结果
	resultMsg := protocol.NewMessage(protocol.MsgTypeP2PResult, k.deviceID, &protocol.P2PResultPayload{
		TargetDeviceID: sourceID,
		Success:        true,
		ConnType:       "udp",
	})
	k.client.Send(resultMsg)
}

// handleP2PResult 处理打洞结果
func (k *Kernel) handleP2PResult(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	targetID := getString(payload, "target_device_id")
	success, _ := payload["success"].(bool)

	if success {
		logger.Infof("P2P result: connection to %s succeeded", targetID)
	} else {
		logger.Warnf("P2P result: connection to %s failed", targetID)
		k.eventBus.Publish(event.EventP2PFailed, targetID)
	}
}

// ─── 端口转发 ────────────────────────────────────────────────

// handlePortForwardSync 处理端口转发规则同步
func (k *Kernel) handlePortForwardSync(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	rulesRaw, ok := payload["rules"].([]interface{})
	if !ok {
		return
	}

	for _, r := range rulesRaw {
		ruleMap, ok := r.(map[string]interface{})
		if !ok {
			continue
		}

		rule := &portforward.ForwardRule{
			RuleCode:         getString(ruleMap, "rule_code"),
			SourceDeviceCode: getString(ruleMap, "source_device_code"),
			TargetDeviceCode: getString(ruleMap, "target_device_code"),
			Protocol:         getString(ruleMap, "protocol"),
			LocalPort:        getInt(ruleMap, "local_port"),
			TargetPort:       getInt(ruleMap, "target_port"),
			Enabled:          getString(ruleMap, "status") == "active",
		}

		if rule.RuleCode != "" {
			if rule.Enabled {
				k.portFwdMgr.AddRule(rule)
			} else {
				k.portFwdMgr.RemoveRule(rule.RuleCode)
			}
		}
	}

	logger.Infof("Port forward rules synced: %d rules", k.portFwdMgr.RuleCount())
}

// handlePortForwardPunch 处理端口转发打洞请求
func (k *Kernel) handlePortForwardPunch(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	sourceCode := getString(payload, "source_device_code")
	targetPort := getInt(payload, "target_port")

	logger.Infof("Port forward punch from %s (target port: %d)", sourceCode, targetPort)

	// 获取或创建到对端的隧道
	tunnel := k.portFwdMux.GetOrCreate(sourceCode)
	if !tunnel.IsActive() {
		// 触发 P2P 连接
		targetDev, ok := k.deviceMgr.GetDevice(sourceCode)
		if !ok {
			logger.Warnf("Unknown device for port forward: %s", sourceCode)
			return
		}

		// 请求 P2P 打洞
		p2pReq := protocol.NewMessage(protocol.MsgTypeP2PRequest, k.deviceID, &protocol.P2PRequestPayload{
			TargetDeviceID: sourceCode,
		})
		k.client.Send(p2pReq)
		logger.Infof("Initiating P2P for port forward with %s (%s)", sourceCode, targetDev.VirtualIP)
	}
}

// ─── 主动发起 P2P ───────────────────────────────────────────

// ConnectToDevice 主动与指定设备建立 P2P 连接
func (k *Kernel) ConnectToDevice(targetDeviceID string) error {
	if !k.IsRunning() {
		return fmt.Errorf("kernel not running")
	}

	targetDev, ok := k.deviceMgr.GetDevice(targetDeviceID)
	if !ok {
		return fmt.Errorf("device not found: %s", targetDeviceID)
	}

	// 检查是否已有 P2P 会话
	if session, ok := k.p2pEngine.GetSession(targetDeviceID); ok && session.IsAlive() {
		logger.Infof("Already connected to %s", targetDeviceID)
		return nil
	}

	// 向信令服务器发送 P2P 请求
	p2pReq := protocol.NewMessage(protocol.MsgTypeP2PRequest, k.deviceID, &protocol.P2PRequestPayload{
		TargetDeviceID: targetDeviceID,
	})

	if err := k.client.Send(p2pReq); err != nil {
		return fmt.Errorf("send P2P request failed: %w", err)
	}

	logger.Infof("P2P connection request sent to %s (%s)", targetDeviceID, targetDev.VirtualIP)
	return nil
}

// ─── 加密会话初始化 ──────────────────────────────────────────

// initCryptoSession 通过 ECDH 与对端建立加密会话
func (k *Kernel) initCryptoSession(remoteDeviceID string) {
	// 注意：完整的 ECDH 密钥交换需要通过信令服务器交换公钥
	// 此处为简化版本，使用设备密钥派生共享密钥
	// 生产环境应通过 P2P 通道或信令服务器完成 X25519 密钥交换

	k.mu.Lock()
	defer k.mu.Unlock()

	if _, exists := k.cryptoSessions[remoteDeviceID]; exists {
		return
	}

	// 暂时使用设备 ID 作为密钥派生材料
	// 实际应使用 X25519 ECDH 计算共享密钥
	kex, err := crypto.NewKeyExchange()
	if err != nil {
		logger.Warnf("Create key exchange failed: %v", err)
		return
	}

	// TODO: 通过信令服务器交换公钥，计算真正的 ECDH 共享密钥
	// sharedSecret, err := kex.ComputeSharedSecret(remotePublicKey)

	// 临时：使用固定材料派生会话密钥
	sharedSecret := kex.PublicKeyBytes()

	session, err := crypto.NewSession(sharedSecret)
	if err != nil {
		logger.Warnf("Create crypto session failed: %v", err)
		return
	}

	k.cryptoSessions[remoteDeviceID] = session
	logger.Infof("Crypto session initialized with %s", remoteDeviceID)
}

// ─── 辅助函数 ────────────────────────────────────────────────

func getString(m map[string]interface{}, key string) string {
	v, _ := m[key].(string)
	return v
}

func getInt(m map[string]interface{}, key string) int {
	v, _ := m[key].(float64)
	return int(v)
}

func parseNATType(s string) nat.NATType {
	switch s {
	case "None":
		return nat.NATNone
	case "Cone":
		return nat.NATCone
	case "PortRestricted":
		return nat.NATPortRestricted
	case "Symmetric":
		return nat.NATSymmetric
	default:
		return nat.NATUnknown
	}
}

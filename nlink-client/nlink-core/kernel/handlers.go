package kernel

import (
	"fmt"
	"net"

	"github.com/nlink/core/crypto"
	"github.com/nlink/core/device"
	"github.com/nlink/core/event"
	"github.com/nlink/core/logger"
	"github.com/nlink/core/nat"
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
	k.client.RegisterHandler(protocol.MsgTypeMeshDeviceJoined, k.handleMeshDeviceJoined)
	k.client.RegisterHandler(protocol.MsgTypeMeshDeviceLeft, k.handleMeshDeviceLeft)
	k.client.RegisterHandler(protocol.MsgTypePortForwardRuleAdded, k.handlePortForwardRuleAdded)
	k.client.RegisterHandler(protocol.MsgTypePortForwardRuleDeleted, k.handlePortForwardRuleDeleted)
}

// ─── 虚拟IP分配 ────────────────────────────────────────────

// handleVirtualIPAssigned 处理服务端推送的虚拟IP分配消息
func (k *Kernel) handleVirtualIPAssigned(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		logger.Errorf("无效的虚拟IP分配消息体")
		return
	}

	virtualIP, _ := payload["virtual_ip"].(string)
	if virtualIP == "" {
		logger.Errorf("虚拟IP分配消息缺少 virtual_ip 字段")
		return
	}

	logger.Infof("虚拟IP已分配: %s", virtualIP)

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
				logger.Warnf("TUN 启动失败: %v", err)
			} else {
				logger.Infof("TUN 设备已启动: %s / %s", k.tunMgr.Name(), tunIP)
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
	logger.Infof("设备列表已同步: 共 %d 台，在线 %d 台",
		k.deviceMgr.Count(), k.deviceMgr.OnlineCount())
}

// handleDeviceOnline 处理设备上线通知
func (k *Kernel) handleDeviceOnline(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	info := &device.DeviceInfo{
		DeviceCode: getString(payload, "device_code"),
		DeviceID:   getString(payload, "device_id"),
		DeviceName: getString(payload, "device_name"),
		VirtualIP:  getString(payload, "virtual_ip"),
		Status:     "online",
		NATType:    getString(payload, "nat_type"),
		PublicIP:   getString(payload, "public_ip"),
		PublicPort: getInt(payload, "public_port"),
		LanIP:      getString(payload, "lan_ip"),
	}

	k.deviceMgr.UpdateDevice(info)
	k.eventBus.Publish(event.EventDeviceOnline, &event.DeviceOnlineData{
		DeviceID:   info.DeviceID,
		DeviceName: info.DeviceName,
		VirtualIP:  info.VirtualIP,
		LanIP:      info.LanIP,
	})

	logger.Infof("设备上线: %s (%s) 名称=%s 局域网=%s", info.DeviceID, info.VirtualIP, info.DeviceName, info.LanIP)

	// 通知连接池设备上线
	if k.p2pPool != nil {
		remoteIP := net.ParseIP(info.PublicIP)
		remotePort := info.PublicPort
		k.p2pPool.OnDeviceOnline(info.DeviceCode, 0, remoteIP, remotePort)
	}
}

// handleDeviceOffline 处理设备下线通知
func (k *Kernel) handleDeviceOffline(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	deviceID := getString(payload, "device_id")
	deviceCode := getString(payload, "device_code")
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

	// 通知连接池设备下线
	if k.p2pPool != nil && deviceCode != "" {
		k.p2pPool.OnDeviceOffline(deviceCode)
	}

	k.eventBus.Publish(event.EventDeviceOffline, deviceID)
	logger.Infof("设备离线: %s", deviceID)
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

	natType, publicIP, publicPort, err := k.natDetector.DetectWithResult()
	if err != nil {
		logger.Warnf("NAT 探测失败: %v", err)
		publicIP = "0.0.0.0"
		publicPort = 0
	}

	resp := protocol.NewMessage(protocol.MsgTypeP2PResponse, k.deviceID, &protocol.P2PResponsePayload{
		TargetDeviceID: requesterID,
		PublicIP:       publicIP,
		PublicPort:     publicPort,
		NATType:        natType.String(),
	})
	if err := k.client.Send(resp); err != nil {
		logger.Errorf("发送 P2P 响应失败: %v", err)
	} else {
		logger.Infof("收到来自 %s 的 P2P 请求，已回复 NAT 信息", requesterID)
	}
}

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
		logger.Warnf("P2P 响应缺少必要字段")
		return
	}
	logger.Infof("收到 %s 的 P2P 响应: %s:%d (NAT: %s)", targetID, publicIP, publicPort, natTypeStr)

	remoteIP := net.ParseIP(publicIP)
	if remoteIP == nil {
		logger.Errorf("无效的远程IP: %s", publicIP)
		return
	}

	go func() {
		session, err := k.p2pEngine.Punch(targetID, remoteIP, publicPort)
		if err != nil {
			logger.Warnf("向 %s 的 P2P 打洞失败: %v", targetID, err)
			k.eventBus.Publish(event.EventP2PFailed, targetID)
			return
		}
		k.initCryptoSession(targetID)
		k.eventBus.Publish(event.EventP2PSuccess, targetID)
		logger.Infof("已与 %s 建立 P2P 连接，方式: %s", targetID, session.ConnType)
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
	logger.Debugf("收到 %s 的打洞包 (seq=%d)", sourceID, sequence)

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
		logger.Infof("P2P 结果: 与 %s 的连接成功", targetID)
	} else {
		logger.Warnf("P2P 结果: 与 %s 的连接失败", targetID)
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
				// 停止该规则的监听器后再移除
				k.portFwdMgr.StopListener(rule.RuleCode)
				k.portFwdMgr.RemoveRule(rule.RuleCode)
			}
		}
	}

	logger.Infof("端口转发规则已同步: %d 条", k.portFwdMgr.RuleCount())

	// 为当前设备是源设备的启用规则启动本地监听器
	for _, r := range k.portFwdMgr.GetRules() {
		if r.Enabled && r.SourceDeviceCode == k.deviceCode {
			if err := k.portFwdMgr.StartListener(r.RuleCode, k.portFwdMux); err != nil {
				logger.Errorf("启动规则 %s 的监听器失败: %v", r.RuleCode, err)
			}
		}
	}
}

// handlePortForwardPunch 处理端口转发打洞请求
func (k *Kernel) handlePortForwardPunch(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	sourceCode := getString(payload, "source_device_code")
	targetPort := getInt(payload, "target_port")

	logger.Infof("收到来自 %s 的端口转发打洞请求 (目标端口: %d)", sourceCode, targetPort)

	// 获取或创建到对端的隧道
	tunnel := k.portFwdMux.GetOrCreate(sourceCode)
	if !tunnel.IsActive() {
		// 触发 P2P 连接
		targetDev, ok := k.deviceMgr.GetDevice(sourceCode)
		if !ok {
			logger.Warnf("端口转发的设备未知: %s", sourceCode)
			return
		}

		// 请求 P2P 打洞
		p2pReq := protocol.NewMessage(protocol.MsgTypeP2PRequest, k.deviceID, &protocol.P2PRequestPayload{
			TargetDeviceID: sourceCode,
		})
		k.client.Send(p2pReq)
		logger.Infof("为端口转发与 %s (%s) 发起 P2P 连接", sourceCode, targetDev.VirtualIP)
	}
}

// ─── 组网设备变化 ──────────────────────────────────────────

// handleMeshDeviceJoined 处理组网设备加入消息
func (k *Kernel) handleMeshDeviceJoined(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	deviceCode := getString(payload, "device_code")
	virtualIP := getString(payload, "virtual_ip")
	deviceName := getString(payload, "device_name")
	status := getString(payload, "status")

	logger.Infof("组网设备加入: %s (%s) VIP=%s", deviceCode, deviceName, virtualIP)

	// 更新设备列表
	info := &device.DeviceInfo{
		DeviceCode: deviceCode,
		DeviceName: deviceName,
		VirtualIP:  virtualIP,
		Status:     status,
	}
	k.deviceMgr.UpdateDevice(info)

	// 检查是否有端口转发规则涉及该设备
	rules := k.portFwdMgr.GetRulesByTarget(deviceCode)
	if len(rules) > 0 {
		logger.Infof("发现 %d 条涉及组网设备 %s 的端口转发规则", len(rules), deviceCode)
		// TODO: 触发连接建立
	}
}

// handleMeshDeviceLeft 处理组网设备移除消息
func (k *Kernel) handleMeshDeviceLeft(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	deviceCode := getString(payload, "device_code")
	logger.Infof("组网设备离开: %s", deviceCode)

	// 更新设备列表（移除虚拟IP）
	if dev, ok := k.deviceMgr.GetDeviceByCode(deviceCode); ok {
		dev.VirtualIP = ""
		k.deviceMgr.UpdateDevice(dev)
	}
}

// ─── 端口转发规则增量 ──────────────────────────────────────

// handlePortForwardRuleAdded 处理端口转发规则新增消息
func (k *Kernel) handlePortForwardRuleAdded(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	ruleCode := getString(payload, "rule_code")
	sourceDeviceCode := getString(payload, "source_device_code")
	targetDeviceCode := getString(payload, "target_device_code")
	protocolStr := getString(payload, "protocol")
	localPort := getInt(payload, "local_port")
	targetPort := getInt(payload, "target_port")
	status := getString(payload, "status")

	logger.Infof("端口转发规则已添加: %s (%s:%d -> %s:%d)",
		ruleCode, protocolStr, localPort, targetDeviceCode, targetPort)

	rule := &portforward.ForwardRule{
		RuleCode:         ruleCode,
		SourceDeviceCode: sourceDeviceCode,
		TargetDeviceCode: targetDeviceCode,
		Protocol:         protocolStr,
		LocalPort:        localPort,
		TargetPort:       targetPort,
		Enabled:          status == "active",
	}

	if rule.Enabled {
		k.portFwdMgr.AddRule(rule)

		// 如果当前设备是源设备，启动本地监听器
		if sourceDeviceCode == k.deviceCode {
			logger.Infof("当前设备是源设备，启动规则 %s 的监听器", ruleCode)

			if err := k.portFwdMgr.StartListener(ruleCode, k.portFwdMux); err != nil {
				logger.Errorf("启动规则 %s 的监听器失败: %v", ruleCode, err)
			}

			// 检查是否已有到目标设备的隧道
			if _, ok := k.portFwdMux.Get(targetDeviceCode); !ok {
				logger.Infof("需要建立到 %s 的隧道，规则 %s", targetDeviceCode, ruleCode)
				// TODO: 建立连接（LAN → P2P → 中转），Phase 4 实现
			}
		}
	}
}

// handlePortForwardRuleDeleted 处理端口转发规则删除消息
func (k *Kernel) handlePortForwardRuleDeleted(msg *protocol.Message) {
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}

	ruleCode := getString(payload, "rule_code")
	logger.Infof("端口转发规则已删除: %s", ruleCode)

	// 先查找规则以获取目标设备 Code（删除后就查不到了）
	var targetCode string
	for _, r := range k.portFwdMgr.GetRules() {
		if r.RuleCode == ruleCode {
			targetCode = r.TargetDeviceCode
			break
		}
	}

	// 停止本地监听器
	if err := k.portFwdMgr.StopListener(ruleCode); err != nil {
		logger.Errorf("停止规则 %s 的监听器失败: %v", ruleCode, err)
	}

	// 移除规则
	k.portFwdMgr.RemoveRule(ruleCode)

	// 检查目标设备是否还有其他规则，如果没有则关闭隧道
	if targetCode != "" {
		remainingRules := k.portFwdMgr.GetRulesByTarget(targetCode)
		if len(remainingRules) == 0 {
			k.portFwdMux.Remove(targetCode)
			logger.Infof("设备 %s 已无规则，隧道已移除", targetCode)
		}
	}
}

// ─── 主动发起 P2P ───────────────────────────────────────────

// ConnectToDevice 主动与指定设备建立 P2P 连接
func (k *Kernel) ConnectToDevice(targetDeviceID string) error {
	if !k.IsRunning() {
		return fmt.Errorf("内核未运行")
	}

	targetDev, ok := k.deviceMgr.GetDevice(targetDeviceID)
	if !ok {
		return fmt.Errorf("设备未找到: %s", targetDeviceID)
	}

	// 检查是否已有 P2P 会话
	if session, ok := k.p2pEngine.GetSession(targetDeviceID); ok && session.IsAlive() {
		logger.Infof("已连接到 %s，跳过", targetDeviceID)
		return nil
	}

	// 向信令服务器发送 P2P 请求
	p2pReq := protocol.NewMessage(protocol.MsgTypeP2PRequest, k.deviceID, &protocol.P2PRequestPayload{
		TargetDeviceID: targetDeviceID,
	})

	if err := k.client.Send(p2pReq); err != nil {
		return fmt.Errorf("发送 P2P 请求失败: %w", err)
	}

	logger.Infof("已向 %s (%s) 发送 P2P 连接请求", targetDeviceID, targetDev.VirtualIP)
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
		logger.Warnf("创建密钥交换失败: %v", err)
		return
	}

	// TODO: 通过信令服务器交换公钥，计算真正的 ECDH 共享密钥
	// sharedSecret, err := kex.ComputeSharedSecret(remotePublicKey)

	// 临时：使用固定材料派生会话密钥
	sharedSecret := kex.PublicKeyBytes()

	session, err := crypto.NewSession(sharedSecret)
	if err != nil {
		logger.Warnf("创建加密会话失败: %v", err)
		return
	}

	k.cryptoSessions[remoteDeviceID] = session
	logger.Infof("已与 %s 建立加密会话", remoteDeviceID)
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

package connection

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nlink/core/logger"
	"github.com/nlink/core/protocol"
	"github.com/quic-go/quic-go"
)

// QUICClient 基于 QUIC 的信令客户端
type QUICClient struct {
	serverURL   string
	token       string
	deviceKey   string
	deviceID    string
	deviceCode  string
	deviceName  string
	lanIP       string
	osType      int
	virtualIP   string
	onReconnect func() // 重连成功回调

	state    ConnState
	handlers map[string][]MessageHandler
	mu       sync.RWMutex
	stopCh   chan struct{}

	conn   quic.Connection
	stream quic.Stream

	writeMu sync.Mutex // 保护 stream 写操作

	heartbeatInterval time.Duration
	heartbeatTimeout  time.Duration
	lastHeartbeatResp time.Time
	heartbeatStopCh   chan struct{}

	reconnectInterval    time.Duration
	maxReconnectInterval time.Duration
}

// NewQUICClient 创建 QUIC 信令客户端
func NewQUICClient(serverURL, token, deviceKey, deviceName, lanIP string, osType int) *QUICClient {
	return &QUICClient{
		serverURL:            serverURL,
		token:                token,
		deviceKey:            deviceKey,
		deviceName:           deviceName,
		lanIP:                lanIP,
		osType:               osType,
		state:                StateInit,
		handlers:             make(map[string][]MessageHandler),
		stopCh:               make(chan struct{}),
		heartbeatInterval:    3 * time.Second,
		heartbeatTimeout:     9 * time.Second,
		reconnectInterval:    1 * time.Second,
		maxReconnectInterval: 30 * time.Second,
	}
}

// Connect 连接到 QUIC 信令服务器
func (c *QUICClient) Connect() error {
	c.mu.Lock()
	if c.state == StateConnected || c.state == StateOnline {
		c.mu.Unlock()
		return nil
	}
	c.state = StateConnecting
	c.mu.Unlock()

	// 解析 host:port
	hostPort, err := c.parseHostPort(c.serverURL)
	if err != nil {
		c.setState(StateDisconnected)
		return fmt.Errorf("invalid server URL: %w", err)
	}

	// TLS 配置（开发环境接受自签名证书）
	tlsCfg := &tls.Config{
		InsecureSkipVerify: true,
		NextProtos:         []string{"nlink"},
	}

	// QUIC 配置
	quicCfg := &quic.Config{
		MaxIdleTimeout:  60 * time.Second,
		KeepAlivePeriod: 30 * time.Second,
	}

	// 建立 QUIC 连接
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := quic.DialAddr(ctx, hostPort, tlsCfg, quicCfg)
	if err != nil {
		c.setState(StateDisconnected)
		return fmt.Errorf("QUIC dial failed: %w", err)
	}
	c.conn = conn

	// 打开信令流
	stream, err := conn.OpenStreamSync(context.Background())
	if err != nil {
		c.setState(StateDisconnected)
		conn.CloseWithError(0, "stream open failed")
		return fmt.Errorf("open signaling stream: %w", err)
	}

	// 写入流类型标识（0x01 = signaling）
	if _, err := stream.Write([]byte{0x01}); err != nil {
		c.setState(StateDisconnected)
		conn.CloseWithError(0, "stream type write failed")
		return fmt.Errorf("write stream type: %w", err)
	}
	c.stream = stream

	// 认证
	if err := c.sendAuth(); err != nil {
		c.setState(StateDisconnected)
		conn.CloseWithError(0, "auth failed")
		return fmt.Errorf("auth failed: %w", err)
	}

	c.setState(StateConnected)

	// 启动读取协程
	go c.readLoop()

	// 启动心跳
	c.heartbeatStopCh = make(chan struct{})
	go c.heartbeatLoop()

	logger.Infof("QUIC connected to %s", c.serverURL)
	return nil
}

// Send 发送消息
func (c *QUICClient) Send(msg *protocol.Message) error {
	c.mu.RLock()
	stream := c.stream
	c.mu.RUnlock()

	if stream == nil {
		return fmt.Errorf("not connected")
	}

	// 将客户端消息转换为服务端格式
	serverMsg := c.clientToServerMsg(msg)
	return c.writeServerMessage(serverMsg)
}

// Close 关闭连接
func (c *QUICClient) Close() error {
	close(c.stopCh)

	if c.heartbeatStopCh != nil {
		close(c.heartbeatStopCh)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.stream != nil {
		c.stream.Close()
	}
	if c.conn != nil {
		c.conn.CloseWithError(0, "client shutdown")
	}
	return nil
}

// RegisterHandler 注册消息处理器
func (c *QUICClient) RegisterHandler(msgType string, handler MessageHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[msgType] = append(c.handlers[msgType], handler)
}

// State 获取连接状态
func (c *QUICClient) State() ConnState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}

// SetDeviceID 设置设备 ID
func (c *QUICClient) SetDeviceID(deviceID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deviceID = deviceID
}

// DeviceID 获取设备 ID
func (c *QUICClient) DeviceID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.deviceID
}

// DeviceCode 获取设备业务Code
func (c *QUICClient) DeviceCode() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.deviceCode
}

// DeviceName 获取设备名称
func (c *QUICClient) DeviceName() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.deviceName
}

// VirtualIP 获取虚拟 IP
func (c *QUICClient) VirtualIP() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.virtualIP
}

// OnHeartbeatResp 通知心跳响应
func (c *QUICClient) OnHeartbeatResp() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastHeartbeatResp = time.Now()
}

// SetOnReconnect 设置重连成功后的回调
func (c *QUICClient) SetOnReconnect(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onReconnect = fn
}

// ─── 内部方法 ────────────────────────────────────────────────

func (c *QUICClient) setState(state ConnState) {
	c.mu.Lock()
	old := c.state
	c.state = state
	c.mu.Unlock()
	if old != state {
		logger.Infof("Connection state: %s -> %s", old, state)
	}
}

// sendAuth 发送认证请求并等待响应
func (c *QUICClient) sendAuth() error {
	authData := map[string]interface{}{
		"token":      c.token,
		"device_key": c.deviceKey,
	}
	if c.deviceName != "" {
		authData["device_name"] = c.deviceName
	}
	if c.lanIP != "" {
		authData["lan_ip"] = c.lanIP
	}
	if c.osType > 0 {
		authData["os_type"] = c.osType
	}
	payload, _ := json.Marshal(authData)

	msg := map[string]interface{}{
		"type":    "auth",
		"payload": json.RawMessage(payload),
	}

	if err := c.writeServerMessage(msg); err != nil {
		return fmt.Errorf("send auth: %w", err)
	}

	resp, err := c.readServerMessage()
	if err != nil {
		return fmt.Errorf("read auth response: %w", err)
	}

	respType, _ := resp["type"].(string)
	if respType != "auth_resp" {
		return fmt.Errorf("unexpected auth response type: %s", respType)
	}

	respPayload, _ := resp["payload"].(map[string]interface{})
	if respPayload == nil {
		return fmt.Errorf("auth response missing payload")
	}

	success, _ := respPayload["success"].(bool)
	if !success {
		errMsg, _ := respPayload["error"].(string)
		return fmt.Errorf("auth failed: %s", errMsg)
	}

	if deviceID, ok := respPayload["device_id"].(float64); ok && deviceID > 0 {
		c.deviceID = strconv.FormatInt(int64(deviceID), 10)
	}
	if deviceCode, ok := respPayload["device_code"].(string); ok && deviceCode != "" {
		c.deviceCode = deviceCode
	}
	if deviceName, ok := respPayload["device_name"].(string); ok && deviceName != "" {
		c.deviceName = deviceName
	}
	if assignedIP, ok := respPayload["assigned_ip"].(string); ok && assignedIP != "" {
		c.virtualIP = assignedIP
	}

	logger.Infof("QUIC auth successful")
	return nil
}

// readLoop 持续读取服务端消息并分发
func (c *QUICClient) readLoop() {
	for {
		select {
		case <-c.stopCh:
			return
		default:
		}

		msg, err := c.readServerMessage()
		if err != nil {
			logger.Errorf("QUIC read error: %v", err)
			c.setState(StateDisconnected)
			go c.reconnect()
			return
		}

		// 转换为客户端格式并分发
		clientMsg := c.serverToClientMsg(msg)
		c.dispatch(clientMsg)
	}
}

// dispatch 分发消息到处理器
func (c *QUICClient) dispatch(msg *protocol.Message) {
	c.mu.RLock()
	handlers := c.handlers[msg.Type]
	c.mu.RUnlock()

	for _, handler := range handlers {
		go handler(msg)
	}
}

// heartbeatLoop 心跳循环
func (c *QUICClient) heartbeatLoop() {
	ticker := time.NewTicker(c.heartbeatInterval)
	defer ticker.Stop()

	c.mu.Lock()
	c.lastHeartbeatResp = time.Now()
	c.mu.Unlock()

	for {
		select {
		case <-c.heartbeatStopCh:
			return
		case <-ticker.C:
			// 检查超时
			c.mu.RLock()
			elapsed := time.Since(c.lastHeartbeatResp)
			c.mu.RUnlock()

			if elapsed > c.heartbeatTimeout {
				logger.Warnf("Heartbeat timeout, triggering reconnect")
				c.setState(StateDisconnected)
				go c.reconnect()
				return
			}

			// 连接已断开时跳过心跳发送
			c.mu.RLock()
			connState := c.state
			c.mu.RUnlock()
			if connState != StateConnected && connState != StateOnline {
				logger.Debugf("Skipping heartbeat, state: %s", connState)
				continue
			}

			// 发送心跳（仅需 timestamp + deviceCode）
			hbPayload, _ := json.Marshal(map[string]interface{}{
				"timestamp": time.Now().UnixMilli(),
			})
			c.mu.RLock()
			deviceCode := c.deviceCode
			c.mu.RUnlock()

			msg := map[string]interface{}{
				"type":        "heartbeat",
				"device_code": deviceCode,
				"payload":     json.RawMessage(hbPayload),
			}
			if err := c.writeServerMessage(msg); err != nil {
				logger.Errorf("Heartbeat send failed: %v", err)
			}
		}
	}
}

// reconnect 重连
func (c *QUICClient) reconnect() {
	// 先停止旧的 heartbeatLoop，防止它在 stream=nil 时写入
	c.mu.Lock()
	if c.heartbeatStopCh != nil {
		close(c.heartbeatStopCh)
		c.heartbeatStopCh = nil
	}
	if c.conn != nil {
		c.conn.CloseWithError(0, "reconnecting")
		c.conn = nil
		c.stream = nil
	}
	c.mu.Unlock()

	interval := c.reconnectInterval

	for {
		select {
		case <-c.stopCh:
			return
		default:
		}

		c.setState(StateReconnecting)
		logger.Infof("Reconnecting in %v...", interval)
		time.Sleep(interval)

		if err := c.Connect(); err != nil {
			logger.Errorf("Reconnect failed: %v", err)
			interval *= 2
			if interval > c.maxReconnectInterval {
				interval = c.maxReconnectInterval
			}
			continue
		}

		logger.Infof("Reconnected successfully")

		// 调用重连回调（重新注册等）
		c.mu.RLock()
		onReconnect := c.onReconnect
		c.mu.RUnlock()
		if onReconnect != nil {
			onReconnect()
		}

		return
	}
}

// ─── 线路协议 ────────────────────────────────────────────────

// writeServerMessage 写入长度前缀的 JSON 消息
func (c *QUICClient) writeServerMessage(msg interface{}) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	lengthBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthBuf, uint32(len(data)))

	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	// stream 可能在重连过程中被置 nil，必须检查
	if c.stream == nil {
		return fmt.Errorf("stream is nil, connection lost")
	}

	if _, err := c.stream.Write(lengthBuf); err != nil {
		return fmt.Errorf("write length prefix: %w", err)
	}
	if _, err := c.stream.Write(data); err != nil {
		return fmt.Errorf("write message: %w", err)
	}
	return nil
}

// readServerMessage 读取长度前缀的 JSON 消息
func (c *QUICClient) readServerMessage() (map[string]interface{}, error) {
	lengthBuf := make([]byte, 4)
	if _, err := io.ReadFull(c.stream, lengthBuf); err != nil {
		return nil, fmt.Errorf("read length prefix: %w", err)
	}

	length := binary.BigEndian.Uint32(lengthBuf)
	if length > 1024*1024 {
		return nil, fmt.Errorf("message too large: %d bytes", length)
	}

	data := make([]byte, length)
	if _, err := io.ReadFull(c.stream, data); err != nil {
		return nil, fmt.Errorf("read message payload: %w", err)
	}

	var msg map[string]interface{}
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("unmarshal message: %w", err)
	}

	return msg, nil
}

// ─── 消息类型转换 ────────────────────────────────────────────

var clientToServerTypeMap = map[string]string{
	"heartbeat":         "heartbeat",
	"p2p_request":       "punch_request",
	"p2p_response":      "punch_offer",
	"p2p_punch":         "punch_answer",
	"p2p_result":        "punch_result",
	"portforward_sync":  "rule_list",
	"portforward_punch": "rule_create",
}

var serverToClientTypeMap = map[string]string{
	"heartbeat_resp":      "heartbeat_resp",
	"device_list":         "device_list",
	"device_list_resp":    "device_list",
	"device_online":       "device_online",
	"device_offline":      "device_offline",
	"punch_request":       "p2p_request",
	"punch_offer":         "p2p_response",
	"punch_answer":        "p2p_punch",
	"punch_result":        "p2p_result",
	"punch_ready":         "p2p_result",
	"rule_create_resp":    "portforward_sync",
	"rule_delete_resp":    "portforward_sync",
	"rule_list_resp":      "portforward_sync",
	"virtual_ip_assigned": "virtual_ip_assigned",
	"error":               "error",
}

// clientToServerMsg 将客户端消息转换为服务端格式
func (c *QUICClient) clientToServerMsg(msg *protocol.Message) map[string]interface{} {
	serverType, ok := clientToServerTypeMap[msg.Type]
	if !ok {
		serverType = msg.Type
	}

	var deviceID int64
	c.mu.RLock()
	if c.deviceID != "" {
		deviceID, _ = strconv.ParseInt(c.deviceID, 10, 64)
	}
	c.mu.RUnlock()

	payloadData, _ := json.Marshal(msg.Payload)

	return map[string]interface{}{
		"type":      serverType,
		"device_id": deviceID,
		"payload":   json.RawMessage(payloadData),
	}
}

// serverToClientMsg 将服务端消息转换为客户端格式
func (c *QUICClient) serverToClientMsg(msg map[string]interface{}) *protocol.Message {
	serverType, _ := msg["type"].(string)

	clientType, ok := serverToClientTypeMap[serverType]
	if !ok {
		clientType = serverType
	}

	var deviceID string
	if id, ok := msg["device_id"].(float64); ok {
		deviceID = strconv.FormatInt(int64(id), 10)
	}

	var payload interface{}
	if p, ok := msg["payload"]; ok {
		payload = p
	}

	return &protocol.Message{
		Version:   "1.0",
		Type:      clientType,
		DeviceID:  deviceID,
		Timestamp: time.Now().UnixMilli(),
		Payload:   payload,
	}
}

// ─── URL 解析 ────────────────────────────────────────────────

func (c *QUICClient) parseHostPort(rawURL string) (string, error) {
	if !strings.Contains(rawURL, "://") {
		return rawURL, nil
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	host := u.Hostname()
	port := u.Port()
	if port == "" {
		port = "8080"
	}

	return host + ":" + port, nil
}

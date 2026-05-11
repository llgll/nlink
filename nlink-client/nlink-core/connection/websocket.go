package connection

import (
	"fmt"
	"net/url"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/nlink/core/logger"
	"github.com/nlink/core/protocol"
)

// MessageHandler 消息处理函数
type MessageHandler func(msg *protocol.Message)

// WSClient WebSocket客户端
type WSClient struct {
	conn         *websocket.Conn
	deviceID     string
	deviceCode   string
	serverURL    string
	token        string
	deviceName   string
	lanIP        string
	onReconnect  func() // 重连成功回调
	state        ConnState
	handlers     map[string][]MessageHandler
	mu           sync.RWMutex
	stopCh       chan struct{}
	reconnectMgr *ReconnectMgr
	heartbeatMgr *HeartbeatMgr
}

// NewWSClient 创建WebSocket客户端
func NewWSClient(serverURL, token, deviceName, lanIP string) *WSClient {
	return &WSClient{
		serverURL:  serverURL,
		token:      token,
		deviceName: deviceName,
		lanIP:      lanIP,
		state:      StateInit,
		handlers:   make(map[string][]MessageHandler),
		stopCh:     make(chan struct{}),
	}
}

// Connect 连接到服务端
func (c *WSClient) Connect() error {
	c.mu.Lock()
	if c.state == StateConnected || c.state == StateOnline {
		c.mu.Unlock()
		return nil
	}
	c.state = StateConnecting
	c.mu.Unlock()

	u, err := url.Parse(c.serverURL)
	if err != nil {
		return fmt.Errorf("invalid server URL: %w", err)
	}

	q := u.Query()
	q.Set("token", c.token)
	u.RawQuery = q.Encode()

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		c.setState(StateDisconnected)
		return fmt.Errorf("connect failed: %w", err)
	}

	c.conn = conn
	c.setState(StateConnected)

	// 启动读取协程
	go c.readLoop()

	// 启动心跳
	c.heartbeatMgr = NewHeartbeatMgr(c, c.deviceName, c.lanIP)
	go c.heartbeatMgr.Start()

	// 启动重连管理
	c.reconnectMgr = NewReconnectMgr(c)

	logger.Infof("WebSocket connected to %s", c.serverURL)
	return nil
}

// Send 发送消息
func (c *WSClient) Send(msg *protocol.Message) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	data, err := protocol.Encode(msg)
	if err != nil {
		return err
	}
	return c.conn.WriteMessage(websocket.TextMessage, data)
}

// Close 关闭连接
func (c *WSClient) Close() error {
	close(c.stopCh)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.heartbeatMgr != nil {
		c.heartbeatMgr.Stop()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// RegisterHandler 注册消息处理器
func (c *WSClient) RegisterHandler(msgType string, handler MessageHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[msgType] = append(c.handlers[msgType], handler)
}

// State 获取连接状态
func (c *WSClient) State() ConnState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}

// SetDeviceID 设置设备ID
func (c *WSClient) SetDeviceID(deviceID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deviceID = deviceID
}

func (c *WSClient) setState(state ConnState) {
	c.mu.Lock()
	old := c.state
	c.state = state
	c.mu.Unlock()
	if old != state {
		logger.Infof("Connection state: %s -> %s", old, state)
	}
}

func (c *WSClient) readLoop() {
	for {
		select {
		case <-c.stopCh:
			return
		default:
		}

		_, data, err := c.conn.ReadMessage()
		if err != nil {
			logger.Errorf("WebSocket read error: %v", err)
			c.setState(StateDisconnected)
			// 触发重连
			if c.reconnectMgr != nil {
				go c.reconnectMgr.Reconnect()
			}
			return
		}

		msg, err := protocol.Decode(data)
		if err != nil {
			logger.Errorf("Decode message error: %v", err)
			continue
		}

		c.dispatch(msg)
	}
}

func (c *WSClient) dispatch(msg *protocol.Message) {
	c.mu.RLock()
	handlers := c.handlers[msg.Type]
	c.mu.RUnlock()

	for _, handler := range handlers {
		go handler(msg)
	}
}

// GetHeartbeatMgr 获取心跳管理器
func (c *WSClient) GetHeartbeatMgr() *HeartbeatMgr {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.heartbeatMgr
}

// ReconnectNow 立即重连
func (c *WSClient) ReconnectNow() error {
	if c.conn != nil {
		c.conn.Close()
	}
	err := c.Connect()
	if err == nil {
		// 调用重连回调（重新注册等）
		c.mu.RLock()
		onReconnect := c.onReconnect
		c.mu.RUnlock()
		if onReconnect != nil {
			onReconnect()
		}
	}
	return err
}

// SetOnReconnect 设置重连成功后的回调
func (c *WSClient) SetOnReconnect(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onReconnect = fn
}

// OnHeartbeatResp 通知心跳响应
func (c *WSClient) OnHeartbeatResp() {
	if c.heartbeatMgr != nil {
		c.heartbeatMgr.OnHeartbeatResp()
	}
}

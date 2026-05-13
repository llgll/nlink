package quic

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strconv"

	"github.com/nlink/nlink-server/config"
	"github.com/nlink/nlink-server/internal/cache"
	"github.com/nlink/nlink-server/internal/network/protocol"
	"github.com/nlink/nlink-server/internal/service/device"
	"github.com/nlink/nlink-server/internal/service/p2p"
	"github.com/nlink/nlink-server/internal/service/portforward"
	"github.com/nlink/nlink-server/internal/service/user"
	"github.com/quic-go/quic-go"
	"go.uber.org/zap"
)

// Broadcaster is the interface for broadcasting messages to devices.
type Broadcaster interface {
	BroadcastToOthers(userID int64, excludeDeviceID int64, msgType protocol.MessageType, payload interface{}) error
	BroadcastToUserDevices(userID int64, deviceIDs []int64, msgType protocol.MessageType, payload interface{}) error
	SendToDevice(deviceID int64, data []byte) error
	GetConnectionByDeviceID(deviceID int64) (*Connection, bool)
}

// Handler routes incoming messages to appropriate business logic handlers.
type Handler struct {
	cache       *cache.Cache
	auth        user.AuthService
	deviceMgr   device.Manager
	signaler    *p2p.Signaler
	pfManager   portforward.Manager
	codec       *MessageCodec
	config      config.Config
	broadcaster Broadcaster
	logger      *zap.Logger
}

// NewHandler creates a new message Handler.
func NewHandler(
	c *cache.Cache,
	auth user.AuthService,
	deviceMgr device.Manager,
	signaler *p2p.Signaler,
	pfManager portforward.Manager,
	cfg config.Config,
	logger *zap.Logger,
) *Handler {
	return &Handler{
		cache:     c,
		auth:      auth,
		deviceMgr: deviceMgr,
		signaler:  signaler,
		pfManager: pfManager,
		codec:     NewMessageCodec(),
		config:    cfg,
		logger:    logger.Named("handler"),
	}
}

// SetBroadcaster sets the broadcaster for the handler.
func (h *Handler) SetBroadcaster(b Broadcaster) {
	h.broadcaster = b
}

// HandleSignaling processes the bidirectional signaling stream for a connection.
func (h *Handler) HandleSignaling(conn *Connection, stream quic.Stream) {
	for {
		msg, err := h.codec.ReadMessage(stream)
		if err != nil {
			h.logger.Debug("signaling stream read error", zap.Error(err))
			return
		}

		h.logger.Debug("received signaling message",
			zap.String("type", string(msg.Type)),
			zap.Int64("deviceID", msg.DeviceID),
		)

		response := h.dispatch(conn, msg)
		if response != nil {
			if err := h.codec.WriteMessage(stream, response); err != nil {
				h.logger.Error("write signaling response", zap.Error(err))
				return
			}
		}
	}
}

// dispatch routes a message to the appropriate handler based on its type.
func (h *Handler) dispatch(conn *Connection, msg *protocol.Message) *protocol.Message {
	// h.logger.Info("quic-message",
	// 	zap.String("type", string(msg.Type)),
	// 	zap.Int64("deviceID", msg.DeviceID),
	// 	zap.String("deviceCode", msg.DeviceCode),
	// 	zap.ByteString("payload", msg.Payload),
	// )
	switch msg.Type {
	case protocol.MsgTypeAuth:
		return h.handleAuth(conn, msg)
	case protocol.MsgTypeHeartbeat:
		return h.handleHeartbeat(conn, msg)
	case protocol.MsgTypePunchRequest:
		return h.handlePunchRequest(conn, msg)
	case protocol.MsgTypePunchOffer:
		return h.handlePunchOffer(conn, msg)
	case protocol.MsgTypePunchAnswer:
		return h.handlePunchAnswer(conn, msg)
	case protocol.MsgTypeRuleCreate:
		return h.handleRuleCreate(conn, msg)
	case protocol.MsgTypeRuleDelete:
		return h.handleRuleDelete(conn, msg)
	case protocol.MsgTypeRuleList:
		return h.handleRuleList(conn, msg)
	default:
		h.logger.Warn("unknown message type", zap.String("type", string(msg.Type)))
		return h.errorResponse(msg.RequestID, 400, "unknown message type")
	}
}

// handleAuth processes authentication messages.
func (h *Handler) handleAuth(conn *Connection, msg *protocol.Message) *protocol.Message {
	h.logger.Info("QUIC-授权信息",
		zap.String("type", string(msg.Type)),
		zap.Int64("deviceID", msg.DeviceID),
		zap.String("deviceCode", msg.DeviceCode),
		zap.ByteString("payload", msg.Payload),
	)
	var payload protocol.AuthPayload
	if err := protocol.UnmarshalPayload(msg.Payload, &payload); err != nil {
		return h.errorResponse(msg.RequestID, 400, "invalid auth payload")
	}

	// ① 验证 token → 获取 userID
	userID, err := h.auth.ValidateToken(payload.Token)
	if err != nil {
		resp, _ := protocol.MarshalPayload(&protocol.AuthResponse{
			Success: false,
			Error:   "invalid token",
		})
		return &protocol.Message{
			Type:      protocol.MsgTypeAuthResp,
			RequestID: msg.RequestID,
			Payload:   resp,
		}
	}

	conn.SetUserID(userID)
	conn.SetAuthenticated(true)

	// ② 根据 device_key 查找设备
	dev, err := h.deviceMgr.GetDeviceByKey(context.Background(), payload.DeviceKey)
	if err != nil || dev == nil {
		// ③ 设备不存在 → 新增
		dev, err = h.deviceMgr.RegisterDevice(context.Background(), userID, payload.DeviceName, payload.DeviceKey)
		if err != nil {
			h.logger.Error("register device failed", zap.Error(err))
			resp, _ := protocol.MarshalPayload(&protocol.AuthResponse{
				Success: false,
				Error:   "register device failed",
			})
			return &protocol.Message{
				Type:      protocol.MsgTypeAuthResp,
				RequestID: msg.RequestID,
				Payload:   resp,
			}
		}
		h.logger.Info("new device registered",
			zap.Int64("userID", userID),
			zap.Int64("deviceID", dev.ID),
			zap.String("deviceKey", payload.DeviceKey),
		)
	}

	// ④ 更新可选字段（os_type / lan_ip）
	updated := false
	if payload.OSType != 0 {
		dev.OSType = sql.NullInt64{Int64: int64(payload.OSType), Valid: true}
		updated = true
	}
	if payload.LanIP != "" {
		dev.LanIP = sql.NullString{String: payload.LanIP, Valid: true}
		updated = true
	}
	if payload.DeviceName != "" && payload.DeviceName != dev.DeviceName {
		dev.DeviceName = payload.DeviceName
		updated = true
	}
	if updated {
		_ = h.deviceMgr.UpdateDevice(context.Background(), dev)
	}

	// ⑤ 标记设备上线
	conn.SetDeviceID(dev.ID)

	// connID 是服务器连接 map 的查找 key（当前使用 remoteAddr，未来可改用 UUID）
	connID := conn.RemoteAddr()
	publicAddr := conn.RemoteAddr()
	localAddr := payload.LanIP
	if localAddr == "" && dev.LanIP.Valid {
		localAddr = dev.LanIP.String
	}
	deviceName := payload.DeviceName
	if deviceName == "" {
		deviceName = dev.DeviceName
	}

	if err := h.deviceMgr.DeviceOnline(context.Background(), dev.ID, connID, deviceName, publicAddr, localAddr); err != nil {
		h.logger.Error("failed to mark device online",
			zap.Int64("deviceID", dev.ID),
			zap.Error(err),
		)
	}

	// ⑥ 返回 device_id + virtual_ip
	assignedIP := ""
	if dev.VirtualIP.Valid {
		assignedIP = dev.VirtualIP.String
	}

	h.logger.Info("device authenticated and online",
		zap.Int64("deviceID", dev.ID),
		zap.String("deviceName", deviceName),
		zap.String("publicAddr", publicAddr),
		zap.String("localAddr", localAddr),
		zap.String("assignedIP", assignedIP),
	)

	resp, _ := protocol.MarshalPayload(&protocol.AuthResponse{
		Success:    true,
		DeviceID:   dev.ID,
		DeviceCode: dev.DeviceCode,
		DeviceName: dev.DeviceName,
		AssignedIP: assignedIP,
	})
	return &protocol.Message{
		Type:      protocol.MsgTypeAuthResp,
		RequestID: msg.RequestID,
		Payload:   resp,
	}
}

// handleHeartbeat processes heartbeat messages.
func (h *Handler) handleHeartbeat(conn *Connection, msg *protocol.Message) *protocol.Message {
	var payload protocol.HeartbeatPayload
	if err := protocol.UnmarshalPayload(msg.Payload, &payload); err != nil {
		return h.errorResponse(msg.RequestID, 400, "invalid heartbeat payload")
	}

	// 使用 deviceCode 更新心跳
	h.cache.UpdateHeartbeatByCode(msg.DeviceCode)

	h.logger.Debug("heartbeat received",
		zap.String("deviceCode", msg.DeviceCode),
	)

	resp, _ := protocol.MarshalPayload(&protocol.HeartbeatPayload{
		Timestamp: payload.Timestamp,
	})
	return &protocol.Message{
		Type:      protocol.MsgTypeHeartbeatResp,
		RequestID: msg.RequestID,
		Payload:   resp,
	}
}

// handlePunchRequest processes hole punch requests.
func (h *Handler) handlePunchRequest(conn *Connection, msg *protocol.Message) *protocol.Message {
	var payload protocol.PunchRequestPayload
	if err := protocol.UnmarshalPayload(msg.Payload, &payload); err != nil {
		return h.errorResponse(msg.RequestID, 400, "invalid punch request payload")
	}

	h.logger.Info("punch request received",
		zap.Int64("source", msg.DeviceID),
		zap.Int64("target", payload.TargetDeviceID),
	)

	// 验证目标设备在线
	targetState, ok := h.cache.GetDevice(payload.TargetDeviceID)
	if !ok || !targetState.Online {
		return h.errorResponse(msg.RequestID, 404, "target device is offline")
	}

	// 验证双方属于同一用户
	sourceState, ok := h.cache.GetDevice(msg.DeviceID)
	if !ok {
		return h.errorResponse(msg.RequestID, 404, "source device not found")
	}
	if sourceState.UserID != targetState.UserID {
		return h.errorResponse(msg.RequestID, 403, "devices belong to different users")
	}

	// 获取源设备的公网地址
	sourceConn, ok := h.broadcaster.GetConnectionByDeviceID(msg.DeviceID)
	if !ok {
		return h.errorResponse(msg.RequestID, 404, "source connection not found")
	}

	// 构建 PunchOffer 发送给目标设备
	offer := &protocol.PunchOfferPayload{
		LocalDeviceID:  msg.DeviceID,
		TargetDeviceID: payload.TargetDeviceID,
		PublicIP:       extractIP(sourceConn.RemoteAddr()),
		PublicPort:     extractPort(sourceConn.RemoteAddr()),
		LocalIP:        sourceState.LocalAddr,
		LocalPort:      payload.SourceLocalPort,
		NATType:        payload.SourceNATType,
	}

	// 发送给目标设备
	offerData, _ := protocol.MarshalPayload(offer)
	offerMsg := &protocol.Message{
		Type:    protocol.MsgTypePunchOffer,
		Payload: offerData,
	}
	offerBytes, err := protocol.MarshalMessage(offerMsg)
	if err != nil {
		return h.errorResponse(msg.RequestID, 500, "marshal offer failed")
	}

	if err := h.broadcaster.SendToDevice(payload.TargetDeviceID, offerBytes); err != nil {
		h.logger.Error("send punch offer to target failed", zap.Error(err))
		return h.errorResponse(msg.RequestID, 500, "send to target failed")
	}

	h.logger.Info("punch offer sent to target",
		zap.Int64("source", msg.DeviceID),
		zap.Int64("target", payload.TargetDeviceID),
	)

	return nil // 不返回响应，异步处理
}

// handlePunchOffer processes punch offer messages.
func (h *Handler) handlePunchOffer(conn *Connection, msg *protocol.Message) *protocol.Message {
	var payload protocol.PunchOfferPayload
	if err := protocol.UnmarshalPayload(msg.Payload, &payload); err != nil {
		return h.errorResponse(msg.RequestID, 400, "invalid punch offer payload")
	}

	h.logger.Info("punch offer received",
		zap.Int64("from", payload.LocalDeviceID),
		zap.Int64("to", payload.TargetDeviceID),
	)

	// PunchOffer 是目标设备发回的 NAT 信息，转发给源设备作为 punch_result
	result := &protocol.PunchResultPayload{
		Success:    true,
		RemoteAddr: fmt.Sprintf("%s:%d", payload.PublicIP, payload.PublicPort),
	}

	resultData, _ := protocol.MarshalPayload(result)
	resultMsg := &protocol.Message{
		Type:    protocol.MsgTypePunchResult,
		Payload: resultData,
	}
	resultBytes, err := protocol.MarshalMessage(resultMsg)
	if err != nil {
		return h.errorResponse(msg.RequestID, 500, "marshal result failed")
	}

	if err := h.broadcaster.SendToDevice(payload.LocalDeviceID, resultBytes); err != nil {
		h.logger.Error("send punch result to source failed", zap.Error(err))
	}

	return nil
}

// handlePunchAnswer processes punch answer messages.
func (h *Handler) handlePunchAnswer(conn *Connection, msg *protocol.Message) *protocol.Message {
	var payload protocol.PunchOfferPayload
	if err := protocol.UnmarshalPayload(msg.Payload, &payload); err != nil {
		return h.errorResponse(msg.RequestID, 400, "invalid punch answer payload")
	}

	h.logger.Info("punch answer received",
		zap.Int64("from", payload.LocalDeviceID),
		zap.Int64("to", payload.TargetDeviceID),
	)

	// PunchAnswer 包含目标设备的 NAT 信息，转发给源设备
	// 源设备收到后开始打洞
	result := &protocol.PunchResultPayload{
		Success:    true,
		RemoteAddr: fmt.Sprintf("%s:%d", payload.PublicIP, payload.PublicPort),
	}

	resultData, _ := protocol.MarshalPayload(result)
	resultMsg := &protocol.Message{
		Type:    protocol.MsgTypePunchResult,
		Payload: resultData,
	}
	resultBytes, err := protocol.MarshalMessage(resultMsg)
	if err != nil {
		return h.errorResponse(msg.RequestID, 500, "marshal result failed")
	}

	if err := h.broadcaster.SendToDevice(payload.TargetDeviceID, resultBytes); err != nil {
		h.logger.Error("send punch result to source failed", zap.Error(err))
	}

	return nil
}

// handleRuleCreate processes rule creation messages.
func (h *Handler) handleRuleCreate(conn *Connection, msg *protocol.Message) *protocol.Message {
	// TODO: Create port forward rule.
	return nil
}

// handleRuleDelete processes rule deletion messages.
func (h *Handler) handleRuleDelete(conn *Connection, msg *protocol.Message) *protocol.Message {
	// TODO: Delete port forward rule.
	return nil
}

// handleRuleList processes rule list messages.
func (h *Handler) handleRuleList(conn *Connection, msg *protocol.Message) *protocol.Message {
	// TODO: List port forward rules.
	return nil
}

// HandleRelay processes relay streams.
func (h *Handler) HandleRelay(conn *Connection, stream quic.Stream) {
	h.logger.Info("relay stream opened",
		zap.Int64("deviceID", conn.DeviceID()),
		zap.String("remote", conn.RemoteAddr()),
	)

	// TODO: Parse relay header to determine target device.
	// Forward data between this stream and the target device's relay stream.
}

// HandleData processes data streams (port forward).
func (h *Handler) HandleData(conn *Connection, stream quic.Stream) {
	h.logger.Info("data stream opened",
		zap.Int64("deviceID", conn.DeviceID()),
		zap.String("remote", conn.RemoteAddr()),
	)

	// TODO: Read OPEN frame to determine target address.
	// Route data to appropriate port forward listener.
}

// extractIP extracts the IP address from a host:port address string.
func extractIP(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}

// extractPort extracts the port number from a host:port address string.
func extractPort(addr string) int {
	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return 0
	}
	port, _ := strconv.Atoi(portStr)
	return port
}

// errorResponse creates an error response message.
func (h *Handler) errorResponse(requestID string, code int, message string) *protocol.Message {
	resp, _ := protocol.MarshalPayload(&protocol.ErrorPayload{
		Code:    code,
		Message: message,
	})
	return &protocol.Message{
		Type:      protocol.MsgTypeError,
		RequestID: requestID,
		Payload:   resp,
	}
}

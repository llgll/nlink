package quic

import (
	"context"
	"database/sql"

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

// Handler routes incoming messages to appropriate business logic handlers.
type Handler struct {
	cache     *cache.Cache
	auth      user.AuthService
	deviceMgr device.Manager
	signaler  *p2p.Signaler
	pfManager portforward.Manager
	codec     *MessageCodec
	config    config.Config
	logger    *zap.Logger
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
	h.logger.Info("dispatch message",
		zap.String("type", string(msg.Type)),
		zap.Int64("deviceID", msg.DeviceID),
		zap.ByteString("payload", msg.Payload),
	)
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

	publicAddr := conn.RemoteAddr()
	localAddr := payload.LanIP
	if localAddr == "" && dev.LanIP.Valid {
		localAddr = dev.LanIP.String
	}
	deviceName := payload.DeviceName
	if deviceName == "" {
		deviceName = dev.DeviceName
	}

	if err := h.deviceMgr.DeviceOnline(context.Background(), dev.ID, publicAddr, deviceName, publicAddr, localAddr); err != nil {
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

	// Process heartbeat: update cache + DB with deviceName, lanIP.
	// 处理心跳：更新缓存 + 数据库中的设备名和内网IP。
	h.deviceMgr.ProcessHeartbeat(context.Background(), msg.DeviceID, payload.DeviceName, payload.LanIP)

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

	// TODO: Forward punch offer to target device.
	// Create offer payload with source device's address info.
	offer := &protocol.PunchOfferPayload{
		SourceDeviceID: msg.DeviceID,
		TargetDeviceID: payload.TargetDeviceID,
		NATType:        payload.SourceNATType,
	}

	_ = offer // TODO: Send to target device via signaling.

	return nil
}

// handlePunchOffer processes punch offer messages.
func (h *Handler) handlePunchOffer(conn *Connection, msg *protocol.Message) *protocol.Message {
	var payload protocol.PunchOfferPayload
	if err := protocol.UnmarshalPayload(msg.Payload, &payload); err != nil {
		return h.errorResponse(msg.RequestID, 400, "invalid punch offer payload")
	}

	h.logger.Info("punch offer received",
		zap.Int64("from", payload.SourceDeviceID),
		zap.Int64("to", payload.TargetDeviceID),
	)

	// TODO: Forward offer to target device or start hole punch.

	return nil
}

// handlePunchAnswer processes punch answer messages.
func (h *Handler) handlePunchAnswer(conn *Connection, msg *protocol.Message) *protocol.Message {
	var payload protocol.PunchOfferPayload
	if err := protocol.UnmarshalPayload(msg.Payload, &payload); err != nil {
		return h.errorResponse(msg.RequestID, 400, "invalid punch answer payload")
	}

	h.logger.Info("punch answer received",
		zap.Int64("from", payload.SourceDeviceID),
		zap.Int64("to", payload.TargetDeviceID),
	)

	// TODO: Forward answer to source device and complete punch.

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

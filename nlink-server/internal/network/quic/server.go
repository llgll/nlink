package quic

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"sync"

	"github.com/nlink/nlink-server/config"
	"github.com/nlink/nlink-server/internal/cache"
	"github.com/nlink/nlink-server/internal/network/protocol"
	"github.com/nlink/nlink-server/internal/service/user"
	"github.com/nlink/nlink-server/internal/workerpool"
	"github.com/quic-go/quic-go"
	"go.uber.org/zap"
)

// Server is the main QUIC server that handles all client connections.
type Server struct {
	config    config.NetworkConfig
	tlsConfig *tls.Config
	cache     *cache.Cache
	auth      user.AuthService
	handler   *Handler
	pool      *workerpool.Pool
	logger    *zap.Logger

	listener *quic.Listener
	mu       sync.RWMutex
	conns    map[string]*Connection // connID -> Connection
	stopCh   chan struct{}
}

// NewServer creates a new QUIC Server.
func NewServer(
	cfg config.NetworkConfig,
	tlsCfg *tls.Config,
	c *cache.Cache,
	auth user.AuthService,
	handler *Handler,
	pool *workerpool.Pool,
	logger *zap.Logger,
) *Server {
	return &Server{
		config:    cfg,
		tlsConfig: tlsCfg,
		cache:     c,
		auth:      auth,
		handler:   handler,
		pool:      pool,
		logger:    logger.Named("quic-server"),
		conns:     make(map[string]*Connection),
		stopCh:    make(chan struct{}),
	}
}

// Start begins listening for QUIC connections on the configured port.
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.config.QUICPort)

	// Configure QUIC transport.
	quicConfig := &quic.Config{
		MaxIdleTimeout:        s.config.IdleTimeout,
		KeepAlivePeriod:       30,
		MaxIncomingStreams:    100,
		MaxIncomingUniStreams: 100,
	}

	listener, err := quic.ListenAddr(addr, s.tlsConfig, quicConfig)
	if err != nil {
		return fmt.Errorf("listen QUIC on %s: %w", addr, err)
	}

	s.listener = listener
	s.logger.Info("QUIC server started", zap.String("addr", addr))

	go s.acceptLoop()

	return nil
}

// acceptLoop continuously accepts new QUIC connections.
func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept(context.Background())
		if err != nil {
			select {
			case <-s.stopCh:
				return
			default:
				s.logger.Error("accept connection error", zap.Error(err))
				continue
			}
		}

		go s.handleConnection(conn)
	}
}

// handleConnection processes a new QUIC connection.
func (s *Server) handleConnection(quicConn quic.Connection) {
	connID := quicConn.RemoteAddr().String()
	s.logger.Info("new QUIC connection", zap.String("remote", connID))

	connection := NewConnection(quicConn, s.handler, s.logger)

	// Register connection.
	s.mu.Lock()
	s.conns[connID] = connection
	s.mu.Unlock()

	// Start processing streams (blocks until connection closes).
	connection.ProcessStreams()

	// Cleanup on disconnect.
	// 连接断开时，标记设备离线。
	if connection.IsAuthenticated() {
		deviceID := connection.DeviceID()
		if deviceID > 0 {
			if err := s.handler.deviceMgr.DeviceOffline(context.Background(), deviceID); err != nil {
				s.logger.Error("failed to mark device offline",
					zap.Int64("deviceID", deviceID),
					zap.Error(err),
				)
			}
			s.logger.Info("device marked offline on disconnect",
				zap.Int64("deviceID", deviceID),
				zap.String("remote", connID),
			)

			// 广播 device_offline 给其他在线设备
			if deviceState, ok := s.cache.GetDevice(deviceID); ok {
				offlinePayload := &protocol.DeviceOfflinePayload{
					DeviceID: deviceID,
				}
				if err := s.BroadcastToOthers(deviceState.UserID, deviceID, protocol.MsgTypeDeviceOffline, offlinePayload); err != nil {
					s.logger.Error("broadcast device_offline failed", zap.Error(err))
				}
			}
		}
	}

	s.removeConnection(connID)
	s.logger.Info("connection closed", zap.String("remote", connID))
}

// removeConnection removes a connection from the server's registry.
func (s *Server) removeConnection(connID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.conns, connID)
}

// GetConnection returns the connection for a given ID.
func (s *Server) GetConnection(connID string) (*Connection, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	conn, ok := s.conns[connID]
	return conn, ok
}

// SendToDevice sends a message to a specific device via its connection.
func (s *Server) SendToDevice(deviceID int64, data []byte) error {
	// Find connection for device.
	deviceState, ok := s.cache.GetDevice(deviceID)
	if !ok {
		return fmt.Errorf("device %d not found in cache", deviceID)
	}

	conn, ok := s.GetConnection(deviceState.ConnID)
	if !ok {
		return fmt.Errorf("connection not found for device %d", deviceID)
	}

	return conn.SendSignaling(data)
}

// BroadcastToOthers sends a message to all online devices of the same user,
// excluding the specified device.
func (s *Server) BroadcastToOthers(userID int64, excludeDeviceID int64, msgType protocol.MessageType, payload interface{}) error {
	// 获取该用户的所有在线设备
	deviceIDs := s.cache.GetUserDevices(userID)

	payloadData, err := protocol.MarshalPayload(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	msg := &protocol.Message{
		Type:    msgType,
		Payload: payloadData,
	}

	data, err := protocol.MarshalMessage(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	for _, deviceID := range deviceIDs {
		if deviceID == excludeDeviceID {
			continue // 跳过触发事件的设备
		}
		if err := s.SendToDevice(deviceID, data); err != nil {
			s.logger.Debug("broadcast skip device",
				zap.Int64("deviceID", deviceID),
				zap.Error(err),
			)
		}
	}
	return nil
}

// BroadcastToUserDevices sends a message to specific devices.
func (s *Server) BroadcastToUserDevices(userID int64, deviceIDs []int64, msgType protocol.MessageType, payload interface{}) error {
	payloadData, err := protocol.MarshalPayload(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	msg := &protocol.Message{
		Type:    msgType,
		Payload: payloadData,
	}

	data, err := protocol.MarshalMessage(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	for _, deviceID := range deviceIDs {
		if err := s.SendToDevice(deviceID, data); err != nil {
			s.logger.Debug("send to device failed",
				zap.Int64("deviceID", deviceID),
				zap.Error(err),
			)
		}
	}
	return nil
}

// GetConnectionByDeviceID returns the connection for a given device ID.
// It looks up the device in the cache to find its connID, then returns the Connection.
func (s *Server) GetConnectionByDeviceID(deviceID int64) (*Connection, bool) {
	deviceState, ok := s.cache.GetDevice(deviceID)
	if !ok {
		return nil, false
	}
	return s.GetConnection(deviceState.ConnID)
}

// ActiveConnections returns the number of active connections.
func (s *Server) ActiveConnections() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.conns)
}

// Stop gracefully shuts down the QUIC server.
func (s *Server) Stop() {
	close(s.stopCh)

	// Close all connections.
	s.mu.Lock()
	for _, conn := range s.conns {
		conn.Close()
	}
	s.conns = make(map[string]*Connection)
	s.mu.Unlock()

	// Close listener.
	if s.listener != nil {
		s.listener.Close()
	}

	s.logger.Info("QUIC server stopped")
}

// UDPAddr returns the UDP address the server is listening on.
func (s *Server) UDPAddr() *net.UDPAddr {
	if s.listener == nil {
		return nil
	}
	return s.listener.Addr().(*net.UDPAddr)
}

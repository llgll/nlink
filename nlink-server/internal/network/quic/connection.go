package quic

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
	"go.uber.org/zap"
)

// StreamType identifies the type of a QUIC stream.
type StreamType string

const (
	StreamTypeSignaling StreamType = "signaling"
	StreamTypeRelay     StreamType = "relay"
	StreamTypeData      StreamType = "data"
)

// Wire protocol byte identifiers for stream types.
const (
	streamTypeSignalingByte byte = 0x01
	streamTypeRelayByte     byte = 0x02
	streamTypeDataByte      byte = 0x03
)

func streamTypeToByte(st StreamType) byte {
	switch st {
	case StreamTypeSignaling:
		return streamTypeSignalingByte
	case StreamTypeRelay:
		return streamTypeRelayByte
	case StreamTypeData:
		return streamTypeDataByte
	default:
		return 0
	}
}

func byteToStreamType(b byte) StreamType {
	switch b {
	case streamTypeSignalingByte:
		return StreamTypeSignaling
	case streamTypeRelayByte:
		return StreamTypeRelay
	case streamTypeDataByte:
		return StreamTypeData
	default:
		return StreamType("unknown")
	}
}

// Connection wraps a QUIC connection with device-specific state.
type Connection struct {
	conn    quic.Connection
	handler *Handler
	logger  *zap.Logger

	mu            sync.RWMutex
	streams       map[StreamType]quic.Stream
	deviceID      int64
	userID        int64
	authenticated bool
	connectedAt   time.Time
}

// NewConnection creates a new Connection wrapper.
func NewConnection(conn quic.Connection, handler *Handler, logger *zap.Logger) *Connection {
	return &Connection{
		conn:        conn,
		handler:     handler,
		logger:      logger.Named("quic-conn").With(zap.String("remote", conn.RemoteAddr().String())),
		streams:     make(map[StreamType]quic.Stream),
		connectedAt: time.Now(),
	}
}

// ProcessStreams accepts and routes incoming streams.
func (c *Connection) ProcessStreams() {
	for {
		stream, err := c.conn.AcceptStream(context.Background())
		if err != nil {
			c.logger.Debug("accept stream error (connection likely closed)", zap.Error(err))
			return
		}

		go c.handleStream(stream)
	}
}

// handleStream routes a stream based on its first byte (stream type identifier).
func (c *Connection) handleStream(stream quic.Stream) {
	// Read first byte to determine stream type.
	typeBuf := make([]byte, 1)
	if _, err := stream.Read(typeBuf); err != nil {
		c.logger.Error("read stream type", zap.Error(err))
		stream.Close()
		return
	}

	streamType := byteToStreamType(typeBuf[0])

	c.logger.Debug("new stream", zap.String("type", string(streamType)))

	switch streamType {
	case StreamTypeSignaling:
		c.handleSignalingStream(stream)
	case StreamTypeRelay:
		c.handleRelayStream(stream)
	case StreamTypeData:
		c.handleDataStream(stream)
	default:
		c.logger.Warn("unknown stream type", zap.String("type", string(streamType)))
		stream.Close()
	}
}

// handleSignalingStream processes the signaling stream (bidirectional JSON messages).
func (c *Connection) handleSignalingStream(stream quic.Stream) {
	c.mu.Lock()
	c.streams[StreamTypeSignaling] = stream
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.streams, StreamTypeSignaling)
		c.mu.Unlock()
		stream.Close()
	}()

	c.handler.HandleSignaling(c, stream)
}

// handleRelayStream processes a relay stream.
func (c *Connection) handleRelayStream(stream quic.Stream) {
	c.handler.HandleRelay(c, stream)
}

// handleDataStream processes a data stream (port forward).
func (c *Connection) handleDataStream(stream quic.Stream) {
	c.handler.HandleData(c, stream)
}

// SendSignaling sends data on the signaling stream.
func (c *Connection) SendSignaling(data []byte) error {
	c.mu.RLock()
	stream, ok := c.streams[StreamTypeSignaling]
	c.mu.RUnlock()

	if !ok {
		return fmt.Errorf("no signaling stream")
	}

	_, err := stream.Write(data)
	return err
}

// OpenRelayStream opens a new relay stream.
func (c *Connection) OpenRelayStream() (quic.Stream, error) {
	stream, err := c.conn.OpenStreamSync(nil)
	if err != nil {
		return nil, fmt.Errorf("open relay stream: %w", err)
	}

	// Write stream type identifier.
	if _, err := stream.Write([]byte{streamTypeToByte(StreamTypeRelay)}); err != nil {
		stream.Close()
		return nil, fmt.Errorf("write stream type: %w", err)
	}

	return stream, nil
}

// OpenDataStream opens a new data stream for port forwarding.
func (c *Connection) OpenDataStream() (quic.Stream, error) {
	stream, err := c.conn.OpenStreamSync(nil)
	if err != nil {
		return nil, fmt.Errorf("open data stream: %w", err)
	}

	// Write stream type identifier.
	if _, err := stream.Write([]byte{streamTypeToByte(StreamTypeData)}); err != nil {
		stream.Close()
		return nil, fmt.Errorf("write stream type: %w", err)
	}

	return stream, nil
}

// SetDeviceID sets the device ID for this connection.
func (c *Connection) SetDeviceID(deviceID int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deviceID = deviceID
}

// DeviceID returns the device ID for this connection.
func (c *Connection) DeviceID() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.deviceID
}

// SetUserID sets the user ID for this connection.
func (c *Connection) SetUserID(userID int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.userID = userID
}

// UserID returns the user ID for this connection.
func (c *Connection) UserID() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.userID
}

// SetAuthenticated marks the connection as authenticated.
func (c *Connection) SetAuthenticated(auth bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.authenticated = auth
}

// IsAuthenticated returns whether the connection is authenticated.
func (c *Connection) IsAuthenticated() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.authenticated
}

// RemoteAddr returns the remote address of the connection.
func (c *Connection) RemoteAddr() string {
	return c.conn.RemoteAddr().String()
}

// Close gracefully closes the connection.
func (c *Connection) Close() {
	c.conn.CloseWithError(0, "server shutdown")
}

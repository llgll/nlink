package quic

import (
	"io"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
	"go.uber.org/zap"
)

// ManagedStream wraps a QUIC stream with additional metadata and lifecycle management.
type ManagedStream struct {
	stream     quic.Stream
	streamType StreamType
	connID     string
	created    time.Time
	lastActive time.Time
	bytesRead  int64
	bytesWrite int64
	mu         sync.Mutex
	closed     bool
}

// NewManagedStream creates a new ManagedStream.
func NewManagedStream(stream quic.Stream, streamType StreamType, connID string) *ManagedStream {
	now := time.Now()
	return &ManagedStream{
		stream:     stream,
		streamType: streamType,
		connID:     connID,
		created:    now,
		lastActive: now,
	}
}

// Read reads data from the stream.
func (ms *ManagedStream) Read(p []byte) (int, error) {
	n, err := ms.stream.Read(p)
	ms.mu.Lock()
	ms.bytesRead += int64(n)
	ms.lastActive = time.Now()
	ms.mu.Unlock()
	return n, err
}

// Write writes data to the stream.
func (ms *ManagedStream) Write(p []byte) (int, error) {
	n, err := ms.stream.Write(p)
	ms.mu.Lock()
	ms.bytesWrite += int64(n)
	ms.lastActive = time.Now()
	ms.mu.Unlock()
	return n, err
}

// Close closes the stream.
func (ms *ManagedStream) Close() error {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	if ms.closed {
		return nil
	}
	ms.closed = true
	return ms.stream.Close()
}

// Type returns the stream type.
func (ms *ManagedStream) Type() StreamType {
	return ms.streamType
}

// ConnID returns the connection ID.
func (ms *ManagedStream) ConnID() string {
	return ms.connID
}

// Stats returns read/write byte counts.
func (ms *ManagedStream) Stats() (read, written int64) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	return ms.bytesRead, ms.bytesWrite
}

// IdleDuration returns how long the stream has been idle.
func (ms *ManagedStream) IdleDuration() time.Duration {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	return time.Since(ms.lastActive)
}

// StreamManager tracks active streams across connections.
type StreamManager struct {
	mu      sync.RWMutex
	streams map[string]*ManagedStream // streamID -> stream
	logger  *zap.Logger
}

// NewStreamManager creates a new StreamManager.
func NewStreamManager(logger *zap.Logger) *StreamManager {
	return &StreamManager{
		streams: make(map[string]*ManagedStream),
		logger:  logger.Named("stream-mgr"),
	}
}

// Register adds a stream to the manager.
func (sm *StreamManager) Register(id string, stream *ManagedStream) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.streams[id] = stream
	sm.logger.Debug("stream registered", zap.String("id", id))
}

// Unregister removes a stream from the manager.
func (sm *StreamManager) Unregister(id string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	delete(sm.streams, id)
	sm.logger.Debug("stream unregistered", zap.String("id", id))
}

// Get returns a stream by ID.
func (sm *StreamManager) Get(id string) (*ManagedStream, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	s, ok := sm.streams[id]
	return s, ok
}

// CloseIdle closes streams that have been idle for longer than the given duration.
func (sm *StreamManager) CloseIdle(maxIdle time.Duration) int {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	closed := 0
	for id, stream := range sm.streams {
		if stream.IdleDuration() > maxIdle {
			stream.Close()
			delete(sm.streams, id)
			closed++
		}
	}

	if closed > 0 {
		sm.logger.Info("closed idle streams", zap.Int("count", closed))
	}
	return closed
}

// ActiveCount returns the number of active streams.
func (sm *StreamManager) ActiveCount() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return len(sm.streams)
}

// ioCopy copies data between two io.ReadWriteClosers.
func ioCopy(dst io.Writer, src io.Reader) (int64, error) {
	return io.Copy(dst, src)
}

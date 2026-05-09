package quic

import (
	"encoding/binary"
	"fmt"
	"io"

	"github.com/quic-go/quic-go"
	"go.uber.org/zap"
)

// RelayHeader identifies the relay session in the stream.
type RelayHeader struct {
	SourceDeviceID int64
	TargetDeviceID int64
	RuleID         int64
}

// RelayForwarder handles relay traffic forwarding between two QUIC streams.
type RelayForwarder struct {
	logger *zap.Logger
}

// NewRelayForwarder creates a new RelayForwarder.
func NewRelayForwarder(logger *zap.Logger) *RelayForwarder {
	return &RelayForwarder{
		logger: logger.Named("relay-forwarder"),
	}
}

// WriteRelayHeader writes a relay header to the stream.
func (rf *RelayForwarder) WriteRelayHeader(stream quic.Stream, header *RelayHeader) error {
	// Write header: sourceDeviceID(8) + targetDeviceID(8) + ruleID(8) = 24 bytes
	buf := make([]byte, 24)
	binary.BigEndian.PutUint64(buf[0:8], uint64(header.SourceDeviceID))
	binary.BigEndian.PutUint64(buf[8:16], uint64(header.TargetDeviceID))
	binary.BigEndian.PutUint64(buf[16:24], uint64(header.RuleID))

	if _, err := stream.Write(buf); err != nil {
		return fmt.Errorf("write relay header: %w", err)
	}
	return nil
}

// ReadRelayHeader reads a relay header from the stream.
func (rf *RelayForwarder) ReadRelayHeader(stream quic.Stream) (*RelayHeader, error) {
	buf := make([]byte, 24)
	if _, err := io.ReadFull(stream, buf); err != nil {
		return nil, fmt.Errorf("read relay header: %w", err)
	}

	return &RelayHeader{
		SourceDeviceID: int64(binary.BigEndian.Uint64(buf[0:8])),
		TargetDeviceID: int64(binary.BigEndian.Uint64(buf[8:16])),
		RuleID:         int64(binary.BigEndian.Uint64(buf[16:24])),
	}, nil
}

// Forward relays data between two QUIC streams bidirectionally.
func (rf *RelayForwarder) Forward(streamA, streamB quic.Stream) {
	rf.logger.Info("relay forwarding started")

	// Use channels to coordinate goroutines.
	done := make(chan struct{}, 2)

	// A -> B
	go func() {
		defer func() { done <- struct{}{} }()
		n, err := io.Copy(streamB, streamA)
		rf.logger.Debug("A->B relay ended", zap.Int64("bytes", n), zap.Error(err))
		streamB.Close()
	}()

	// B -> A
	go func() {
		defer func() { done <- struct{}{} }()
		n, err := io.Copy(streamA, streamB)
		rf.logger.Debug("B->A relay ended", zap.Int64("bytes", n), zap.Error(err))
		streamA.Close()
	}()

	// Wait for both directions to complete.
	<-done
	<-done

	rf.logger.Info("relay forwarding completed")
}

// ForwardWithLimit relays data between two QUIC streams with bandwidth limiting.
func (rf *RelayForwarder) ForwardWithLimit(streamA, streamB quic.Stream, bytesPerSec int64) {
	// TODO: Implement bandwidth-limited forwarding using token bucket.
	// For now, just forward without limits.
	rf.Forward(streamA, streamB)
}

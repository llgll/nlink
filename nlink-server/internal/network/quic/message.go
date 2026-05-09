package quic

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"

	"github.com/nlink/nlink-server/internal/network/protocol"
)

// MessageCodec handles encoding and decoding of messages over QUIC streams.
type MessageCodec struct{}

// NewMessageCodec creates a new MessageCodec.
func NewMessageCodec() *MessageCodec {
	return &MessageCodec{}
}

// WriteMessage writes a protocol message to the writer using length-prefixed JSON.
func (mc *MessageCodec) WriteMessage(w io.Writer, msg *protocol.Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	// Write length prefix (4 bytes, big endian).
	lengthBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthBuf, uint32(len(data)))
	if _, err := w.Write(lengthBuf); err != nil {
		return fmt.Errorf("write length prefix: %w", err)
	}

	// Write JSON payload.
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("write message payload: %w", err)
	}

	return nil
}

// ReadMessage reads a protocol message from the reader using length-prefixed JSON.
func (mc *MessageCodec) ReadMessage(r io.Reader) (*protocol.Message, error) {
	// Read length prefix (4 bytes, big endian).
	lengthBuf := make([]byte, 4)
	if _, err := io.ReadFull(r, lengthBuf); err != nil {
		return nil, fmt.Errorf("read length prefix: %w", err)
	}

	length := binary.BigEndian.Uint32(lengthBuf)
	if length > 1024*1024 { // 1MB max message size.
		return nil, fmt.Errorf("message too large: %d bytes", length)
	}

	// Read JSON payload.
	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, fmt.Errorf("read message payload: %w", err)
	}

	var msg protocol.Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("unmarshal message: %w", err)
	}

	return &msg, nil
}

// WriteRaw writes raw bytes to the writer using length prefix.
func (mc *MessageCodec) WriteRaw(w io.Writer, data []byte) error {
	lengthBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthBuf, uint32(len(data)))
	if _, err := w.Write(lengthBuf); err != nil {
		return fmt.Errorf("write length prefix: %w", err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("write data: %w", err)
	}
	return nil
}

// ReadRaw reads raw bytes from the reader using length prefix.
func (mc *MessageCodec) ReadRaw(r io.Reader) ([]byte, error) {
	lengthBuf := make([]byte, 4)
	if _, err := io.ReadFull(r, lengthBuf); err != nil {
		return nil, fmt.Errorf("read length prefix: %w", err)
	}

	length := binary.BigEndian.Uint32(lengthBuf)
	if length > 10*1024*1024 { // 10MB max.
		return nil, fmt.Errorf("data too large: %d bytes", length)
	}

	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, fmt.Errorf("read data: %w", err)
	}

	return data, nil
}

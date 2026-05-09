package protocol

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
)

// Codec defines the interface for encoding and decoding protocol messages.
type Codec interface {
	// Encode writes a message to the writer.
	Encode(w io.Writer, msg *Message) error
	// Decode reads a message from the reader.
	Decode(r io.Reader) (*Message, error)
}

// JSONCodec implements Codec using JSON encoding.
type JSONCodec struct{}

// NewJSONCodec creates a new JSONCodec.
func NewJSONCodec() *JSONCodec {
	return &JSONCodec{}
}

func (c *JSONCodec) Encode(w io.Writer, msg *Message) error {
	encoder := json.NewEncoder(w)
	return encoder.Encode(msg)
}

func (c *JSONCodec) Decode(r io.Reader) (*Message, error) {
	var msg Message
	decoder := json.NewDecoder(r)
	if err := decoder.Decode(&msg); err != nil {
		return nil, fmt.Errorf("decode message: %w", err)
	}
	return &msg, nil
}

// FrameCodec implements Codec using the binary frame protocol.
type FrameCodec struct{}

// NewFrameCodec creates a new FrameCodec.
func NewFrameCodec() *FrameCodec {
	return &FrameCodec{}
}

func (c *FrameCodec) Encode(w io.Writer, msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}
	return WriteFrame(w, FrameTypeData, data)
}

func (c *FrameCodec) Decode(r io.Reader) (*Message, error) {
	_, payload, err := ReadFrame(r)
	if err != nil {
		return nil, fmt.Errorf("read frame: %w", err)
	}

	var msg Message
	if err := json.Unmarshal(payload, &msg); err != nil {
		return nil, fmt.Errorf("unmarshal message: %w", err)
	}

	return &msg, nil
}

// MarshalPayload marshals a typed payload into json.RawMessage.
func MarshalPayload(v interface{}) (json.RawMessage, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal payload: %w", err)
	}
	return json.RawMessage(data), nil
}

// UnmarshalPayload unmarshals a json.RawMessage into a typed value.
func UnmarshalPayload(raw json.RawMessage, v interface{}) error {
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}
	return nil
}

// MarshalMessage serializes a Message to length-prefixed JSON bytes,
// matching the wire format used by MessageCodec.WriteMessage.
func MarshalMessage(msg *Message) ([]byte, error) {
	data, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("marshal message: %w", err)
	}
	lengthBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthBuf, uint32(len(data)))
	return append(lengthBuf, data...), nil
}

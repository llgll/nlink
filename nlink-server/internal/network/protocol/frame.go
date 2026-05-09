package protocol

import (
	"encoding/binary"
	"fmt"
	"io"
)

// Frame magic number: 0x4E4C (NL in ASCII).
const FrameMagic uint16 = 0x4E4C

// Frame version.
const FrameVersion byte = 1

// FrameType identifies the type of data frame.
type FrameType byte

const (
	FrameTypeOpen      FrameType = 0x01
	FrameTypeOpenAck   FrameType = 0x02
	FrameTypeData      FrameType = 0x03
	FrameTypeUDPData   FrameType = 0x04
	FrameTypeClose     FrameType = 0x05
	FrameTypeHeartbeat FrameType = 0x06
)

// String returns a human-readable name for the frame type.
func (t FrameType) String() string {
	switch t {
	case FrameTypeOpen:
		return "OPEN"
	case FrameTypeOpenAck:
		return "OPEN_ACK"
	case FrameTypeData:
		return "DATA"
	case FrameTypeUDPData:
		return "UDP_DATA"
	case FrameTypeClose:
		return "CLOSE"
	case FrameTypeHeartbeat:
		return "HEARTBEAT"
	default:
		return "UNKNOWN"
	}
}

// FrameHeader is the fixed-size header for data frames.
//
// Wire format:
//   Magic (2) | Version (1) | Type (1) | PayloadLength (4) | Payload (variable)
type FrameHeader struct {
	Magic         uint16
	Version       byte
	Type          FrameType
	PayloadLength uint32
}

// FrameHeaderSize is the size of the frame header in bytes.
const FrameHeaderSize = 8

// WriteFrame writes a complete frame (header + payload) to the writer.
func WriteFrame(w io.Writer, frameType FrameType, payload []byte) error {
	header := make([]byte, FrameHeaderSize)
	binary.BigEndian.PutUint16(header[0:2], FrameMagic)
	header[2] = FrameVersion
	header[3] = byte(frameType)
	binary.BigEndian.PutUint32(header[4:8], uint32(len(payload)))

	if _, err := w.Write(header); err != nil {
		return fmt.Errorf("write frame header: %w", err)
	}

	if len(payload) > 0 {
		if _, err := w.Write(payload); err != nil {
			return fmt.Errorf("write frame payload: %w", err)
		}
	}

	return nil
}

// ReadFrame reads a complete frame from the reader.
func ReadFrame(r io.Reader) (*FrameHeader, []byte, error) {
	header := make([]byte, FrameHeaderSize)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, nil, fmt.Errorf("read frame header: %w", err)
	}

	frame := &FrameHeader{
		Magic:         binary.BigEndian.Uint16(header[0:2]),
		Version:       header[2],
		Type:          FrameType(header[3]),
		PayloadLength: binary.BigEndian.Uint32(header[4:8]),
	}

	if frame.Magic != FrameMagic {
		return nil, nil, fmt.Errorf("invalid frame magic: 0x%04X (expected 0x%04X)", frame.Magic, FrameMagic)
	}

	if frame.Version != FrameVersion {
		return nil, nil, fmt.Errorf("unsupported frame version: %d", frame.Version)
	}

	var payload []byte
	if frame.PayloadLength > 0 {
		payload = make([]byte, frame.PayloadLength)
		if _, err := io.ReadFull(r, payload); err != nil {
			return nil, nil, fmt.Errorf("read frame payload: %w", err)
		}
	}

	return frame, payload, nil
}

// OpenPayload is the payload for OPEN frames.
type OpenPayload struct {
	TargetAddr string `json:"target_addr"` // host:port on target device
	RuleID     int64  `json:"rule_id"`
}

// OpenAckPayload is the payload for OPEN_ACK frames.
type OpenAckPayload struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// DataPayload wraps raw data for DATA frames.
type DataPayload struct {
	Data []byte
}

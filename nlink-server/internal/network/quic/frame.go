package quic

import (
	"encoding/binary"
	"fmt"
	"io"
)

// FrameType 帧类型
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
func (ft FrameType) String() string {
	switch ft {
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
		return fmt.Sprintf("UNKNOWN(0x%02X)", byte(ft))
	}
}

// OpenFrame represents the parsed content of an OPEN frame.
type OpenFrame struct {
	TargetDeviceID int64
	TargetPort     uint16
}

// Frame header layout:
//
//	[1 byte: frame_type] [4 bytes: payload_length (big endian)] [N bytes: payload]
//
// This allows reliable framing over QUIC byte streams.
const frameHeaderSize = 5

// MaxFramePayloadSize is the maximum allowed frame payload size (10 MB).
const MaxFramePayloadSize = 10 * 1024 * 1024

// WriteFrame writes a complete frame (type + length + payload) to the writer.
func WriteFrame(w io.Writer, frameType FrameType, payload []byte) error {
	buf := make([]byte, frameHeaderSize+len(payload))
	buf[0] = byte(frameType)
	binary.BigEndian.PutUint32(buf[1:frameHeaderSize], uint32(len(payload)))
	copy(buf[frameHeaderSize:], payload)

	_, err := w.Write(buf)
	if err != nil {
		return fmt.Errorf("write frame %s: %w", frameType, err)
	}
	return nil
}

// ReadFrame reads a complete frame from the reader, returning the frame type and payload.
func ReadFrame(r io.Reader) (FrameType, []byte, error) {
	// Read frame header: type (1 byte) + payload length (4 bytes).
	headerBuf := make([]byte, frameHeaderSize)
	if _, err := io.ReadFull(r, headerBuf); err != nil {
		return 0, nil, fmt.Errorf("read frame header: %w", err)
	}

	frameType := FrameType(headerBuf[0])
	payloadLen := binary.BigEndian.Uint32(headerBuf[1:frameHeaderSize])

	if payloadLen > MaxFramePayloadSize {
		return 0, nil, fmt.Errorf("frame %s payload too large: %d bytes (max %d)", frameType, payloadLen, MaxFramePayloadSize)
	}

	// Read payload (if any).
	var payload []byte
	if payloadLen > 0 {
		payload = make([]byte, payloadLen)
		if _, err := io.ReadFull(r, payload); err != nil {
			return 0, nil, fmt.Errorf("read frame %s payload (%d bytes): %w", frameType, payloadLen, err)
		}
	}

	return frameType, payload, nil
}

// EncodeOpenFrame encodes an OPEN frame payload.
//
// Layout: [8 bytes: target_device_id (big endian)] [2 bytes: target_port (big endian)]
func EncodeOpenFrame(targetDeviceID int64, targetPort uint16) []byte {
	payload := make([]byte, 10)
	binary.BigEndian.PutUint64(payload[0:8], uint64(targetDeviceID))
	binary.BigEndian.PutUint16(payload[8:10], targetPort)
	return payload
}

// DecodeOpenFrame decodes an OPEN frame payload into an OpenFrame struct.
func DecodeOpenFrame(payload []byte) (*OpenFrame, error) {
	if len(payload) < 10 {
		return nil, fmt.Errorf("open frame payload too short: %d bytes (need 10)", len(payload))
	}
	return &OpenFrame{
		TargetDeviceID: int64(binary.BigEndian.Uint64(payload[0:8])),
		TargetPort:     binary.BigEndian.Uint16(payload[8:10]),
	}, nil
}

// RelayFrames reads frames from src and writes them to dst, handling DATA, UDP_DATA, CLOSE,
// and HEARTBEAT frames. Returns when a CLOSE frame is received or an error occurs.
// This is used for server-side relay of port forwarding data channels.
func RelayFrames(dst io.Writer, src io.Reader) error {
	for {
		frameType, payload, err := ReadFrame(src)
		if err != nil {
			return fmt.Errorf("read relay frame: %w", err)
		}

		switch frameType {
		case FrameTypeData, FrameTypeUDPData, FrameTypeHeartbeat:
			// Forward DATA / UDP_DATA / HEARTBEAT frames as-is.
			if err := WriteFrame(dst, frameType, payload); err != nil {
				return fmt.Errorf("write relay frame %s: %w", frameType, err)
			}
		case FrameTypeClose:
			// Forward CLOSE frame and stop.
			_ = WriteFrame(dst, FrameTypeClose, nil)
			return nil
		default:
			return fmt.Errorf("unexpected frame type in relay: %s", frameType)
		}
	}
}

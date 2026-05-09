package quic

import (
	"encoding/binary"
	"fmt"
	"net"
	"time"

	"go.uber.org/zap"
)

// HolePunchMagic is the magic number identifying hole punch packets: 0x4E4C (NL).
const HolePunchMagic uint16 = 0x4E4C

// HolePunchPacket is a UDP packet used for hole punching.
//
// Wire format:
//   Magic (2) | DeviceID (8) | Timestamp (8) | Sequence (4) = 22 bytes
type HolePunchPacket struct {
	DeviceID  int64
	Timestamp int64
	Sequence  int32
}

// HolePunchPacketSize is the size of a hole punch packet in bytes.
const HolePunchPacketSize = 22

// HolePuncher handles UDP hole punching using the QUIC server's UDP port.
type HolePuncher struct {
	conn      *net.UDPConn // Reuses the QUIC server's UDP port.
	logger    *zap.Logger
}

// NewHolePuncher creates a new HolePuncher.
func NewHolePuncher(conn *net.UDPConn, logger *zap.Logger) *HolePuncher {
	return &HolePuncher{
		conn:   conn,
		logger: logger.Named("hole-punch"),
	}
}

// EncodePacket encodes a HolePunchPacket into bytes.
func EncodePacket(pkt *HolePunchPacket) []byte {
	buf := make([]byte, HolePunchPacketSize)
	binary.BigEndian.PutUint16(buf[0:2], HolePunchMagic)
	binary.BigEndian.PutUint64(buf[2:10], uint64(pkt.DeviceID))
	binary.BigEndian.PutUint64(buf[10:18], uint64(pkt.Timestamp))
	binary.BigEndian.PutUint32(buf[18:22], uint32(pkt.Sequence))
	return buf
}

// DecodePacket decodes bytes into a HolePunchPacket.
func DecodePacket(data []byte) (*HolePunchPacket, error) {
	if len(data) < HolePunchPacketSize {
		return nil, fmt.Errorf("packet too short: %d bytes", len(data))
	}

	magic := binary.BigEndian.Uint16(data[0:2])
	if magic != HolePunchMagic {
		return nil, fmt.Errorf("invalid magic: 0x%04X (expected 0x%04X)", magic, HolePunchMagic)
	}

	return &HolePunchPacket{
		DeviceID:  int64(binary.BigEndian.Uint64(data[2:10])),
		Timestamp: int64(binary.BigEndian.Uint64(data[10:18])),
		Sequence:  int32(binary.BigEndian.Uint32(data[18:22])),
	}, nil
}

// IsHolePunchPacket checks if a UDP packet is a hole punch packet.
func IsHolePunchPacket(data []byte) bool {
	if len(data) < 2 {
		return false
	}
	return binary.BigEndian.Uint16(data[0:2]) == HolePunchMagic
}

// SendPunch sends hole punch packets to the target address.
func (hp *HolePuncher) SendPunch(deviceID int64, targetAddr *net.UDPAddr, count int, interval time.Duration) error {
	hp.logger.Info("sending hole punch packets",
		zap.Int64("deviceID", deviceID),
		zap.String("target", targetAddr.String()),
		zap.Int("count", count),
	)

	for i := 0; i < count; i++ {
		pkt := &HolePunchPacket{
			DeviceID:  deviceID,
			Timestamp: time.Now().UnixMilli(),
			Sequence:  int32(i),
		}

		data := EncodePacket(pkt)
		if _, err := hp.conn.WriteToUDP(data, targetAddr); err != nil {
			return fmt.Errorf("send punch packet %d: %w", i, err)
		}

		if i < count-1 {
			time.Sleep(interval)
		}
	}

	return nil
}

// WaitForResponse waits for a hole punch response packet.
func (hp *HolePuncher) WaitForResponse(timeout time.Duration) (*HolePunchPacket, *net.UDPAddr, error) {
	_ = hp.conn.SetReadDeadline(time.Now().Add(timeout))

	buf := make([]byte, 1024)
	n, addr, err := hp.conn.ReadFromUDP(buf)
	if err != nil {
		return nil, nil, fmt.Errorf("read punch response: %w", err)
	}

	if !IsHolePunchPacket(buf[:n]) {
		return nil, nil, fmt.Errorf("not a hole punch packet")
	}

	pkt, err := DecodePacket(buf[:n])
	if err != nil {
		return nil, nil, fmt.Errorf("decode punch packet: %w", err)
	}

	hp.logger.Info("hole punch response received",
		zap.Int64("remoteDeviceID", pkt.DeviceID),
		zap.String("remoteAddr", addr.String()),
	)

	return pkt, addr, nil
}

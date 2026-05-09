package nat

import (
	"encoding/binary"
	"fmt"
	"net"
	"time"

	"go.uber.org/zap"
)

// STUN message types (RFC 5389).
const (
	STUNBindingRequest  uint16 = 0x0001
	STUNBindingResponse uint16 = 0x0101
	STUNMagicCookie     uint32 = 0x2112A442
)

// STUN attribute types.
const (
	STUNAttrMappedAddress    uint16 = 0x0001
	STUNAttrXORMappedAddress uint16 = 0x0020
	STUNAttrResponseOrigin   uint16 = 0x802b
	STUNAttrOtherAddress     uint16 = 0x802c
)

// STUNHelper provides STUN protocol utilities.
type STUNHelper struct {
	logger *zap.Logger
}

// NewSTUNHelper creates a new STUNHelper.
func NewSTUNHelper(logger *zap.Logger) *STUNHelper {
	return &STUNHelper{logger: logger.Named("stun")}
}

// BindingRequest sends a STUN binding request and returns the mapped address.
func (s *STUNHelper) BindingRequest(conn *net.UDPConn, serverAddr string) (*net.UDPAddr, error) {
	// Build binding request.
	msg := s.buildBindingRequest()

	// Resolve server address.
	udpAddr, err := net.ResolveUDPAddr("udp", serverAddr)
	if err != nil {
		return nil, fmt.Errorf("resolve STUN server: %w", err)
	}

	// Send request.
	_, err = conn.WriteToUDP(msg, udpAddr)
	if err != nil {
		return nil, fmt.Errorf("send STUN request: %w", err)
	}

	// Read response with timeout.
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	buf := make([]byte, 1024)
	n, _, err := conn.ReadFromUDP(buf)
	if err != nil {
		return nil, fmt.Errorf("read STUN response: %w", err)
	}

	// Parse response.
	return s.parseBindingResponse(buf[:n])
}

// buildBindingRequest constructs a STUN binding request message.
func (s *STUNHelper) buildBindingRequest() []byte {
	msg := make([]byte, 20)

	// Message type: Binding Request.
	binary.BigEndian.PutUint16(msg[0:2], STUNBindingRequest)
	// Message length: 0 (no attributes).
	binary.BigEndian.PutUint16(msg[2:4], 0)
	// Magic cookie.
	binary.BigEndian.PutUint32(msg[4:8], STUNMagicCookie)
	// Transaction ID (12 bytes, random).
	for i := 8; i < 20; i++ {
		msg[i] = byte(i) // TODO: Use crypto/rand for real random.
	}

	return msg
}

// parseBindingResponse extracts the mapped address from a STUN response.
func (s *STUNHelper) parseBindingResponse(data []byte) (*net.UDPAddr, error) {
	if len(data) < 20 {
		return nil, fmt.Errorf("STUN response too short: %d bytes", len(data))
	}

	// Verify magic cookie.
	cookie := binary.BigEndian.Uint32(data[4:8])
	if cookie != STUNMagicCookie {
		return nil, fmt.Errorf("invalid STUN magic cookie: 0x%08x", cookie)
	}

	// Parse attributes.
	msgLen := int(binary.BigEndian.Uint16(data[2:4]))
	offset := 20
	for offset < 20+msgLen && offset+4 <= len(data) {
		attrType := binary.BigEndian.Uint16(data[offset : offset+2])
		attrLen := int(binary.BigEndian.Uint16(data[offset+2 : offset+4]))

		if offset+4+attrLen > len(data) {
			break
		}

		attrData := data[offset+4 : offset+4+attrLen]

		switch attrType {
		case STUNAttrXORMappedAddress:
			return s.parseXORAddress(attrData)
		case STUNAttrMappedAddress:
			return s.parseAddress(attrData)
		}

		offset += 4 + attrLen
		// Align to 4-byte boundary.
		if attrLen%4 != 0 {
			offset += 4 - (attrLen % 4)
		}
	}

	return nil, fmt.Errorf("no mapped address in STUN response")
}

// parseAddress parses a MAPPED-ADDRESS attribute.
func (s *STUNHelper) parseAddress(data []byte) (*net.UDPAddr, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("address attribute too short")
	}
	// Family is at byte 1.
	family := data[1]
	if family != 0x01 { // IPv4
		return nil, fmt.Errorf("unsupported address family: %d", family)
	}
	port := int(binary.BigEndian.Uint16(data[2:4]))
	ip := net.IPv4(data[4], data[5], data[6], data[7])
	return &net.UDPAddr{IP: ip, Port: port}, nil
}

// parseXORAddress parses an XOR-MAPPED-ADDRESS attribute.
func (s *STUNHelper) parseXORAddress(data []byte) (*net.UDPAddr, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("XOR address attribute too short")
	}
	family := data[1]
	if family != 0x01 {
		return nil, fmt.Errorf("unsupported address family: %d", family)
	}
	// XOR port with magic cookie.
	xorPort := binary.BigEndian.Uint16(data[2:4])
	port := int(xorPort ^ uint16(STUNMagicCookie>>16))
	// XOR IP with magic cookie.
	ip := make(net.IP, 4)
	for i := 0; i < 4; i++ {
		ip[i] = data[4+i] ^ byte(STUNMagicCookie>>(8*(3-i)))
	}
	return &net.UDPAddr{IP: ip, Port: port}, nil
}

package nat

import (
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

// STUN消息类型
const (
	stunBindingRequest  = 0x0001
	stunBindingResponse = 0x0101
)

// STUN属性类型
const (
	stunAttrMappedAddress    = 0x0001
	stunAttrXorMappedAddress = 0x0020
)

// STUNClient STUN协议客户端
type STUNClient struct {
	server  string
	timeout time.Duration
}

// NewSTUNClient 创建STUN客户端
func NewSTUNClient(server string, timeout time.Duration) *STUNClient {
	return &STUNClient{
		server:  server,
		timeout: timeout,
	}
}

// STUNResult STUN探测结果
type STUNResult struct {
	PublicIP   net.IP
	PublicPort int
}

// Bind 发送STUN绑定请求
func (c *STUNClient) Bind() (*STUNResult, error) {
	conn, err := net.DialTimeout("udp", c.server, c.timeout)
	if err != nil {
		return nil, fmt.Errorf("connect STUN server failed: %w", err)
	}
	defer conn.Close()

	// 构建STUN绑定请求
	msg := buildBindingRequest()
	if _, err := conn.Write(msg); err != nil {
		return nil, fmt.Errorf("send STUN request failed: %w", err)
	}

	conn.SetReadDeadline(time.Now().Add(c.timeout))
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, fmt.Errorf("read STUN response failed: %w", err)
	}

	return parseBindingResponse(buf[:n])
}

func buildBindingRequest() []byte {
	msg := make([]byte, 20)
	binary.BigEndian.PutUint16(msg[0:2], stunBindingRequest)
	binary.BigEndian.PutUint16(msg[2:4], 0)             // length
	binary.BigEndian.PutUint32(msg[4:8], 0x2112A442)    // magic cookie
	// Transaction ID (12 bytes)
	for i := 8; i < 20; i++ {
		msg[i] = byte(i)
	}
	return msg
}

func parseBindingResponse(data []byte) (*STUNResult, error) {
	if len(data) < 20 {
		return nil, fmt.Errorf("response too short")
	}
	msgType := binary.BigEndian.Uint16(data[0:2])
	if msgType != stunBindingResponse {
		return nil, fmt.Errorf("unexpected message type: %d", msgType)
	}

	// 解析属性
	offset := 20
	for offset < len(data) {
		if offset+4 > len(data) {
			break
		}
		attrType := binary.BigEndian.Uint16(data[offset : offset+2])
		attrLen := binary.BigEndian.Uint16(data[offset+2 : offset+4])

		if attrType == stunAttrXorMappedAddress && attrLen >= 8 {
			ip := net.IP(make([]byte, 4))
			copy(ip, data[offset+8:offset+12])
			ip[0] ^= 0x21
			ip[1] ^= 0x12
			ip[2] ^= 0xA4
			ip[3] ^= 0x42
			port := int(binary.BigEndian.Uint16(data[offset+6:offset+8])) ^ 0x2112
			return &STUNResult{PublicIP: ip, PublicPort: port}, nil
		}

		offset += 4 + int(attrLen)
		if attrLen%4 != 0 {
			offset += 4 - int(attrLen)%4
		}
	}

	return nil, fmt.Errorf("mapped address not found")
}

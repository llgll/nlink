package tun

import (
	"encoding/binary"
	"net"
)

// ParseIPv4Packet 解析IPv4数据包
func ParseIPv4Packet(data []byte) (srcIP, dstIP net.IP, protocol uint8, payload []byte) {
	if len(data) < 20 {
		return nil, nil, 0, nil
	}
	version := data[0] >> 4
	if version != 4 {
		return nil, nil, 0, nil
	}
	headerLen := int(data[0]&0x0F) * 4
	srcIP = net.IP(data[12:16])
	dstIP = net.IP(data[16:20])
	protocol = data[9]
	payload = data[headerLen:]
	return
}

// BuildIPv4Packet 构建IPv4数据包
func BuildIPv4Packet(srcIP, dstIP net.IP, protocol uint8, payload []byte) []byte {
	totalLen := 20 + len(payload)
	packet := make([]byte, totalLen)

	// Version + IHL
	packet[0] = 0x45
	// Total Length
	binary.BigEndian.PutUint16(packet[2:4], uint16(totalLen))
	// TTL
	packet[8] = 64
	// Protocol
	packet[9] = protocol
	// Source IP
	copy(packet[12:16], srcIP.To4())
	// Destination IP
	copy(packet[16:20], dstIP.To4())
	// Payload
	copy(packet[20:], payload)

	// 计算校验和
	checksum := calculateChecksum(packet[:20])
	binary.BigEndian.PutUint16(packet[10:12], checksum)

	return packet
}

func calculateChecksum(data []byte) uint16 {
	var sum uint32
	for i := 0; i < len(data)-1; i += 2 {
		sum += uint32(binary.BigEndian.Uint16(data[i : i+2]))
	}
	if len(data)%2 == 1 {
		sum += uint32(data[len(data)-1]) << 8
	}
	for sum>>16 != 0 {
		sum = (sum & 0xFFFF) + (sum >> 16)
	}
	return ^uint16(sum)
}

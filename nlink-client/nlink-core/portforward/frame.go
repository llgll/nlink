package portforward

import (
	"encoding/binary"
	"fmt"
	"io"
)

// FrameType 帧类型
type FrameType byte

const (
	FrameTypeOpen      FrameType = 0x01 // 请求建立连接
	FrameTypeOpenAck   FrameType = 0x02 // 确认连接建立
	FrameTypeData      FrameType = 0x03 // TCP 数据传输
	FrameTypeUDPData   FrameType = 0x04 // UDP 数据报传输
	FrameTypeClose     FrameType = 0x05 // 连接关闭
	FrameTypeHeartbeat FrameType = 0x06 // 心跳
)

// String 帧类型名称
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
		return fmt.Sprintf("UNKNOWN(0x%02x)", byte(ft))
	}
}

// OpenFrame OPEN 帧负载
type OpenFrame struct {
	TargetDeviceID int64
	TargetPort     uint16
}

// WriteFrame 写入帧到连接
// 帧格式: [1 byte: frame_type] [N bytes: payload]
func WriteFrame(w io.Writer, frameType FrameType, payload []byte) error {
	buf := make([]byte, 1+len(payload))
	buf[0] = byte(frameType)
	copy(buf[1:], payload)
	_, err := w.Write(buf)
	return err
}

// ReadFrame 从连接读取帧
// 返回帧类型和负载数据
func ReadFrame(r io.Reader) (FrameType, []byte, error) {
	// 读取帧类型（1字节）
	typeBuf := make([]byte, 1)
	if _, err := io.ReadFull(r, typeBuf); err != nil {
		return 0, nil, fmt.Errorf("读取帧类型失败: %w", err)
	}
	frameType := FrameType(typeBuf[0])

	// 读取负载（尽可能读取）
	payload := make([]byte, 4096)
	n, err := r.Read(payload)
	if err != nil && err != io.EOF {
		return 0, nil, fmt.Errorf("读取帧数据失败: %w", err)
	}
	return frameType, payload[:n], nil
}

// EncodeOpenFrame 编码 OPEN 帧负载
// 格式: [8 bytes: target_device_id (big endian)] [2 bytes: target_port (big endian)]
func EncodeOpenFrame(targetDeviceID int64, targetPort uint16) []byte {
	payload := make([]byte, 10)
	binary.BigEndian.PutUint64(payload[0:8], uint64(targetDeviceID))
	binary.BigEndian.PutUint16(payload[8:10], targetPort)
	return payload
}

// DecodeOpenFrame 解码 OPEN 帧负载
func DecodeOpenFrame(payload []byte) (*OpenFrame, error) {
	if len(payload) < 10 {
		return nil, fmt.Errorf("OPEN 帧数据过短: %d 字节 (需要 10)", len(payload))
	}
	return &OpenFrame{
		TargetDeviceID: int64(binary.BigEndian.Uint64(payload[0:8])),
		TargetPort:     binary.BigEndian.Uint16(payload[8:10]),
	}, nil
}

// EncodeDataFrame 编码 DATA 帧负载（直接透传 TCP 数据）
func EncodeDataFrame(data []byte) []byte {
	return data
}

// EncodeUDPDataFrame 编码 UDP_DATA 帧负载
// 格式: [2 bytes: data_length (big endian)] [N bytes: data]
func EncodeUDPDataFrame(data []byte) []byte {
	payload := make([]byte, 2+len(data))
	binary.BigEndian.PutUint16(payload[0:2], uint16(len(data)))
	copy(payload[2:], data)
	return payload
}

// DecodeUDPDataFrame 解码 UDP_DATA 帧负载
func DecodeUDPDataFrame(payload []byte) ([]byte, error) {
	if len(payload) < 2 {
		return nil, fmt.Errorf("UDP 数据帧过短: %d 字节", len(payload))
	}
	dataLen := binary.BigEndian.Uint16(payload[0:2])
	if int(dataLen) > len(payload)-2 {
		return nil, fmt.Errorf("UDP 数据长度不匹配: 声明 %d，可用 %d", dataLen, len(payload)-2)
	}
	return payload[2 : 2+dataLen], nil
}

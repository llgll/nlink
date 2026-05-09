package protocol

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Encode 编码消息为JSON字节
func Encode(msg *Message) ([]byte, error) {
	return json.Marshal(msg)
}

// Decode 解码JSON字节为消息
func Decode(data []byte) (*Message, error) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("decode message failed: %w", err)
	}
	return &msg, nil
}

// EncodeWithLength 带长度前缀的编码（用于TCP流）
func EncodeWithLength(msg *Message) ([]byte, error) {
	data, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	// 4字节长度前缀
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(data)))
	return append(length, data...), nil
}

// DecodeWithLength 带长度前缀的解码
func DecodeWithLength(data []byte) (*Message, int, error) {
	if len(data) < 4 {
		return nil, 0, fmt.Errorf("data too short")
	}
	length := binary.BigEndian.Uint32(data[:4])
	if uint32(len(data)) < 4+length {
		return nil, 0, fmt.Errorf("incomplete message")
	}
	msg, err := Decode(data[4 : 4+length])
	return msg, int(4 + length), err
}

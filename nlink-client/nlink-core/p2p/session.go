package p2p

import (
	"net"
	"time"
)

// Session P2P会话
type Session struct {
	DeviceID    string
	RemoteIP    string
	RemotePort  int
	ConnType    string // "udp", "tcp", "relay"
	Conn        net.Conn
	Established bool
	CreatedAt   time.Time
	LastActive  time.Time
}

// NewSession 创建新会话
func NewSession(deviceID string) *Session {
	now := time.Now()
	return &Session{
		DeviceID:   deviceID,
		CreatedAt:  now,
		LastActive: now,
	}
}

// Send 发送数据
func (s *Session) Send(data []byte) error {
	if s.Conn == nil {
		return nil
	}
	_, err := s.Conn.Write(data)
	if err == nil {
		s.LastActive = time.Now()
	}
	return err
}

// Receive 接收数据
func (s *Session) Receive(buf []byte) (int, error) {
	if s.Conn == nil {
		return 0, nil
	}
	n, err := s.Conn.Read(buf)
	if err == nil {
		s.LastActive = time.Now()
	}
	return n, err
}

// Close 关闭会话
func (s *Session) Close() error {
	if s.Conn != nil {
		return s.Conn.Close()
	}
	return nil
}

// IsAlive 会话是否存活
func (s *Session) IsAlive() bool {
	return s.Established && s.Conn != nil
}

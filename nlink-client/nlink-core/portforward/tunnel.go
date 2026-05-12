package portforward

import (
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/nlink/core/logger"
)

// StreamOpener 创建新的双向数据流
// 用于 QUIC 多路复用：一条隧道连接上打开多个独立流
type StreamOpener interface {
	OpenStream() (io.ReadWriteCloser, error)
}

// Tunnel P2P隧道
// 同一目标设备共享一条隧道，多条端口转发规则复用
type Tunnel struct {
	TargetDeviceCode string // 目标设备业务 Code（用于查找）
	TargetDeviceID   int64  // 目标设备内部 ID（用于帧协议）
	ConnType         string // "p2p", "relay"
	Established      bool
	Conn             net.Conn     // 底层连接（relay 模式下的 TCP 连接等）
	streamOpener     StreamOpener // QUIC 流打开器（P2P 模式使用）
	CreatedAt        time.Time
	LastActive       time.Time
	mu               sync.RWMutex
	stopCh           chan struct{}
}

// NewTunnel 创建隧道
func NewTunnel(targetDeviceCode string) *Tunnel {
	now := time.Now()
	return &Tunnel{
		TargetDeviceCode: targetDeviceCode,
		CreatedAt:        now,
		LastActive:       now,
		stopCh:           make(chan struct{}),
	}
}

// SetEstablished 标记隧道已建立
func (t *Tunnel) SetEstablished(connType string, conn net.Conn) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Established = true
	t.ConnType = connType
	t.Conn = conn
	t.LastActive = time.Now()
	logger.Infof("隧道已建立: %s (%s)", t.TargetDeviceCode, connType)
}

// SetStreamOpener 设置 QUIC 流打开器
func (t *Tunnel) SetStreamOpener(opener StreamOpener) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.streamOpener = opener
}

// SetTargetDeviceID 设置目标设备内部 ID
func (t *Tunnel) SetTargetDeviceID(id int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.TargetDeviceID = id
}

// IsActive 隧道是否活跃
func (t *Tunnel) IsActive() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.Established
}

// GetConn 获取底层连接
func (t *Tunnel) GetConn() net.Conn {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.Conn
}

// UsesStreamOpener 是否使用 StreamOpener 模式（QUIC 多路复用）
// 调用方可据此判断 OpenDataStream 返回的流是否需要自行关闭
func (t *Tunnel) UsesStreamOpener() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.streamOpener != nil
}

// OpenDataStream 打开一个新的数据流用于端口转发
// - 如果有 StreamOpener（QUIC 模式），打开新的 QUIC Stream
// - 否则返回底层 Conn（relay/TCP 模式，注意：多连接共享时需要额外的帧复用）
func (t *Tunnel) OpenDataStream() (io.ReadWriteCloser, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if !t.Established {
		return nil, fmt.Errorf("到 %s 的隧道未建立", t.TargetDeviceCode)
	}

	// 优先使用 StreamOpener（QUIC 多路复用模式）
	if t.streamOpener != nil {
		stream, err := t.streamOpener.OpenStream()
		if err != nil {
			return nil, fmt.Errorf("打开到 %s 的 QUIC 流失败: %w", t.TargetDeviceCode, err)
		}
		return stream, nil
	}

	// 降级到底层连接（relay/TCP 模式）
	if t.Conn != nil {
		return t.Conn, nil
	}

	return nil, fmt.Errorf("隧道 %s 无可用数据流", t.TargetDeviceCode)
}

// Close 关闭隧道
func (t *Tunnel) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.Established {
		return
	}

	t.Established = false
	if t.Conn != nil {
		t.Conn.Close()
		t.Conn = nil
	}
	close(t.stopCh)
	logger.Infof("隧道已关闭: %s", t.TargetDeviceCode)
}

// UpdateActive 更新最后活跃时间
func (t *Tunnel) UpdateActive() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.LastActive = time.Now()
}

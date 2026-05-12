package portforward

import (
	"fmt"
	"io"
	"net"
	"sync"

	"github.com/nlink/core/logger"
	"github.com/nlink/core/p2p"
)

// Listener 本地端口监听器
type Listener struct {
	rule       *ForwardRule
	listener   net.Listener   // TCP 监听器
	packetConn net.PacketConn // UDP 监听器
	running    bool
	mu         sync.Mutex
	stopCh     chan struct{}

	// 用于数据转发
	tunnelMgr *Multiplexer
	pool      *p2p.Pool // 共享P2P连接池
}

// NewListener 创建监听器
func NewListener(rule *ForwardRule, tunnelMgr *Multiplexer, pool *p2p.Pool) *Listener {
	return &Listener{
		rule:      rule,
		stopCh:    make(chan struct{}),
		tunnelMgr: tunnelMgr,
		pool:      pool,
	}
}

// Start 启动监听
func (l *Listener) Start() error {
	l.mu.Lock()
	if l.running {
		l.mu.Unlock()
		return fmt.Errorf("端口 %d 的监听器已在运行", l.rule.LocalPort)
	}
	l.mu.Unlock()

	addr := fmt.Sprintf("127.0.0.1:%d", l.rule.LocalPort)

	if l.rule.Protocol == "udp" {
		return l.startUDP(addr)
	}
	return l.startTCP(addr)
}

// startTCP 启动 TCP 监听
func (l *Listener) startTCP(addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("TCP 监听 %s 失败: %w", addr, err)
	}

	l.listener = listener
	l.mu.Lock()
	l.running = true
	l.mu.Unlock()

	logger.Infof("端口转发 TCP 监听已启动: %s -> %s:%d",
		addr, l.rule.TargetDeviceCode, l.rule.TargetPort)

	go l.acceptLoop()
	return nil
}

// startUDP 启动 UDP 监听
func (l *Listener) startUDP(addr string) error {
	packetConn, err := net.ListenPacket("udp", addr)
	if err != nil {
		return fmt.Errorf("UDP 监听 %s 失败: %w", addr, err)
	}

	l.packetConn = packetConn
	l.mu.Lock()
	l.running = true
	l.mu.Unlock()

	logger.Infof("端口转发 UDP 监听已启动: %s -> %s:%d",
		addr, l.rule.TargetDeviceCode, l.rule.TargetPort)

	go l.readUDPLoop()
	return nil
}

// Stop 停止监听
func (l *Listener) Stop() error {
	l.mu.Lock()
	if !l.running {
		l.mu.Unlock()
		return nil
	}
	l.running = false
	l.mu.Unlock()

	close(l.stopCh)

	if l.listener != nil {
		return l.listener.Close()
	}
	if l.packetConn != nil {
		return l.packetConn.Close()
	}
	return nil
}

// acceptLoop TCP 连接接受循环
func (l *Listener) acceptLoop() {
	for {
		select {
		case <-l.stopCh:
			return
		default:
		}

		conn, err := l.listener.Accept()
		if err != nil {
			select {
			case <-l.stopCh:
				return
			default:
				logger.Errorf("接受连接失败: %v", err)
				continue
			}
		}

		go l.handleConnection(conn)
	}
}

// readUDPLoop UDP 数据报读取循环
func (l *Listener) readUDPLoop() {
	buf := make([]byte, 65535) // UDP 最大包大小

	for {
		select {
		case <-l.stopCh:
			return
		default:
		}

		n, remoteAddr, err := l.packetConn.ReadFrom(buf)
		if err != nil {
			select {
			case <-l.stopCh:
				return
			default:
				logger.Errorf("UDP 读取失败: %v", err)
				continue
			}
		}

		// 为每个 UDP 数据报启动处理（可以优化为按 remoteAddr 复用隧道流）
		go l.handleUDPPacket(buf[:n], remoteAddr)
	}
}

// handleConnection 处理 TCP 连接，转发到目标设备
//
// 数据流：
//
//	本地应用 → 本地监听器 → [OPEN帧] → 隧道 → 目标设备
//	本地应用 ← 本地监听器 ← [DATA帧] ← 隧道 ← 目标设备
func (l *Listener) handleConnection(conn net.Conn) {
	defer conn.Close()

	logger.Debugf("收到新 TCP 连接 %s，规则 %s", conn.RemoteAddr(), l.rule.RuleCode)

	// ── 1. 查找目标设备的隧道 ────────────────────────────────
	tunnel, ok := l.tunnelMgr.Get(l.rule.TargetDeviceCode)
	if !ok || !tunnel.IsActive() {
		logger.Warnf("规则 %s 到 %s 无活跃隧道，连接已丢弃",
			l.rule.RuleCode, l.rule.TargetDeviceCode)
		// TODO: 尝试建立连接（LAN → P2P → 中转）
		return
	}
	tunnel.UpdateActive()

	// ── 2. 在隧道上打开数据流 ────────────────────────────────
	// 每个应用连接需要独立的数据流：
	//   - QUIC 模式：每个连接对应一个 QUIC Stream
	//   - Relay/TCP 模式：共享底层连接，通过帧协议复用
	stream, err := tunnel.OpenDataStream()
	if err != nil {
		logger.Errorf("打开到 %s 的数据流失败: %v",
			l.rule.TargetDeviceCode, err)
		return
	}

	// 如果是独立的流（QUIC Stream），需要在结束时关闭
	// 通过检查隧道是否使用 StreamOpener 来判断
	shouldCloseStream := tunnel.UsesStreamOpener()
	if shouldCloseStream {
		if closer, ok := stream.(io.Closer); ok {
			defer closer.Close()
		}
	}

	// ── 3. 发送 OPEN 帧（请求建立连接）────────────────────────
	openPayload := EncodeOpenFrame(tunnel.TargetDeviceID, uint16(l.rule.TargetPort))
	if err := WriteFrame(stream, FrameTypeOpen, openPayload); err != nil {
		logger.Errorf("发送 OPEN 帧失败: %v", err)
		return
	}
	logger.Debugf("OPEN 帧已发送: 目标=%s 设备ID=%d 端口=%d",
		l.rule.TargetDeviceCode, tunnel.TargetDeviceID, l.rule.TargetPort)

	// ── 4. 等待 OPEN_ACK ─────────────────────────────────────
	frameType, _, err := ReadFrame(stream)
	if err != nil {
		logger.Errorf("读取 OPEN_ACK 失败: %v", err)
		return
	}
	if frameType != FrameTypeOpenAck {
		logger.Errorf("期望 OPEN_ACK (0x%02x)，收到 %s", FrameTypeOpenAck, frameType)
		return
	}
	logger.Debugf("收到 %s 的 OPEN_ACK，开始双向转发",
		l.rule.TargetDeviceCode)

	// ── 5. 双向数据转发 ─────────────────────────────────────
	// 应用 → 隧道（发送 DATA 帧）
	// 隧道 → 应用（接收 DATA 帧，提取负载）
	errCh := make(chan error, 2)

	go func() {
		// 应用 → 隧道：读取应用数据，封装为 DATA 帧写入隧道
		buf := make([]byte, 32*1024)
		for {
			n, readErr := conn.Read(buf)
			if n > 0 {
				data := make([]byte, n)
				copy(data, buf[:n])
				if writeErr := WriteFrame(stream, FrameTypeData, data); writeErr != nil {
					errCh <- writeErr
					return
				}
				tunnel.UpdateActive()
			}
			if readErr != nil {
				errCh <- readErr
				return
			}
		}
	}()

	go func() {
		// 隧道 → 应用：从隧道读取帧，提取负载写入应用
		for {
			ft, payload, readErr := ReadFrame(stream)
			if readErr != nil {
				errCh <- readErr
				return
			}

			switch ft {
			case FrameTypeData:
				// TCP 数据帧：直接写入应用连接
				if _, writeErr := conn.Write(payload); writeErr != nil {
					errCh <- writeErr
					return
				}
				tunnel.UpdateActive()

			case FrameTypeClose:
				// 对端关闭连接
				errCh <- io.EOF
				return

			default:
				logger.Debugf("数据流中收到意外帧类型 %s，已忽略", ft)
			}
		}
	}()

	// 等待任一方向结束
	firstErr := <-errCh
	if firstErr != io.EOF && firstErr != nil {
		logger.Debugf("连接 %s 已结束: %v", conn.RemoteAddr(), firstErr)
	}

	// 发送 CLOSE 帧通知对端
	_ = WriteFrame(stream, FrameTypeClose, nil)

	logger.Debugf("TCP 连接 %s 已关闭，规则 %s",
		conn.RemoteAddr(), l.rule.RuleCode)
}

// handleUDPPacket 处理 UDP 数据报，转发到目标设备
//
// 数据流：
//
//	本地应用 → UDP数据报 → [OPEN帧 + UDP_DATA帧] → 隧道 → 目标设备
//	本地应用 ← UDP数据报 ← [UDP_DATA帧] ← 隧道 ← 目标设备
func (l *Listener) handleUDPPacket(data []byte, remoteAddr net.Addr) {
	logger.Debugf("收到 %s 的 UDP 包 (%d 字节)，规则 %s",
		remoteAddr, len(data), l.rule.RuleCode)

	// ── 1. 查找目标设备的隧道 ────────────────────────────────
	tunnel, ok := l.tunnelMgr.Get(l.rule.TargetDeviceCode)
	if !ok || !tunnel.IsActive() {
		logger.Warnf("UDP 规则 %s 到 %s 无活跃隧道",
			l.rule.RuleCode, l.rule.TargetDeviceCode)
		return
	}
	tunnel.UpdateActive()

	// ── 2. 打开数据流 ───────────────────────────────────────
	stream, err := tunnel.OpenDataStream()
	if err != nil {
		logger.Errorf("打开到 %s 的 UDP 数据流失败: %v",
			l.rule.TargetDeviceCode, err)
		return
	}

	shouldCloseStream := tunnel.UsesStreamOpener()
	if shouldCloseStream {
		if closer, ok := stream.(io.Closer); ok {
			defer closer.Close()
		}
	}

	// ── 3. 发送 OPEN 帧 ─────────────────────────────────────
	openPayload := EncodeOpenFrame(tunnel.TargetDeviceID, uint16(l.rule.TargetPort))
	if err := WriteFrame(stream, FrameTypeOpen, openPayload); err != nil {
		logger.Errorf("发送 UDP OPEN 帧失败: %v", err)
		return
	}

	// ── 4. 等待 OPEN_ACK ────────────────────────────────────
	frameType, _, err := ReadFrame(stream)
	if err != nil || frameType != FrameTypeOpenAck {
		logger.Errorf("UDP OPEN_ACK 失败: 类型=%s 错误=%v", frameType, err)
		return
	}

	// ── 5. 发送 UDP 数据报 ──────────────────────────────────
	udpPayload := EncodeUDPDataFrame(data)
	if err := WriteFrame(stream, FrameTypeUDPData, udpPayload); err != nil {
		logger.Errorf("发送 UDP_DATA 帧失败: %v", err)
		return
	}
	tunnel.UpdateActive()

	logger.Debugf("UDP 数据包已转发: %s -> %s:%d (%d 字节)",
		remoteAddr, l.rule.TargetDeviceCode, l.rule.TargetPort, len(data))

	// 注意：UDP 是无连接的，发送完即结束
	// 如果需要接收响应，需要保持流打开并等待 UDP_DATA 帧回传
	// 这里简化处理，后续可优化为按 remoteAddr 维护流映射
}

package portforward

import (
	"fmt"
	"net"
	"sync"

	"github.com/nlink/nlink-server/config"
	"github.com/nlink/nlink-server/internal/domain"
	"go.uber.org/zap"
)

// Listener handles incoming connections on a local port and forwards them through a tunnel.
type Listener struct {
	rule     *domain.PortForwardRule
	config   config.PortForwardConfig
	logger   *zap.Logger
	listener net.Listener
	udpConn  *net.UDPConn
	stopCh   chan struct{}
	stopped  bool
	mu       sync.Mutex
}

// NewListener creates a new Listener for the given rule.
func NewListener(rule *domain.PortForwardRule, cfg config.PortForwardConfig, logger *zap.Logger) *Listener {
	return &Listener{
		rule:   rule,
		config: cfg,
		logger: logger.Named("listener").With(
			zap.Int64("ruleID", rule.ID),
			zap.String("protocol", rule.Protocol),
			zap.Int("port", rule.LocalPort),
		),
		stopCh: make(chan struct{}),
	}
}

// Start begins listening on the specified port.
func (l *Listener) Start() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	addr := fmt.Sprintf(":%d", l.rule.LocalPort)

	switch l.rule.Protocol {
	case "tcp":
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return fmt.Errorf("listen TCP %s: %w", addr, err)
		}
		l.listener = ln
		go l.acceptTCPLoop()
		l.logger.Info("TCP listener started")

	case "udp":
		udpAddr, err := net.ResolveUDPAddr("udp", addr)
		if err != nil {
			return fmt.Errorf("resolve UDP addr: %w", err)
		}
		conn, err := net.ListenUDP("udp", udpAddr)
		if err != nil {
			return fmt.Errorf("listen UDP %s: %w", addr, err)
		}
		l.udpConn = conn
		go l.readUDPLoop()
		l.logger.Info("UDP listener started")

	default:
		return fmt.Errorf("unsupported protocol: %s", l.rule.Protocol)
	}

	return nil
}

// Stop halts the listener and releases the port.
func (l *Listener) Stop() {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.stopped {
		return
	}
	l.stopped = true
	close(l.stopCh)

	if l.listener != nil {
		l.listener.Close()
	}
	if l.udpConn != nil {
		l.udpConn.Close()
	}

	l.logger.Info("listener stopped")
}

// acceptTCPLoop accepts TCP connections and forwards them.
func (l *Listener) acceptTCPLoop() {
	for {
		conn, err := l.listener.Accept()
		if err != nil {
			select {
			case <-l.stopCh:
				return
			default:
				l.logger.Error("accept error", zap.Error(err))
				continue
			}
		}

		go l.handleTCPConn(conn)
	}
}

// handleTCPConn handles a single TCP connection.
func (l *Listener) handleTCPConn(conn net.Conn) {
	defer conn.Close()

	l.logger.Debug("new TCP connection", zap.String("remote", conn.RemoteAddr().String()))

	// TODO: Forward data through the P2P tunnel to the target device.
	// 1. Open a data stream on the tunnel.
	// 2. Send OPEN frame with target address.
	// 3. Wait for OPEN_ACK.
	// 4. Bidirectional copy between conn and stream.
}

// readUDPLoop reads UDP packets and forwards them.
func (l *Listener) readUDPLoop() {
	buf := make([]byte, 65535)
	for {
		n, remoteAddr, err := l.udpConn.ReadFromUDP(buf)
		if err != nil {
			select {
			case <-l.stopCh:
				return
			default:
				l.logger.Error("UDP read error", zap.Error(err))
				continue
			}
		}

		go l.handleUDPPacket(buf[:n], remoteAddr)
	}
}

// handleUDPPacket handles a single UDP packet.
func (l *Listener) handleUDPPacket(data []byte, remoteAddr *net.UDPAddr) {
	l.logger.Debug("UDP packet",
		zap.String("from", remoteAddr.String()),
		zap.Int("size", len(data)),
	)

	// TODO: Forward UDP packet through the P2P tunnel to the target device.
	// 1. Send UDP_DATA frame through the tunnel.
	// 2. Receive response and send back to remoteAddr.
}

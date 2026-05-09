package portforward

import (
	"context"
	"io"
	"net"
	"sync"
	"time"

	"go.uber.org/zap"
)

// Proxy handles bidirectional data forwarding between a local connection and a remote stream.
type Proxy struct {
	ruleID int64
	connID string
	logger *zap.Logger

	mu     sync.Mutex
	closed bool
	cancel context.CancelFunc

	bytesSent int64
	bytesRecv int64
}

// NewProxy creates a new Proxy.
func NewProxy(ruleID int64, connID string, logger *zap.Logger) *Proxy {
	return &Proxy{
		ruleID: ruleID,
		connID: connID,
		logger: logger.Named("proxy").With(
			zap.Int64("ruleID", ruleID),
			zap.String("connID", connID),
		),
	}
}

// Forward starts bidirectional data copy between local and remote.
func (p *Proxy) Forward(local net.Conn, remote io.ReadWriteCloser, idleTimeout time.Duration) {
	_, cancel := context.WithCancel(context.Background())
	p.mu.Lock()
	p.cancel = cancel
	p.mu.Unlock()
	defer cancel()

	// Set idle timeout on local connection.
	if idleTimeout > 0 {
		_ = local.SetDeadline(time.Now().Add(idleTimeout))
	}

	var wg sync.WaitGroup
	wg.Add(2)

	// local -> remote
	go func() {
		defer wg.Done()
		defer p.closeRemote(remote)
		n, err := io.Copy(remote, local)
		p.bytesSent += n
		if err != nil && err != io.EOF {
			p.logger.Debug("local->remote copy ended", zap.Error(err))
		}
	}()

	// remote -> local
	go func() {
		defer wg.Done()
		defer local.Close()
		n, err := io.Copy(local, remote)
		p.bytesRecv += n
		if err != nil && err != io.EOF {
			p.logger.Debug("remote->local copy ended", zap.Error(err))
		}
	}()

	wg.Wait()

	p.logger.Info("proxy forwarding ended",
		zap.Int64("bytesSent", p.bytesSent),
		zap.Int64("bytesRecv", p.bytesRecv),
	)
}

// Close stops the proxy.
func (p *Proxy) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	p.closed = true
	if p.cancel != nil {
		p.cancel()
	}
}

// Stats returns bytes sent and received.
func (p *Proxy) Stats() (sent, recv int64) {
	return p.bytesSent, p.bytesRecv
}

func (p *Proxy) closeRemote(remote io.ReadWriteCloser) {
	if closer, ok := remote.(io.Closer); ok {
		closer.Close()
	}
}

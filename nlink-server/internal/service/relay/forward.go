package relay

import (
	"context"
	"io"
	"sync"
	"sync/atomic"

	"go.uber.org/zap"
)

// Forwarder relays traffic between two endpoints.
type Forwarder struct {
	logger    *zap.Logger
	bytesAtoB atomic.Int64
	bytesBtoA atomic.Int64
	cancel    context.CancelFunc
	stopped   bool
	mu        sync.Mutex
}

// NewForwarder creates a new Forwarder.
func NewForwarder(logger *zap.Logger) *Forwarder {
	return &Forwarder{
		logger: logger.Named("relay-forwarder"),
	}
}

// Start begins bidirectional forwarding between two io.ReadWriteClosers.
func (f *Forwarder) Start(endpointA, endpointB io.ReadWriteCloser) {
	ctx, cancel := context.WithCancel(context.Background())
	f.mu.Lock()
	f.cancel = cancel
	f.mu.Unlock()

	var wg sync.WaitGroup
	wg.Add(2)

	// A -> B
	go func() {
		defer wg.Done()
		defer endpointB.Close()
		n, err := io.Copy(endpointB, endpointA)
		f.bytesAtoB.Add(n)
		if err != nil && err != io.EOF {
			f.logger.Debug("A->B copy ended", zap.Error(err))
		}
	}()

	// B -> A
	go func() {
		defer wg.Done()
		defer endpointA.Close()
		n, err := io.Copy(endpointA, endpointB)
		f.bytesBtoA.Add(n)
		if err != nil && err != io.EOF {
			f.logger.Debug("B->A copy ended", zap.Error(err))
		}
	}()

	go func() {
		wg.Wait()
		f.logger.Info("relay forwarding completed",
			zap.Int64("bytesAtoB", f.bytesAtoB.Load()),
			zap.Int64("bytesBtoA", f.bytesBtoA.Load()),
		)
	}()

	_ = ctx // TODO: Use ctx for timeout/cancellation.
}

// Stop halts the forwarding.
func (f *Forwarder) Stop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.stopped {
		return
	}
	f.stopped = true
	if f.cancel != nil {
		f.cancel()
	}
}

// Stats returns the byte counts.
func (f *Forwarder) Stats() (aToB, bToA int64) {
	return f.bytesAtoB.Load(), f.bytesBtoA.Load()
}

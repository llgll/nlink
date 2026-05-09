package portforward

import (
	"sync"
	"time"

	"github.com/nlink/nlink-server/config"
	"go.uber.org/zap"
)

// BatchPuncher manages batch hole-punch operations for multiple rules.
type BatchPuncher struct {
	config    config.BatchPunchConfig
	punchFunc func(sourceDeviceID, targetDeviceID int64) error
	logger    *zap.Logger

	mu     sync.Mutex
	active map[string]*PunchTask // tunnelKey -> task
	queue  chan *PunchTask
	stopCh chan struct{}
}

// PunchTask represents a single punch operation.
type PunchTask struct {
	SourceDeviceID int64
	TargetDeviceID int64
	RetryCount     int
	LastAttempt    time.Time
}

// NewBatchPuncher creates a new BatchPuncher.
func NewBatchPuncher(cfg config.BatchPunchConfig, punchFunc func(int64, int64) error, logger *zap.Logger) *BatchPuncher {
	bp := &BatchPuncher{
		config:    cfg,
		punchFunc: punchFunc,
		logger:    logger.Named("batch-punch"),
		active:    make(map[string]*PunchTask),
		queue:     make(chan *PunchTask, cfg.MaxConcurrent*2),
		stopCh:    make(chan struct{}),
	}
	if cfg.Enabled {
		bp.start()
	}
	return bp
}

// start launches worker goroutines to process punch tasks.
func (bp *BatchPuncher) start() {
	for i := 0; i < bp.config.MaxConcurrent; i++ {
		go bp.worker(i)
	}
	bp.logger.Info("batch puncher started",
		zap.Int("workers", bp.config.MaxConcurrent),
	)
}

// worker processes punch tasks from the queue.
func (bp *BatchPuncher) worker(id int) {
	for {
		select {
		case task, ok := <-bp.queue:
			if !ok {
				return
			}
			bp.executePunch(task)
		case <-bp.stopCh:
			return
		}
	}
}

// executePunch performs a punch with retries.
func (bp *BatchPuncher) executePunch(task *PunchTask) {
	key := tunnelKey(task.SourceDeviceID, task.TargetDeviceID)

	for attempt := 0; attempt <= bp.config.PunchRetry; attempt++ {
		task.RetryCount = attempt
		task.LastAttempt = time.Now()

		bp.logger.Info("attempting punch",
			zap.Int64("source", task.SourceDeviceID),
			zap.Int64("target", task.TargetDeviceID),
			zap.Int("attempt", attempt+1),
		)

		err := bp.punchFunc(task.SourceDeviceID, task.TargetDeviceID)
		if err == nil {
			bp.logger.Info("punch successful",
				zap.Int64("source", task.SourceDeviceID),
				zap.Int64("target", task.TargetDeviceID),
			)
			bp.removeActive(key)
			return
		}

		bp.logger.Warn("punch failed",
			zap.Int64("source", task.SourceDeviceID),
			zap.Int64("target", task.TargetDeviceID),
			zap.Int("attempt", attempt+1),
			zap.Error(err),
		)

		if attempt < bp.config.PunchRetry {
			time.Sleep(bp.config.RetryInterval)
		}
	}

	bp.logger.Error("punch failed after all retries",
		zap.Int64("source", task.SourceDeviceID),
		zap.Int64("target", task.TargetDeviceID),
	)
	bp.removeActive(key)
}

// Submit adds a punch task to the queue.
func (bp *BatchPuncher) Submit(sourceDeviceID, targetDeviceID int64) {
	key := tunnelKey(sourceDeviceID, targetDeviceID)

	bp.mu.Lock()
	if _, exists := bp.active[key]; exists {
		bp.mu.Unlock()
		return // already in progress
	}
	task := &PunchTask{
		SourceDeviceID: sourceDeviceID,
		TargetDeviceID: targetDeviceID,
	}
	bp.active[key] = task
	bp.mu.Unlock()

	select {
	case bp.queue <- task:
		bp.logger.Debug("punch task queued",
			zap.Int64("source", sourceDeviceID),
			zap.Int64("target", targetDeviceID),
		)
	default:
		bp.logger.Warn("punch queue full, dropping task")
		bp.removeActive(key)
	}
}

// removeActive removes a task from the active map.
func (bp *BatchPuncher) removeActive(key string) {
	bp.mu.Lock()
	defer bp.mu.Unlock()
	delete(bp.active, key)
}

// Stop halts the batch puncher.
func (bp *BatchPuncher) Stop() {
	close(bp.stopCh)
	close(bp.queue)
	bp.logger.Info("batch puncher stopped")
}

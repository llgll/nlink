package workerpool

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/nlink/nlink-server/pkg/logger"
	"go.uber.org/zap"
)

// Worker represents a single worker goroutine that processes tasks from the queue.
type Worker struct {
	id       int
	pool     *Pool
	taskCh   chan *Task
	quit     chan struct{}
	active   atomic.Bool
	taskDone atomic.Int64
	taskFail atomic.Int64
}

// NewWorker creates a new Worker with the given ID, linked to the parent Pool.
func NewWorker(id int, pool *Pool) *Worker {
	return &Worker{
		id:     id,
		pool:   pool,
		taskCh: make(chan *Task, 1),
		quit:   make(chan struct{}),
	}
}

// Start launches the worker goroutine.
func (w *Worker) Start() {
	go w.run()
}

// Stop signals the worker to shut down gracefully.
func (w *Worker) Stop() {
	close(w.quit)
}

// ID returns the worker's identifier.
func (w *Worker) ID() int {
	return w.id
}

// IsActive returns whether the worker is currently executing a task.
func (w *Worker) IsActive() bool {
	return w.active.Load()
}

// TasksCompleted returns the total number of successfully completed tasks.
func (w *Worker) TasksCompleted() int64 {
	return w.taskDone.Load()
}

// TasksFailed returns the total number of failed tasks.
func (w *Worker) TasksFailed() int64 {
	return w.taskFail.Load()
}

// run is the main worker loop.
func (w *Worker) run() {
	logger.Get().Info("worker started", zap.Int("worker_id", w.id))
	defer func() {
		logger.Get().Info("worker stopped", zap.Int("worker_id", w.id))
		w.pool.workerStopped(w)
	}()

	for {
		select {
		case <-w.quit:
			return
		case task, ok := <-w.taskCh:
			if !ok {
				return
			}
			w.processTask(task)
		}
	}
}

// processTask executes a single task with timeout handling.
func (w *Worker) processTask(task *Task) {
	w.active.Store(true)
	defer w.active.Store(false)

	// Determine task timeout
	timeout := w.pool.taskTimeout
	if task.Timeout > 0 {
		timeout = task.Timeout
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Track execution time
	start := time.Now()

	err := task.Execute(ctx)
	duration := time.Since(start)

	if err != nil {
		w.taskFail.Add(1)
		w.pool.monitor.RecordTaskFailure()
		logger.Get().Warn("task execution failed",
			zap.String("task_id", task.ID),
			zap.Int("worker_id", w.id),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
	} else {
		w.taskDone.Add(1)
		w.pool.monitor.RecordTaskSuccess()
		logger.Get().Debug("task execution completed",
			zap.String("task_id", task.ID),
			zap.Int("worker_id", w.id),
			zap.Duration("duration", duration),
		)
	}

	w.pool.monitor.RecordTaskDuration(duration)

	// Check for context deadline exceeded
	if ctx.Err() == context.DeadlineExceeded {
		logger.Get().Warn("task timed out",
			zap.String("task_id", task.ID),
			zap.Int("worker_id", w.id),
			zap.Duration("timeout", timeout),
		)
		w.pool.monitor.RecordTaskTimeout()
	}
}

// String returns a human-readable representation of the worker.
func (w *Worker) String() string {
	return fmt.Sprintf("Worker-%d", w.id)
}

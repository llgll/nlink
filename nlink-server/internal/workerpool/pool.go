package workerpool

import (
	"fmt"
	"sync"
	"time"

	"github.com/nlink/nlink-server/pkg/logger"
	"go.uber.org/zap"
)

// Pool manages a set of workers and a shared task queue.
type Pool struct {
	workers     []*Worker
	queue       *TaskQueue
	monitor     *Monitor
	workerCount int
	taskTimeout time.Duration
	quit        chan struct{}
	wg          sync.WaitGroup
	running     bool
	mu          sync.Mutex
}

// NewPool creates a new worker pool with the specified configuration.
func NewPool(workerCount, queueCapacity int, taskTimeout time.Duration) *Pool {
	if workerCount <= 0 {
		workerCount = 1
	}
	if queueCapacity <= 0 {
		queueCapacity = 100
	}

	p := &Pool{
		workers:     make([]*Worker, 0, workerCount),
		queue:       NewTaskQueue(queueCapacity),
		monitor:     NewMonitor(),
		workerCount: workerCount,
		taskTimeout: taskTimeout,
		quit:        make(chan struct{}),
	}

	// Pre-create workers
	for i := 0; i < workerCount; i++ {
		w := NewWorker(i, p)
		p.workers = append(p.workers, w)
	}

	return p
}

// Start launches all workers in the pool.
func (p *Pool) Start() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return fmt.Errorf("worker pool is already running")
	}

	p.running = true
	p.monitor.Start()

	for _, w := range p.workers {
		w.Start()
	}

	// Start the dispatcher that assigns tasks to idle workers
	p.wg.Add(1)
	go p.dispatch()

	logger.Get().Info("worker pool started",
		zap.Int("workers", p.workerCount),
		zap.Int("queue_capacity", p.queue.Capacity()),
		zap.Duration("task_timeout", p.taskTimeout),
	)

	return nil
}

// Stop gracefully shuts down the worker pool.
func (p *Pool) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.running {
		return
	}

	p.running = false
	close(p.quit)
	p.queue.Close()

	// Stop all workers
	for _, w := range p.workers {
		w.Stop()
	}

	// Wait for the dispatcher to finish
	p.wg.Wait()

	p.monitor.Stop()
	logger.Get().Info("worker pool stopped")
}

// Submit adds a task to the pool's queue. Returns an error if the pool is not
// running or the queue is full.
func (p *Pool) Submit(task *Task) error {
	p.mu.Lock()
	if !p.running {
		p.mu.Unlock()
		return fmt.Errorf("worker pool is not running")
	}
	p.mu.Unlock()

	if !p.queue.Push(task) {
		p.monitor.RecordTaskRejected()
		return fmt.Errorf("task queue is full, task %s rejected", task.ID)
	}

	p.monitor.RecordTaskSubmitted()
	logger.Get().Debug("task submitted",
		zap.String("task_id", task.ID),
		zap.String("priority", task.Priority.String()),
	)

	return nil
}

// SubmitWithPriority is a convenience method to submit a task with a given priority.
func (p *Pool) SubmitWithPriority(id string, priority Priority, fn TaskFunc) error {
	return p.Submit(NewTask(id, priority, fn))
}

// Monitor returns the pool's monitoring instance.
func (p *Pool) Monitor() *Monitor {
	return p.monitor
}

// Queue returns the pool's task queue.
func (p *Pool) Queue() *TaskQueue {
	return p.queue
}

// WorkerCount returns the number of workers in the pool.
func (p *Pool) WorkerCount() int {
	return p.workerCount
}

// IsRunning returns whether the pool is currently running.
func (p *Pool) IsRunning() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.running
}

// dispatch pulls tasks from the queue and assigns them to idle workers.
func (p *Pool) dispatch() {
	defer p.wg.Done()

	for {
		select {
		case <-p.quit:
			return
		default:
		}

		task := p.queue.Pop()
		if task == nil {
			// Queue was closed
			return
		}

		// Find an idle worker
		worker := p.findIdleWorker()
		if worker == nil {
			// All workers busy — this shouldn't happen often since Pop blocks,
			// but as a safety measure, drop the task after logging.
			logger.Get().Warn("no idle worker available, dropping task",
				zap.String("task_id", task.ID),
			)
			p.monitor.RecordTaskRejected()
			continue
		}

		// Send task to the worker
		select {
		case worker.taskCh <- task:
			p.monitor.RecordWorkerActive()
		case <-p.quit:
			return
		}
	}
}

// findIdleWorker returns the first non-active worker, or nil if all are busy.
func (p *Pool) findIdleWorker() *Worker {
	for _, w := range p.workers {
		if !w.IsActive() {
			return w
		}
	}
	// If all are active, just round-robin (first worker)
	// This handles the edge case where all workers are momentarily active
	// but we still need to assign a task.
	if len(p.workers) > 0 {
		return p.workers[0]
	}
	return nil
}

// workerStopped is called by a worker when it shuts down.
func (p *Pool) workerStopped(w *Worker) {
	p.monitor.RecordWorkerStopped()
}

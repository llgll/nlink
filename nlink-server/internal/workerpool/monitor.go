package workerpool

import (
	"sync"
	"sync/atomic"
	"time"
)

// Monitor tracks worker pool metrics for observability.
type Monitor struct {
	// Task counters
	taskSubmitted atomic.Int64
	taskSuccess   atomic.Int64
	taskFailure   atomic.Int64
	taskRejected  atomic.Int64
	taskTimeout   atomic.Int64

	// Worker counters
	workerActive   atomic.Int64
	workerStopped  atomic.Int64

	// Duration tracking
	totalDuration  atomic.Int64 // nanoseconds
	taskCount      atomic.Int64

	// Periodic snapshot
	snapshot *Snapshot
	mu       sync.RWMutex
	stopCh   chan struct{}
	running  bool
}

// Snapshot represents a point-in-time view of pool metrics.
type Snapshot struct {
	Timestamp      time.Time
	QueueDepth     int
	QueueHigh      int
	QueueMedium    int
	QueueLow       int
	QueueCapacity  int
	WorkersActive  int64
	TasksSubmitted int64
	TasksSuccess   int64
	TasksFailure   int64
	TasksRejected  int64
	TasksTimeout   int64
	AvgTaskTime    time.Duration
	Throughput     float64 // tasks per second
}

// NewMonitor creates a new Monitor instance.
func NewMonitor() *Monitor {
	return &Monitor{
		snapshot: &Snapshot{},
		stopCh:   make(chan struct{}),
	}
}

// Start begins periodic metric collection.
func (m *Monitor) Start() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return
	}
	m.running = true
	m.stopCh = make(chan struct{})

	go m.collectLoop()
}

// Stop halts periodic metric collection.
func (m *Monitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return
	}
	m.running = false
	close(m.stopCh)
}

// RecordTaskSubmitted increments the submitted task counter.
func (m *Monitor) RecordTaskSubmitted() {
	m.taskSubmitted.Add(1)
}

// RecordTaskSuccess increments the successful task counter.
func (m *Monitor) RecordTaskSuccess() {
	m.taskSuccess.Add(1)
}

// RecordTaskFailure increments the failed task counter.
func (m *Monitor) RecordTaskFailure() {
	m.taskFailure.Add(1)
}

// RecordTaskRejected increments the rejected task counter.
func (m *Monitor) RecordTaskRejected() {
	m.taskRejected.Add(1)
}

// RecordTaskTimeout increments the timed-out task counter.
func (m *Monitor) RecordTaskTimeout() {
	m.taskTimeout.Add(1)
}

// RecordWorkerActive increments the active worker counter.
func (m *Monitor) RecordWorkerActive() {
	m.workerActive.Add(1)
}

// RecordWorkerStopped decrements the active worker counter when a worker stops.
func (m *Monitor) RecordWorkerStopped() {
	m.workerStopped.Add(1)
	// Decrement active count, but don't go below 0
	for {
		current := m.workerActive.Load()
		if current <= 0 {
			break
		}
		if m.workerActive.CompareAndSwap(current, current-1) {
			break
		}
	}
}

// RecordTaskDuration records the duration of a completed task.
func (m *Monitor) RecordTaskDuration(d time.Duration) {
	m.totalDuration.Add(int64(d))
	m.taskCount.Add(1)
}

// GetSnapshot returns a point-in-time snapshot of pool metrics.
func (m *Monitor) GetSnapshot(queue *TaskQueue) *Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()

	submitted := m.taskSubmitted.Load()
	success := m.taskSuccess.Load()
	failure := m.taskFailure.Load()

	snap := &Snapshot{
		Timestamp:      time.Now(),
		WorkersActive:  m.workerActive.Load(),
		TasksSubmitted: submitted,
		TasksSuccess:   success,
		TasksFailure:   failure,
		TasksRejected:  m.taskRejected.Load(),
		TasksTimeout:   m.taskTimeout.Load(),
	}

	if queue != nil {
		snap.QueueDepth = queue.Len()
		snap.QueueHigh = queue.HighLen()
		snap.QueueMedium = queue.MediumLen()
		snap.QueueLow = queue.LowLen()
		snap.QueueCapacity = queue.Capacity()
	}

	// Calculate average task duration
	taskCnt := m.taskCount.Load()
	if taskCnt > 0 {
		snap.AvgTaskTime = time.Duration(m.totalDuration.Load() / taskCnt)
	}

	// Calculate throughput (tasks/second over collection window)
	totalCompleted := success + failure
	if totalCompleted > 0 && snap.AvgTaskTime > 0 {
		snap.Throughput = float64(time.Second) / float64(snap.AvgTaskTime)
	}

	return snap
}

// GetLatestSnapshot returns the most recently collected snapshot.
func (m *Monitor) GetLatestSnapshot() *Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.snapshot
}

// Reset clears all counters.
func (m *Monitor) Reset() {
	m.taskSubmitted.Store(0)
	m.taskSuccess.Store(0)
	m.taskFailure.Store(0)
	m.taskRejected.Store(0)
	m.taskTimeout.Store(0)
	m.workerActive.Store(0)
	m.workerStopped.Store(0)
	m.totalDuration.Store(0)
	m.taskCount.Store(0)
}

// collectLoop periodically updates the internal snapshot.
func (m *Monitor) collectLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.mu.Lock()
			// Update internal snapshot (queue stats require external queue reference)
			submitted := m.taskSubmitted.Load()
			success := m.taskSuccess.Load()
			failure := m.taskFailure.Load()

			m.snapshot.Timestamp = time.Now()
			m.snapshot.WorkersActive = m.workerActive.Load()
			m.snapshot.TasksSubmitted = submitted
			m.snapshot.TasksSuccess = success
			m.snapshot.TasksFailure = failure
			m.snapshot.TasksRejected = m.taskRejected.Load()
			m.snapshot.TasksTimeout = m.taskTimeout.Load()

			taskCnt := m.taskCount.Load()
			if taskCnt > 0 {
				m.snapshot.AvgTaskTime = time.Duration(m.totalDuration.Load() / taskCnt)
			}

			totalCompleted := success + failure
			if totalCompleted > 0 && m.snapshot.AvgTaskTime > 0 {
				m.snapshot.Throughput = float64(time.Second) / float64(m.snapshot.AvgTaskTime)
			}
			m.mu.Unlock()
		}
	}
}

package workerpool

import (
	"sync"
	"sync/atomic"
)

// TaskQueue is a channel-based priority task queue.
// It maintains separate channels for each priority level
// and dequeues tasks in priority order (HIGH > MEDIUM > LOW).
type TaskQueue struct {
	highCh   chan *Task
	mediumCh chan *Task
	lowCh    chan *Task
	capacity int
	closed   atomic.Bool
	mu       sync.RWMutex
}

// NewTaskQueue creates a new TaskQueue with the specified total capacity.
// Each priority channel receives a proportional share of the capacity.
func NewTaskQueue(capacity int) *TaskQueue {
	if capacity < 3 {
		capacity = 3
	}
	// Distribute capacity: HIGH 30%, MEDIUM 50%, LOW 20%
	highCap := capacity * 30 / 100
	mediumCap := capacity * 50 / 100
	lowCap := capacity - highCap - mediumCap

	return &TaskQueue{
		highCh:   make(chan *Task, highCap),
		mediumCh: make(chan *Task, mediumCap),
		lowCh:    make(chan *Task, lowCap),
		capacity: capacity,
	}
}

// Push adds a task to the appropriate priority channel.
// Returns false if the queue is closed or the task's priority channel is full.
func (q *TaskQueue) Push(task *Task) bool {
	if q.closed.Load() {
		return false
	}

	q.mu.RLock()
	defer q.mu.RUnlock()

	switch task.Priority {
	case PriorityHigh:
		select {
		case q.highCh <- task:
			return true
		default:
			return false
		}
	case PriorityMedium:
		select {
		case q.mediumCh <- task:
			return true
		default:
			return false
		}
	case PriorityLow:
		select {
		case q.lowCh <- task:
			return true
		default:
			return false
		}
	default:
		return false
	}
}

// Pop removes and returns the highest-priority available task.
// It blocks until a task is available or the queue is closed.
// Returns nil if the queue is closed.
func (q *TaskQueue) Pop() *Task {
	if q.closed.Load() {
		return nil
	}

	// Check high priority first (non-blocking)
	select {
	case task := <-q.highCh:
		return task
	default:
	}

	// Try medium priority (non-blocking)
	select {
	case task := <-q.mediumCh:
		return task
	default:
	}

	// Try low priority (non-blocking)
	select {
	case task := <-q.lowCh:
		return task
	default:
	}

	// All channels empty — block on all three simultaneously
	select {
	case task := <-q.highCh:
		return task
	case task := <-q.mediumCh:
		return task
	case task := <-q.lowCh:
		return task
	}
}

// Len returns the total number of pending tasks across all priority levels.
func (q *TaskQueue) Len() int {
	return len(q.highCh) + len(q.mediumCh) + len(q.lowCh)
}

// HighLen returns the number of pending high-priority tasks.
func (q *TaskQueue) HighLen() int {
	return len(q.highCh)
}

// MediumLen returns the number of pending medium-priority tasks.
func (q *TaskQueue) MediumLen() int {
	return len(q.mediumCh)
}

// LowLen returns the number of pending low-priority tasks.
func (q *TaskQueue) LowLen() int {
	return len(q.lowCh)
}

// Capacity returns the total capacity of the queue.
func (q *TaskQueue) Capacity() int {
	return q.capacity
}

// Close marks the queue as closed. Subsequent Push calls will fail.
// Existing tasks can still be consumed via Pop.
func (q *TaskQueue) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.closed.CompareAndSwap(false, true) {
		close(q.highCh)
		close(q.mediumCh)
		close(q.lowCh)
	}
}

// IsClosed returns whether the queue has been closed.
func (q *TaskQueue) IsClosed() bool {
	return q.closed.Load()
}

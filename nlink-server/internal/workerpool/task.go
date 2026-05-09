package workerpool

import (
	"context"
	"time"
)

// Priority represents the priority level of a task.
type Priority int

const (
	// PriorityHigh is the highest task priority, processed first.
	PriorityHigh Priority = iota
	// PriorityMedium is the default task priority.
	PriorityMedium
	// PriorityLow is the lowest task priority, processed last.
	PriorityLow
)

// String returns the string representation of a Priority.
func (p Priority) String() string {
	switch p {
	case PriorityHigh:
		return "HIGH"
	case PriorityMedium:
		return "MEDIUM"
	case PriorityLow:
		return "LOW"
	default:
		return "UNKNOWN"
	}
}

// TaskFunc is the function signature for task execution.
type TaskFunc func(ctx context.Context) error

// Task represents a unit of work to be executed by the worker pool.
type Task struct {
	ID        string
	Priority  Priority
	Fn        TaskFunc
	CreatedAt time.Time
	Timeout   time.Duration
}

// NewTask creates a new Task with the given ID, priority, and function.
func NewTask(id string, priority Priority, fn TaskFunc) *Task {
	return &Task{
		ID:        id,
		Priority:  priority,
		Fn:        fn,
		CreatedAt: time.Now(),
	}
}

// NewTaskWithTimeout creates a new Task with an explicit timeout override.
func NewTaskWithTimeout(id string, priority Priority, fn TaskFunc, timeout time.Duration) *Task {
	return &Task{
		ID:        id,
		Priority:  priority,
		Fn:        fn,
		CreatedAt: time.Now(),
		Timeout:   timeout,
	}
}

// Execute runs the task function with the provided context.
func (t *Task) Execute(ctx context.Context) error {
	if t.Fn == nil {
		return nil
	}
	return t.Fn(ctx)
}

// Age returns how long ago the task was created.
func (t *Task) Age() time.Duration {
	return time.Since(t.CreatedAt)
}

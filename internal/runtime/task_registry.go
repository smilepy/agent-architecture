package runtime

import (
	"fmt"
	"sync"
	"time"
)

// TaskStatus tracks the state of a task.
type TaskStatus string

const (
	TaskPending    TaskStatus = "pending"
	TaskAssigned   TaskStatus = "assigned"
	TaskCompleted  TaskStatus = "completed"
	TaskFailed     TaskStatus = "failed"
)

// TaskRecord describes a work item in the registry.
type TaskRecord struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	AssignedTo  string     `json:"assigned_to,omitempty"`
	Result      string     `json:"result,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TaskRegistry manages work items for multi-agent coordination.
type TaskRegistry struct {
	mu    sync.RWMutex
	tasks map[string]*TaskRecord
}

// NewTaskRegistry creates an empty registry.
func NewTaskRegistry() *TaskRegistry {
	return &TaskRegistry{tasks: make(map[string]*TaskRecord)}
}

// Register adds a new task.
func (r *TaskRegistry) Register(id, description string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	r.tasks[id] = &TaskRecord{
		ID:          id,
		Description: description,
		Status:      TaskPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Assign marks a task as assigned to a lane.
func (r *TaskRegistry) Assign(id, laneID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return fmt.Errorf("task %q not found", id)
	}
	t.Status = TaskAssigned
	t.AssignedTo = laneID
	t.UpdatedAt = time.Now()
	return nil
}

// Complete marks a task as completed.
func (r *TaskRegistry) Complete(id, result string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return fmt.Errorf("task %q not found", id)
	}
	t.Status = TaskCompleted
	t.Result = result
	t.UpdatedAt = time.Now()
	return nil
}

// Fail marks a task as failed.
func (r *TaskRegistry) Fail(id, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return fmt.Errorf("task %q not found", id)
	}
	t.Status = TaskFailed
	t.Result = reason
	t.UpdatedAt = time.Now()
	return nil
}

// List returns all task records.
func (r *TaskRegistry) List() []*TaskRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()
	records := make([]*TaskRecord, 0, len(r.tasks))
	for _, t := range r.tasks {
		records = append(records, t)
	}
	return records
}

// PendingTasks returns tasks not yet assigned.
func (r *TaskRegistry) PendingTasks() []*TaskRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var pending []*TaskRecord
	for _, t := range r.tasks {
		if t.Status == TaskPending {
			pending = append(pending, t)
		}
	}
	return pending
}

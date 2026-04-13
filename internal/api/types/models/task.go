package models

import "time"

type TaskStatus string
type TaskPriority string

const (
	TaskStatusTodo       TaskStatus   = "todo"
	TaskStatusInProgress TaskStatus   = "in_progress"
	TaskStatusDone       TaskStatus   = "done"
	TaskPriorityLow      TaskPriority = "low"
	TaskPriorityMedium   TaskPriority = "medium"
	TaskPriorityHigh     TaskPriority = "high"
)

type Task struct {
	ID          string
	Title       string
	Description *string
	Status      TaskStatus
	Priority    TaskPriority
	AssigneeID  *string
	CreatedBy   string
	ProjectID   string
	DueDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (s TaskStatus) IsValid() bool {
	switch s {
	case TaskStatusTodo, TaskStatusInProgress, TaskStatusDone:
		return true
	default:
		return false
	}
}

func (s TaskPriority) IsValid() bool {
	switch s {
	case TaskPriorityLow, TaskPriorityMedium, TaskPriorityHigh:
		return true
	default:
		return false
	}
}

type AssigneeStats struct {
	AssigneeID string
	Count      int
}

type ProjectStatsResponse struct {
	ByStatus   map[string]int
	ByAssignee []AssigneeStats
}

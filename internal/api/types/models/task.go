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
	Description string
	Status      TaskStatus
	Priority    TaskPriority
	AssigneeID  string
	DueDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

package dto

import (
	"time"

	"github.com/adarsh-jaiss/zomato/internal/api/types/models"
)

type TaskResponse struct {
	ID          string              `json:"id" example:"task_12345"`
	Title       string              `json:"title" example:"Design checkout API"`
	Description *string             `json:"description" example:"Create endpoints for payment and order confirmation"`
	Status      models.TaskStatus   `json:"status" example:"in_progress"`
	Priority    models.TaskPriority `json:"priority" example:"high"`
	AssigneeID  *string             `json:"assignee_id" example:"703ad525-3074-46d2-80b5-51c70223baab"`
	DueDate     *time.Time          `json:"due_date,omitempty" example:"2026-05-20T18:00:00Z"`
	CreatedAt   time.Time           `json:"created_at" example:"2026-04-13T10:30:00Z"`
	UpdatedAt   time.Time           `json:"updated_at" example:"2026-04-14T09:15:00Z"`
}

type UpdateTaskRequest struct {
	Title       *string              `json:"title,omitempty" binding:"omitempty,min=1,alphanumspace" example:"Implement order tracking"`
	Description *string              `json:"description,omitempty" binding:"omitempty,min=1,no_html" example:"Add live order status updates for users"`
	Status      *models.TaskStatus   `json:"status,omitempty" binding:"omitempty,min=1" example:"done"`
	Priority    *models.TaskPriority `json:"priority,omitempty" binding:"omitempty,min=1" example:"medium"`
	AssigneeID  *string              `json:"assignee_id,omitempty" binding:"omitempty,uuid4" example:"703ad525-3074-46d2-80b5-51c70223baab"`
	DueDate     *time.Time           `json:"due_date,omitempty" example:"2026-05-22T18:00:00Z"`
}

type CreateTaskRequest struct {
	Title       string              `json:"title" binding:"required,min=1,alphanumspace" example:"Set up CI pipeline"`
	Description *string             `json:"description,omitempty" binding:"omitempty,min=1,no_html" example:"Configure build, test, and lint checks"`
	Status      models.TaskStatus   `json:"status" binding:"required" example:"todo"`
	Priority    models.TaskPriority `json:"priority" binding:"required" example:"high"`
	AssigneeID  *string             `json:"assignee_id,omitempty" binding:"omitempty,uuid4" example:"703ad525-3074-46d2-80b5-51c70223baab"`
	DueDate     *time.Time          `json:"due_date,omitempty" example:"2026-05-25T18:00:00Z"`
}

package dto

import "time"

type CreateProjectRequest struct {
	Name        string  `json:"name" binding:"required,alphanumspace" example:"Website Redesign"`
	Description *string `json:"description" binding:"omitempty,no_html" example:"Revamp landing page and checkout flow"`
}

type ProjectResponse struct {
	ID          string         `json:"project_id" example:"proj_12345"`
	Name        string         `json:"name" example:"Website Redesign"`
	Description *string        `json:"description" example:"Revamp landing page and checkout flow"`
	OwnerID     string         `json:"owner_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	CreatedAt   time.Time      `json:"created_at" example:"2026-04-13T10:30:00Z"`
	Tasks       []TaskResponse `json:"tasks" example:"[]"`
}

type UpdateProjectRequest struct {
	Name        *string `json:"name" binding:"omitempty,alphanumspace" example:"Mobile App Launch"`
	Description *string `json:"description" binding:"omitempty,no_html" example:"Finalize MVP and release plan"`
}

type AssigneeStats struct {
	AssigneeID string `json:"assignee_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Count      int    `json:"count" example:"4"`
}

type ProjectStatsResponse struct {
	ByStatus   map[string]int  `json:"by_status"`
	ByAssignee []AssigneeStats `json:"by_assignee"`
}

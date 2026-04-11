package dto

import "time"

type CreateProjectRequest struct {
	Name        string  `json:"name" binding:"required,alphanumspace"`
	Description *string `json:"description"`
}

type ProjectResponse struct {
	ID          string         `json:"project_id"`
	Name        string         `json:"name"`
	Description *string        `json:"description"`
	OwnerID     string         `json:"owner_id"`
	CreatedAt   time.Time      `json:"created_at"`
	Tasks       []TaskResponse `json:"tasks"`
}

type UpdateProjectRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

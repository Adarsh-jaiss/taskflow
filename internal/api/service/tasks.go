package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/adarsh-jaiss/zomato/internal/api/repository"
	"github.com/adarsh-jaiss/zomato/internal/api/types/dto"
	"github.com/adarsh-jaiss/zomato/internal/api/types/models"
	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"github.com/adarsh-jaiss/zomato/pkg/utils"
	"go.uber.org/zap"
)

type ITaskInteractor interface {
	GetTasks(ctx context.Context, projectID, status, assignee string, page, limit int) ([]dto.TaskResponse, error)
	CreateTask(ctx context.Context, projectID string, task dto.CreateTaskRequest, userID string) error
	UpdateTask(ctx context.Context, req dto.UpdateTaskRequest, taskID string) error
	DeleteTask(ctx context.Context, taskID, userID string) error
}

type TaskInteractor struct {
	repo        repository.TasksRepository
	projectRepo repository.ProjectRepository
}

func NewTasksInteractor(r repository.TasksRepository, pr repository.ProjectRepository) ITaskInteractor {
	return &TaskInteractor{
		repo:        r,
		projectRepo: pr,
	}
}

func (t *TaskInteractor) GetTasks(ctx context.Context, projectID, status, assignee string, page, limit int) ([]dto.TaskResponse, error) {
	log := logger.FromContext(ctx)

	if status != "" {
		s := models.TaskStatus(status)
		if !s.IsValid() {
			return nil, utils.NewBadRequestError("invalid status")
		}
	}

	tasks, err := t.repo.GetTasks(ctx, projectID, status, assignee,page, limit)
	if err != nil {
		log.Error("failed to fetch tasks", zap.Error(err), zap.String("project_id", projectID))
		return nil, err
	}

	res := make([]dto.TaskResponse, 0, len(tasks))

	for _, tk := range tasks {
		res = append(res, dto.TaskResponse{
			ID:          tk.ID,
			Title:       tk.Title,
			Description: tk.Description,
			Status:      tk.Status,
			Priority:    tk.Priority,
			AssigneeID:  tk.AssigneeID,
			DueDate:     tk.DueDate,
			CreatedAt:   tk.CreatedAt,
			UpdatedAt:   tk.UpdatedAt,
		})
	}

	return res, nil
}

func (t *TaskInteractor) CreateTask(ctx context.Context, projectID string, req dto.CreateTaskRequest, userID string) error {
	log := logger.FromContext(ctx)

	if req.Status != "" && !req.Status.IsValid() {
		return utils.NewBadRequestError("invalid status")
	}

	if !req.Priority.IsValid() {
		return utils.NewBadRequestError("invalid priority")
	}

	if req.DueDate != nil {
		now := time.Now()
		if req.DueDate.Before(now) {
			return utils.NewBadRequestError("due date cannot be in the past")
		}
	}

	status := req.Status
	if status == "" {
		status = models.TaskStatusTodo
	}

	task := models.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      status,
		Priority:    req.Priority,
		AssigneeID:  req.AssigneeID,
		DueDate:     req.DueDate,
		ProjectID:   projectID,
		CreatedBy:   userID,
	}

	if err := t.repo.CreateTask(ctx, task); err != nil {
		log.Error("failed to create task", zap.Error(err))
		return err
	}

	return nil
}

func (t *TaskInteractor) UpdateTask(ctx context.Context, req dto.UpdateTaskRequest, taskID string) error {
	log := logger.FromContext(ctx)

	existingTask, err := t.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		log.Error("failed to fetch task", zap.Error(err))
		if errors.Is(err, sql.ErrNoRows) {
			return utils.NotFoundError("task not found")
		}
		return err
	}

	if req.Status != nil && !req.Status.IsValid() {
		return utils.NewBadRequestError("invalid status")
	}

	if req.Priority != nil && !req.Priority.IsValid() {
		return utils.NewBadRequestError("invalid priority")
	}

	if req.Title != nil {
		existingTask.Title = *req.Title
	}

	if req.Description != nil {
		existingTask.Description = req.Description
	}

	if req.Status != nil {
		existingTask.Status = *req.Status
	}

	if req.Priority != nil {
		existingTask.Priority = *req.Priority
	}

	if req.AssigneeID != nil {
		existingTask.AssigneeID = req.AssigneeID
	}

	if req.DueDate != nil {
		now := time.Now()
		if req.DueDate.Before(now) {
			return utils.NewBadRequestError("due date cannot be in the past")
		}
		existingTask.DueDate = req.DueDate
	}

	if err := t.repo.UpdateTask(ctx, *existingTask); err != nil {
		log.Error("failed to update task", zap.Error(err))
		return err
	}

	return nil
}

func (t *TaskInteractor) DeleteTask(ctx context.Context, taskID, userID string) error {
	log := logger.FromContext(ctx)

	task, err := t.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return utils.NotFoundError("task not found")
		}

		log.Error("failed to fetch task", zap.Error(err))
		return err
	}

	project, err := t.projectRepo.GetProjectByID(ctx, task.ProjectID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return utils.NotFoundError("project not found")
		}

		log.Error("failed to fetch project", zap.Error(err))
		return err
	}

	if task.CreatedBy != userID && project.OwnerID != userID {
		log.Warn("unauthorized delete attempt",
			zap.String("task_id", taskID),
			zap.String("user_id", userID),
		)
		return utils.NewUnauthorizedError("not allowed to delete this task")
	}

	if err := t.repo.DeleteTask(ctx, taskID); err != nil {
		log.Error("failed to delete task", zap.Error(err))
		return err
	}

	return nil
}

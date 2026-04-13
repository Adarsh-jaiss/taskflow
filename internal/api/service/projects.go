package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/adarsh-jaiss/zomato/internal/api/repository"
	"github.com/adarsh-jaiss/zomato/internal/api/types/dto"
	"github.com/adarsh-jaiss/zomato/internal/api/types/models"
	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"github.com/adarsh-jaiss/zomato/pkg/utils"
	"go.uber.org/zap"
)

type IProjectInteractor interface {
	CreateProject(ctx context.Context, req dto.CreateProjectRequest, userID string) error
	DeleteProject(ctx context.Context, projectID, userID string) error
	UpdateProject(ctx context.Context, req dto.UpdateProjectRequest, projectID, userID string) error
	GetProjectsByUser(ctx context.Context, userID string, page, limit int) ([]dto.ProjectResponse, error)
	GetProjectByID(ctx context.Context, projectID string) (*dto.ProjectResponse, error)
	GetProjectStats(ctx context.Context, projectID string) (*dto.ProjectStatsResponse, error)
}

type ProjectInteractor struct {
	repo     repository.ProjectRepository
	taskRepo repository.Tasks
}

func NewProjectInteractor(r repository.ProjectRepository, t repository.Tasks) IProjectInteractor {
	return &ProjectInteractor{
		repo:     r,
		taskRepo: t,
	}
}

func (p *ProjectInteractor) CreateProject(ctx context.Context, req dto.CreateProjectRequest, userID string) error {
	log := logger.FromContext(ctx)

	project := models.Project{
		Name:        req.Name,
		Description: req.Description,
		OwnerID:     userID,
	}
	if err := p.repo.CreateProject(ctx, project); err != nil {
		log.Error("error creating project", zap.Error(err))
		return err
	}
	return nil
}

func (p *ProjectInteractor) UpdateProject(ctx context.Context, req dto.UpdateProjectRequest, projectID, userID string) error {
	log := logger.FromContext(ctx)

	project, err := p.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		log.Error("failed to fetch project", zap.Error(err))
		if errors.Is(err, sql.ErrNoRows) {
			return utils.NotFoundError("project not found")
		}
		return err
	}

	if project.OwnerID != userID {
		log.Warn("unauthorized update attempt",
			zap.String("project_id", projectID),
			zap.String("user_id", userID),
		)
		return utils.NewUnauthorizedError("user is not allowed to update this project")
	}

	if req.Name != nil {
		project.Name = *req.Name
	}

	if req.Description != nil {
		project.Description = req.Description
	}

	err = p.repo.UpdateProject(ctx, *project)
	if err != nil {
		log.Error("failed to update project", zap.Error(err))
		return err
	}

	return nil
}

func (p *ProjectInteractor) DeleteProject(ctx context.Context, projectID, userID string) error {
	log := logger.FromContext(ctx)
	project, err := p.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		log.Error("failed to fetch project", zap.Error(err))
		if errors.Is(err, sql.ErrNoRows) {
			return utils.NotFoundError("project not found")
		}
		return err
	}

	if project.OwnerID != userID {
		log.Warn("unauthorized update attempt",
			zap.String("project_id", projectID),
			zap.String("user_id", userID),
		)
		return utils.NewUnauthorizedError("user is not allowed to delete this project")
	}

	if err := p.repo.DeleteProject(ctx, projectID); err != nil {
		log.Error("error deleting project", zap.Error(err))
		return err
	}
	return nil
}

func (p *ProjectInteractor) GetProjectsByUser(ctx context.Context, userID string, page, limit int) ([]dto.ProjectResponse, error) {
	log := logger.FromContext(ctx)

	response, err := p.repo.GetProjectsByUser(ctx, userID, page, limit)
	if err != nil {
		log.Error("failed to fetch projects", zap.Error(err), zap.String("user_id", userID))
		return nil, err
	}

	projects := make([]dto.ProjectResponse, 0, len(response))

	for _, r := range response {
		var tasks []dto.TaskResponse
		for _, t := range r.Tasks {
			task := dto.TaskResponse{
				ID:          t.ID,
				Title:       t.Title,
				Description: t.Description,
				Status:      t.Status,
				Priority:    t.Priority,
				AssigneeID:  t.AssigneeID,
				DueDate:     t.DueDate,
				CreatedAt:   t.CreatedAt,
				UpdatedAt:   t.UpdatedAt,
			}
			tasks = append(tasks, task)
		}

		project := dto.ProjectResponse{
			ID:          r.ID,
			Name:        r.Name,
			Description: r.Description,
			OwnerID:     r.OwnerID,
			CreatedAt:   r.CreatedAt,
			Tasks:       tasks,
		}

		projects = append(projects, project)
	}

	return projects, nil
}

func (p *ProjectInteractor) GetProjectByID(ctx context.Context, projectID string) (*dto.ProjectResponse, error) {
	log := logger.FromContext(ctx)

	project, err := p.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		log.Error("failed to fetch project", zap.Error(err), zap.String("project_id", projectID))
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utils.NotFoundError("project not found")
		}
		return nil, err
	}

	var tasks []dto.TaskResponse
	for _, t := range project.Tasks {
		task := dto.TaskResponse{
			ID:          t.ID,
			Title:       t.Title,
			Description: t.Description,
			Status:      t.Status,
			Priority:    t.Priority,
			AssigneeID:  t.AssigneeID,
			DueDate:     t.DueDate,
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		}
		tasks = append(tasks, task)
	}

	response := &dto.ProjectResponse{
		ID:          project.ID,
		Name:        project.Name,
		Description: project.Description,
		OwnerID:     project.OwnerID,
		CreatedAt:   project.CreatedAt,
		Tasks:       tasks,
	}

	return response, nil
}

func (p *ProjectInteractor) GetProjectStats(ctx context.Context, projectID string) (*dto.ProjectStatsResponse, error) {
	log := logger.FromContext(ctx)

	statusStats, err := p.taskRepo.GetTaskStatsByStatus(ctx, projectID)
	if err != nil {
		log.Error("failed to fetch status stats", zap.Error(err))
		return nil, err
	}

	assigneeStats, err := p.taskRepo.GetTaskStatsByAssignee(ctx, projectID)
	if err != nil {
		log.Error("failed to fetch assignee stats", zap.Error(err))
		return nil, err
	}

	dtoAssigneeStats := make([]dto.AssigneeStats, len(assigneeStats))
	for i, stat := range assigneeStats {
		dtoAssigneeStats[i] = dto.AssigneeStats(stat)
	}

	return &dto.ProjectStatsResponse{
		ByStatus:   statusStats,
		ByAssignee: dtoAssigneeStats,
	}, nil
}

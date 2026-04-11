package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/adarsh-jaiss/zomato/internal/api/types/models"
	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

type Projects interface {
	CreateProject(ctx context.Context, project models.Project) error
	UpdateProject(ctx context.Context, project models.Project) error
	DeleteProject(ctx context.Context, id string) error
	GetProjectsByUser(ctx context.Context, userID string, page, limit int) ([]models.Project, error)
	GetProjectByID(ctx context.Context, id string) (*models.Project, error)
}

var _ Projects = (*ProjectRepository)(nil)

type ProjectRepository struct {
	DB *sql.DB
}

func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{
		DB: db,
	}
}

func (p *ProjectRepository) CreateProject(ctx context.Context, project models.Project) error {
	log := logger.FromContext(ctx)
	query := `INSERT INTO projects (
		name,
		description,
		owner_id
	) VALUES ($1,$2,$3);`

	result, err := p.DB.ExecContext(ctx, query, project.Name, project.Description, project.OwnerID)
	if err != nil {
		log.Error("failed to create project", zap.Error(err))
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		log.Error("failed to fetch rows affected", zap.Error(err))
		return err
	}
	if rows == 0 {
		log.Error("no rows inserted")
		return fmt.Errorf("failed to create user")
	}

	return nil
}

func (p *ProjectRepository) UpdateProject(ctx context.Context, project models.Project) error {
	log := logger.FromContext(ctx)

	query := "UPDATE projects SET "
	args := []interface{}{}
	argPos := 1

	if project.Name != "" {
		query += fmt.Sprintf("name = $%d, ", argPos)
		args = append(args, project.Name)
		argPos++
	}

	if project.Description != nil {
		query += fmt.Sprintf("description = $%d, ", argPos)
		args = append(args, project.Description)
		argPos++
	}
	if len(args) == 0 {
		log.Debug("no fields to update")
		return nil
	}
	query = query[:len(query)-2]

	query += fmt.Sprintf(" WHERE id = $%d", argPos)
	args = append(args, project.ID)

	res, err := p.DB.ExecContext(ctx, query, args...)
	if err != nil {
		log.Error("failed to update project", zap.Error(err))
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		log.Error("failed to get rows affected", zap.Error(err))
		return err
	}

	if rows == 0 {
		log.Debug("project not found", zap.String("project_id", project.ID))
		return sql.ErrNoRows
	}

	return nil
}

func (p *ProjectRepository) DeleteProject(ctx context.Context, id string) error {
	log := logger.FromContext(ctx)
	query := `DELETE FROM projects WHERE id=$1;`

	res, err := p.DB.ExecContext(ctx, query, id)
	if err != nil {
		log.Error("failed to delete project", zap.String("project_id", id), zap.Error(err))
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		log.Error("failed to get rows affected", zap.Error(err))
		return err
	}

	if rows == 0 {
		log.Debug("project not found", zap.String("project_id", id))
		return sql.ErrNoRows
	}

	return nil

}

func (p *ProjectRepository) GetProjectsByUser(ctx context.Context, userID string, page, limit int) ([]models.Project, error) {
	log := logger.FromContext(ctx)

	offset := (page - 1) * limit

	query := `
		SELECT p.id, p.name, p.description, p.owner_id, p.created_at
		FROM projects p
		WHERE p.owner_id = $1
		   OR EXISTS (
		       SELECT 1
		       FROM tasks t
		       WHERE t.project_id = p.id
		         AND t.assignee_id = $1
		   )
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3;
	`

	rows, err := p.DB.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		log.Error("failed to fetch projects", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var projects []models.Project
	projectMap := make(map[string]*models.Project)

	for rows.Next() {
		var project models.Project
		if err := rows.Scan(
			&project.ID,
			&project.Name,
			&project.Description,
			&project.OwnerID,
			&project.CreatedAt,
		); err != nil {
			log.Error("failed to scan project", zap.Error(err))
			return nil, err
		}

		project.Tasks = []models.Task{}
		projects = append(projects, project)
		projectMap[project.ID] = &projects[len(projects)-1]
	}

	if err := rows.Err(); err != nil {
		log.Error("rows iteration error", zap.Error(err))
		return nil, err
	}

	if len(projects) == 0 {
		return projects, nil
	}

	// fetch tasks for these projects
	var projectIDs []string
	for _, proj := range projects {
		projectIDs = append(projectIDs, proj.ID)
	}

	taskQuery := `
		SELECT id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at
		FROM tasks
		WHERE project_id = ANY($1);
	`

	taskRows, err := p.DB.QueryContext(ctx, taskQuery, pq.Array(projectIDs))
	if err != nil {
		log.Error("failed to fetch tasks", zap.Error(err))
		return nil, err
	}
	defer taskRows.Close()

	for taskRows.Next() {
		var t models.Task
		var projectID string

		if err := taskRows.Scan(
			&t.ID,
			&t.Title,
			&t.Description,
			&t.Status,
			&t.Priority,
			&projectID,
			&t.AssigneeID,
			&t.DueDate,
			&t.CreatedAt,
			&t.UpdatedAt,
		); err != nil {
			log.Error("failed to scan task", zap.Error(err))
			return nil, err
		}

		if proj, ok := projectMap[projectID]; ok {
			proj.Tasks = append(proj.Tasks, t)
		}
	}

	return projects, nil
}

func (p *ProjectRepository) GetProjectByID(ctx context.Context, id string) (*models.Project, error) {
	log := logger.FromContext(ctx)

	projectQuery := `
		SELECT id, name, description, owner_id, created_at
		FROM projects
		WHERE id = $1;
	`
	tasksQuery := `
		SELECT id, title, description, status, priority, assignee_id, due_date, created_at, updated_at
		FROM tasks
		WHERE project_id = $1;
	`

	var project models.Project
	err := p.DB.QueryRowContext(ctx, projectQuery, id).Scan(
		&project.ID,
		&project.Name,
		&project.Description,
		&project.OwnerID,
		&project.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Debug("project not found", zap.String("project_id", id))
			return nil, sql.ErrNoRows
		}
		log.Error("failed to fetch project", zap.Error(err))
		return nil, err
	}

	rows, err := p.DB.QueryContext(ctx, tasksQuery, id)
	if err != nil {
		log.Error("failed to fetch tasks", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task

	for rows.Next() {
		var t models.Task
		err := rows.Scan(
			&t.ID,
			&t.Title,
			&t.Description,
			&t.Status,
			&t.Priority,
			&t.AssigneeID,
			&t.DueDate,
			&t.CreatedAt,
			&t.UpdatedAt,
		)
		if err != nil {
			log.Error("failed to scan task", zap.Error(err))
			return nil, err
		}
		tasks = append(tasks, t)
	}
	project.Tasks = tasks

	return &project, nil
}

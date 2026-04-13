package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/adarsh-jaiss/zomato/internal/api/types/models"
	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"go.uber.org/zap"
)

type Tasks interface {
	GetTasks(ctx context.Context, projectID, status, assignee string, page, limit int) ([]models.Task, error)
	CreateTask(ctx context.Context, task models.Task) error
	UpdateTask(ctx context.Context, task models.Task) error
	DeleteTask(ctx context.Context, taskID string) error
	GetTaskStatsByStatus(ctx context.Context, projectID string) (map[string]int, error)
	GetTaskStatsByAssignee(ctx context.Context, projectID string) ([]models.AssigneeStats, error)
}

var _ Tasks = (*TasksRepository)(nil)

type TasksRepository struct {
	DB *sql.DB
}

func NewTaskRepository(db *sql.DB) *TasksRepository {
	return &TasksRepository{
		DB: db,
	}
}

func (t *TasksRepository) GetTasks(ctx context.Context, projectID, status, assignee string, page, limit int) ([]models.Task, error) {
	log := logger.FromContext(ctx)

	offset := (page - 1) * limit

	query := `
		SELECT id, title, description, status, priority, assignee_id, due_date, created_at, updated_at
		FROM tasks
		WHERE project_id = $1
	`

	args := []interface{}{projectID}
	argPos := 2

	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", argPos)
		args = append(args, status)
		argPos++
	}

	if assignee != "" {
		query += fmt.Sprintf(" AND assignee_id = $%d", argPos)
		args = append(args, assignee)
		argPos++
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argPos, argPos+1)
	args = append(args, limit, offset)

	rows, err := t.DB.QueryContext(ctx, query, args...)
	if err != nil {
		log.Error("failed to fetch tasks", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task

	for rows.Next() {
		var task models.Task

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.Priority,
			&task.AssigneeID,
			&task.DueDate,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			log.Error("failed to scan task", zap.Error(err))
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		log.Error("rows iteration error", zap.Error(err))
		return nil, err
	}

	return tasks, nil
}

func (t *TasksRepository) CreateTask(ctx context.Context, task models.Task) error {
	log := logger.FromContext(ctx)

	query := `
		INSERT INTO tasks (
			title,
			description,
			status,
			priority,
			project_id,
			assignee_id,
			due_date,
			created_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7,$8);
	`

	result, err := t.DB.ExecContext(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.ProjectID,
		task.AssigneeID,
		task.DueDate,
		task.CreatedBy,
	)

	if err != nil {
		log.Error("failed to create task", zap.Error(err))
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		log.Error("failed to fetch rows affected", zap.Error(err))
		return err
	}
	if rows == 0 {
		log.Error("no rows inserted")
		return fmt.Errorf("failed to create task")
	}

	return nil
}

func (t *TasksRepository) UpdateTask(ctx context.Context, task models.Task) error {
	log := logger.FromContext(ctx)

	query := `
	UPDATE tasks SET
		title = $1,
		description = $2,
		status = $3,
		priority = $4,
		assignee_id = $5,
		due_date = $6
	WHERE id = $7;
	`

	res, err := t.DB.ExecContext(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.AssigneeID,
		task.DueDate,
		task.ID,
	)
	if err != nil {
		log.Error("failed to update task", zap.Error(err))
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (t *TasksRepository) DeleteTask(ctx context.Context, taskID string) error {
	log := logger.FromContext(ctx)
	query := `DELETE FROM tasks WHERE id=$1`

	res, err := t.DB.ExecContext(ctx, query, taskID)
	if err != nil {
		log.Error("failed to delete task", zap.String("task_id", taskID), zap.Error(err))
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		log.Error("failed to get rows affected", zap.Error(err))
		return err
	}

	if rows == 0 {
		log.Debug("task not found", zap.String("task_id", taskID))
		return sql.ErrNoRows
	}
	return nil
}

func (t *TasksRepository) GetTaskByID(ctx context.Context, taskID string) (*models.Task, error) {
	log := logger.FromContext(ctx)

	query := `
		SELECT id, title, description, status, priority, project_id, assignee_id, due_date,created_by, created_at, updated_at
		FROM tasks
		WHERE id = $1;
	`

	var task models.Task

	err := t.DB.QueryRowContext(ctx, query, taskID).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.Priority,
		&task.ProjectID,
		&task.AssigneeID,
		&task.DueDate,
		&task.CreatedBy,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			log.Debug("task not found", zap.String("task_id", taskID))
			return &models.Task{}, sql.ErrNoRows
		}

		log.Error("failed to fetch task", zap.Error(err))
		return &models.Task{}, err
	}

	return &task, nil
}

func (t *TasksRepository) GetTaskStatsByStatus(ctx context.Context, projectID string) (map[string]int, error) {
	query := `
		SELECT status, COUNT(*)
		FROM tasks
		WHERE project_id = $1
		GROUP BY status;
	`

	rows, err := t.DB.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := map[string]int{
		"todo":        0,
		"in_progress": 0,
		"done":        0,
	}

	for rows.Next() {
		var status string
		var count int

		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}

		result[status] = count
	}

	return result, nil
}

func (t *TasksRepository) GetTaskStatsByAssignee(ctx context.Context, projectID string) ([]models.AssigneeStats, error) {
	query := `
		SELECT assignee_id, COUNT(*)
		FROM tasks
		WHERE project_id = $1
		GROUP BY assignee_id;
	`

	rows, err := t.DB.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.AssigneeStats

	for rows.Next() {
		var r models.AssigneeStats

		if err := rows.Scan(&r.AssigneeID, &r.Count); err != nil {
			return nil, err
		}

		result = append(result, r)
	}

	return result, nil
}

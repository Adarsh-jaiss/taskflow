package controllers

import (
	"strconv"

	"github.com/adarsh-jaiss/zomato/internal/api/service"
	"github.com/adarsh-jaiss/zomato/internal/api/types/dto"
	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"github.com/adarsh-jaiss/zomato/pkg/utils"
	appvalidator "github.com/adarsh-jaiss/zomato/pkg/validator"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type TaskController struct {
	ITaskInteractor service.ITaskInteractor
}

func NewTaskController(u service.ITaskInteractor) *TaskController {
	return &TaskController{
		ITaskInteractor: u,
	}
}

// GetTasks godoc
// @Summary List tasks
// @Description List tasks for a project with optional filters and pagination
// @Tags tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Param status query string false "Task status (todo, in_progress, done)"
// @Param assignee query string false "Assignee ID"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /v1/projects/{id}/tasks [get]
func (t *TaskController) GetTasks(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx)

	projectID := c.Param("id")
	if projectID == "" {
		utils.JSONError(c, 400, "BAD_REQUEST", "project id is required")
		return
	}

	status := c.Query("status")
	assignee := c.Query("assignee")

	page := 1
	limit := 30

	if v := c.Query("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			page = p
		}
	}

	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n > 0 {
				limit = n
			}
			if limit > 100 {
				limit = 100
			}
		}
	}

	tasks, err := t.ITaskInteractor.GetTasks(ctx, projectID, status, assignee, page, limit+1)
	if err != nil {
		log.Error("failed to fetch tasks", zap.Error(err))
		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}

		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	hasMore := false
	if len(tasks) > limit {
		hasMore = true
		tasks = tasks[:limit]
	}

	utils.JSONSuccess(c, 200, gin.H{
		"tasks":    tasks,
		"page":     page,
		"limit":    limit,
		"has_more": hasMore,
	})
}

// CreateTask godoc
// @Summary Create task
// @Description Create a task inside a project
// @Tags tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Param request body dto.CreateTaskRequest true "Task payload"
// @Success 201 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /v1/projects/{id}/tasks [post]
func (t *TaskController) CreateTask(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx)

	projectID := c.Param("id")
	if projectID == "" {
		utils.JSONError(c, 400, "BAD_REQUEST", "project id is required")
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		utils.JSONFromHTTPError(c, utils.NewUnauthorizedError("user not found in context"))
		return
	}

	userID, ok := userIDVal.(string)
	if !ok {
		utils.JSONFromHTTPError(c, utils.NewUnauthorizedError("invalid user id"))
		return
	}

	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("invalid request body", zap.Error(err))

		fields := appvalidator.FieldErrors(err)
		if len(fields) == 0 {
			fields = map[string]string{"body": "invalid JSON"}
		}

		utils.JSONValidationError(c, fields)
		return
	}

	if err := t.ITaskInteractor.CreateTask(ctx, projectID, req, userID); err != nil {
		log.Error("failed to create task", zap.Error(err))

		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}

		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	utils.JSONSuccess(c, 201, gin.H{
		"message": "task created successfully",
	})
}

// UpdateTask godoc
// @Summary Update task
// @Description Update task fields (partial update)
// @Tags tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Param request body dto.UpdateTaskRequest true "Update payload"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /v1/tasks/{id} [patch]
func (t *TaskController) UpdateTask(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx)

	taskID := c.Param("id")
	if taskID == "" {
		utils.JSONError(c, 400, "BAD_REQUEST", "task id is required")
		return
	}

	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("invalid request body", zap.Error(err))

		fields := appvalidator.FieldErrors(err)
		if len(fields) == 0 {
			fields = map[string]string{"body": "invalid JSON"}
		}

		utils.JSONValidationError(c, fields)
		return
	}

	if req.Title == nil && req.Description == nil &&
		req.Status == nil && req.Priority == nil &&
		req.AssigneeID == nil && req.DueDate == nil {
		log.Debug("nothing to update in req body", zap.Any("req_body", req))
		utils.JSONError(c, 400, "BAD_REQUEST", "nothing to update")
		return
	}

	if err := t.ITaskInteractor.UpdateTask(ctx, req, taskID); err != nil {
		log.Error("failed to update task", zap.Error(err))

		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}

		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	utils.JSONSuccess(c, 200, gin.H{
		"message": "task updated successfully",
	})
}

// DeleteTask godoc
// @Summary Delete task
// @Description Delete a task (project owner or task creator only)
// @Tags tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /v1/tasks/{id} [delete]
func (t *TaskController) DeleteTask(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx)

	taskID := c.Param("id")
	if taskID == "" {
		utils.JSONError(c, 400, "BAD_REQUEST", "task id is required")
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		utils.JSONFromHTTPError(c, utils.NewUnauthorizedError("user not found in context"))
		return
	}

	userID, ok := userIDVal.(string)
	if !ok {
		utils.JSONFromHTTPError(c, utils.NewUnauthorizedError("invalid user id"))
		return
	}

	if err := t.ITaskInteractor.DeleteTask(ctx, taskID, userID); err != nil {
		log.Error("failed to delete task", zap.Error(err))

		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}

		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	utils.JSONSuccess(c, 200, gin.H{
		"message": "task deleted successfully",
	})
}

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

type ProjectController struct {
	IProjectInteractor service.IProjectInteractor
}

func NewProjectController(u service.IProjectInteractor) *ProjectController {
	return &ProjectController{
		IProjectInteractor: u,
	}
}

// CreateProject godoc
// @Summary Create a new project
// @Description Create a project for the authenticated user
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateProjectRequest true "Project payload"
// @Success 201 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /v1/projects [post]
func (p *ProjectController) CreateProject(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx)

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

	var project dto.CreateProjectRequest
	if err := c.ShouldBindJSON(&project); err != nil {
		log.Error("invalid request body", zap.Error(err))
		fields := appvalidator.FieldErrors(err)
		if len(fields) == 0 {
			fields = map[string]string{"body": "invalid JSON"}
		}
		utils.JSONValidationError(c, fields)
		return
	}

	err := p.IProjectInteractor.CreateProject(ctx, project, userID)
	if err != nil {
		log.Error("failed to create project", zap.Error(err))
		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}
		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	utils.JSONSuccess(c, 201, gin.H{
		"message": "project created successfully",
	})

}

// UpdateProject godoc
// @Summary Update project
// @Description Update project name or description (owner only)
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Param request body dto.UpdateProjectRequest true "Update payload"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /v1/projects/{id} [patch]
func (p *ProjectController) UpdateProject(c *gin.Context) {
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

	var req dto.UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("invalid request body", zap.Error(err))
		fields := appvalidator.FieldErrors(err)
		if len(fields) == 0 {
			fields = map[string]string{"body": "invalid JSON"}
		}

		utils.JSONValidationError(c, fields)
		return
	}

	if req.Name == nil && req.Description == nil {
		utils.JSONError(c, 400, "BAD_REQUEST", "nothing to update")
		return
	}

	err := p.IProjectInteractor.UpdateProject(ctx, req, projectID, userID)
	if err != nil {
		log.Error("failed to update project", zap.Error(err))

		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}

		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	utils.JSONSuccess(c, 200, gin.H{
		"message": "project updated successfully",
	})
}

// DeleteProject godoc
// @Summary Delete project
// @Description Delete a project and its tasks (owner only)
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /v1/projects/{id} [delete]
func (p *ProjectController) DeleteProject(c *gin.Context) {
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

	err := p.IProjectInteractor.DeleteProject(ctx, projectID, userID)
	if err != nil {
		log.Error("failed to delete project", zap.Error(err))

		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}
		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	utils.JSONSuccess(c, 200, gin.H{
		"message": "project deleted successfully",
	})
}

// GetProjects godoc
// @Summary List projects
// @Description List projects the current user owns or has tasks in
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.SuccessResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /v1/projects [get]
func (p *ProjectController) GetProjects(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx)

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

	page := 1
	limit := 30

	if v := c.Query("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			page = n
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

	projects, err := p.IProjectInteractor.GetProjectsByUser(ctx, userID, page, limit+1)
	if err != nil {
		log.Error("failed to fetch projects", zap.Error(err))

		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}

		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	hasMore := false
	if len(projects) > limit {
		hasMore = true
		projects = projects[:limit]
	}

	utils.JSONSuccess(c, 200, gin.H{
		"projects": projects,
		"page":     page,
		"limit":    limit,
		"has_more":hasMore,
	})
}

// GetProjectByID godoc
// @Summary Get project details
// @Description Get a project along with its tasks
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /v1/projects/{id} [get]
func (p *ProjectController) GetProjectByID(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx)

	projectID := c.Param("id")
	if projectID == "" {
		utils.JSONError(c, 400, "BAD_REQUEST", "project id is required")
		return
	}

	project, err := p.IProjectInteractor.GetProjectByID(ctx, projectID)
	if err != nil {
		log.Error("failed to fetch project", zap.Error(err), zap.String("project_id", projectID))

		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}

		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	utils.JSONSuccess(c, 200, project)
}

// GetProjectStats godoc
// @Summary Get project stats
// @Description Get task statistics for a project (counts by status and by assignee)
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Success 200 {object} utils.SuccessResponse{data=dto.ProjectStatsResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /v1/projects/{id}/stats [get]
func (p *ProjectController) GetProjectStats(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx)

	projectID := c.Param("id")
	if projectID == "" {
		utils.JSONError(c, 400, "BAD_REQUEST", "project id is required")
		return
	}

	stats, err := p.IProjectInteractor.GetProjectStats(ctx, projectID)
	if err != nil {
		log.Error("failed to fetch stats", zap.Error(err))

		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}

		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	utils.JSONSuccess(c, 200, stats)
}

package routes

import (
	"database/sql"
	"net/http"

	_ "github.com/adarsh-jaiss/zomato/docs"
	"github.com/adarsh-jaiss/zomato/internal/api/controllers"
	"github.com/adarsh-jaiss/zomato/internal/api/middleware"
	"github.com/adarsh-jaiss/zomato/internal/api/repository"
	"github.com/adarsh-jaiss/zomato/internal/api/service"

	"github.com/adarsh-jaiss/zomato/pkg/config"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	customValidator "github.com/adarsh-jaiss/zomato/pkg/validator"
)

func Routes(db *sql.DB, log *zap.Logger, atomicLevel zap.AtomicLevel, cfg *config.Config) {
	authrepo := repository.NewUserAuthentication(db)
	authInteractor := service.NewUserAuthInteractor(authrepo)
	authController := controllers.NewUserAuthController(authInteractor)

	projectRepo := repository.NewProjectRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	projectInteractor := service.NewProjectInteractor(*projectRepo, taskRepo)
	projectController := controllers.NewProjectController(projectInteractor)

	taskInteractor := service.NewTasksInteractor(*taskRepo, *projectRepo)
	taskController := controllers.NewTaskController(taskInteractor)

	r := gin.Default()
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		customValidator.RegisterOnValidator(v)
	}

	v1 := r.Group("/v1")
	v1.Use(middleware.RequestLogger(log))

	v1.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})
	v1.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Example admin route to change log level
	admin := v1.Group("/admin")
	// admin.Use(middleware.AdminAuth()) // protect this
	admin.POST("/log-level", ChangeLogLevel(atomicLevel, log))

	auth := v1.Group("/auth")
	auth.POST("/register", authController.RegisterUser)
	auth.POST("/login", authController.LoginUser)

	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware())

	projects := protected.Group("/projects")

	projects.GET("", projectController.GetProjects)
	projects.POST("", projectController.CreateProject)
	projects.GET("/:id", projectController.GetProjectByID)
	projects.PATCH("/:id", projectController.UpdateProject)
	projects.DELETE("/:id", projectController.DeleteProject)
	projects.GET("/:id/stats", projectController.GetProjectStats)

	projects.GET("/:id/tasks", taskController.GetTasks)
	projects.POST("/:id/tasks", taskController.CreateTask)

	tasks := protected.Group("/tasks")
	tasks.PATCH("/:id", taskController.UpdateTask)
	tasks.DELETE("/:id", taskController.DeleteTask)

	r.Run()
}

func ChangeLogLevel(atomicLevel zap.AtomicLevel, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {

		type req struct {
			Level string `json:"level"`
		}

		var body req
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
			return
		}

		switch body.Level {
		case "debug":
			atomicLevel.SetLevel(zap.DebugLevel)
		case "info":
			atomicLevel.SetLevel(zap.InfoLevel)
		case "warn":
			atomicLevel.SetLevel(zap.WarnLevel)
		case "error":
			atomicLevel.SetLevel(zap.ErrorLevel)
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid level"})
			return
		}

		log.Info("Log level changed",
			zap.String("new_level", body.Level),
		)

		c.JSON(http.StatusOK, gin.H{"message": "log level updated"})
	}
}

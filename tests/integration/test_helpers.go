package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/adarsh-jaiss/zomato/internal/api/controllers"
	"github.com/adarsh-jaiss/zomato/internal/api/middleware"
	"github.com/adarsh-jaiss/zomato/internal/api/repository"
	"github.com/adarsh-jaiss/zomato/internal/api/service"
	db "github.com/adarsh-jaiss/zomato/internal/database"
	customValidator "github.com/adarsh-jaiss/zomato/pkg/validator"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	if _, currentFile, _, ok := runtime.Caller(0); ok {
		repoRoot := filepath.Join(filepath.Dir(currentFile), "..", "..")
		_ = godotenv.Overload(filepath.Join(repoRoot, ".env"))
	}

	host, ok := os.LookupEnv("POSTGRES_HOST")
	if !ok || host == "" {
		t.Skip("skipping integration test; POSTGRES_HOST is not set")
	}
	port, ok := os.LookupEnv("POSTGRES_PORT")
	if !ok || port == "" {
		t.Skip("skipping integration test; POSTGRES_PORT is not set")
	}
	name, ok := os.LookupEnv("POSTGRES_DB")
	if !ok || name == "" {
		t.Skip("skipping integration test; POSTGRES_DB is not set")
	}
	user, ok := os.LookupEnv("POSTGRES_USER")
	if !ok || user == "" {
		t.Skip("skipping integration test; POSTGRES_USER is not set")
	}
	pass, ok := os.LookupEnv("POSTGRES_PASSWORD")
	if !ok || pass == "" {
		t.Skip("skipping integration test; POSTGRES_PASSWORD is not set")
	}
	sslMode, ok := os.LookupEnv("DB_SSL_MODE")
	if !ok || sslMode == "" {
		t.Skip("skipping integration test; DB_SSL_MODE is not set")
	}

	dsn, err := db.CreateDSN(db.Config{
		Host:     host,
		Port:     port,
		DBName:   name,
		User:     user,
		Password: pass,
		SSLMode:  sslMode,
	})
	if err != nil {
		t.Fatalf("failed to create dsn: %v", err)
	}

	conn, err := db.NewConnection("postgres", dsn)
	if err != nil {
		t.Skipf("skipping integration test; postgres is not reachable (%v). run docker-compose up -d first", err)
	}
	return conn
}

func buildTestRouter(dbConn *sql.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.Recovery())

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		customValidator.RegisterOnValidator(v)
	}

	authRepo := repository.NewUserAuthentication(dbConn)
	authInteractor := service.NewUserAuthInteractor(authRepo)
	authController := controllers.NewUserAuthController(authInteractor)

	projectRepo := repository.NewProjectRepository(dbConn)
	taskRepo := repository.NewTaskRepository(dbConn)
	projectInteractor := service.NewProjectInteractor(*projectRepo, taskRepo)
	projectController := controllers.NewProjectController(projectInteractor)
	taskInteractor := service.NewTasksInteractor(*taskRepo, *projectRepo)
	taskController := controllers.NewTaskController(taskInteractor)

	v1 := r.Group("/v1")
	v1.Use(middleware.RequestLogger(zap.NewNop()))

	auth := v1.Group("/auth")
	auth.POST("/register", authController.RegisterUser)
	auth.POST("/login", authController.LoginUser)

	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware())

	projects := protected.Group("/projects")
	projects.POST("", projectController.CreateProject)
	projects.GET("/:id/tasks", taskController.GetTasks)
	projects.POST("/:id/tasks", taskController.CreateTask)

	return r
}

func resetTestData(t *testing.T, dbConn *sql.DB) {
	t.Helper()
	if _, err := dbConn.Exec(`TRUNCATE TABLE tasks, projects, users RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("failed to truncate tables: %v", err)
	}
}

func doJSONRequest(t *testing.T, router *gin.Engine, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("failed to encode request body: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

func parseJSON(t *testing.T, rr *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var resp map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse json response: %v body=%s", err, rr.Body.String())
	}
	return resp
}

func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s_%d@example.com", prefix, time.Now().UnixNano())
}

func lookupUserIDByEmail(t *testing.T, dbConn *sql.DB, email string) string {
	t.Helper()
	var userID string
	if err := dbConn.QueryRow(`SELECT id::text FROM users WHERE email = $1`, email).Scan(&userID); err != nil {
		t.Fatalf("failed to query user id by email: %v", err)
	}
	return userID
}

func createProjectForOwner(t *testing.T, dbConn *sql.DB, ownerID string) string {
	t.Helper()
	var projectID string
	err := dbConn.QueryRow(
		`INSERT INTO projects (name, description, owner_id) VALUES ($1, $2, $3) RETURNING id::text`,
		"Integration Test Project",
		"project for task route tests",
		ownerID,
	).Scan(&projectID)
	if err != nil {
		t.Fatalf("failed to insert test project: %v", err)
	}
	return projectID
}

package integration

import (
	"fmt"
	"net/http"
	"os"
	"testing"
)

func TestTasksCreateAndListForProject(t *testing.T) {
	os.Setenv("JWT_ACCESS_TOKEN_SECRET", "integration-test-secret")
	dbConn := setupTestDB(t)
	defer dbConn.Close()
	resetTestData(t, dbConn)

	router := buildTestRouter(dbConn)

	ownerEmail := uniqueEmail("project_owner")
	ownerPassword := "ownerpass123"
	registerOwner := map[string]any{
		"name":     "Project Owner",
		"email":    ownerEmail,
		"password": ownerPassword,
	}
	ownerRegResp := doJSONRequest(t, router, http.MethodPost, "/v1/auth/register", registerOwner, "")
	if ownerRegResp.Code != http.StatusCreated {
		t.Fatalf("owner register failed: status=%d body=%s", ownerRegResp.Code, ownerRegResp.Body.String())
	}

	loginOwner := map[string]any{
		"email":    ownerEmail,
		"password": ownerPassword,
	}
	ownerLoginResp := doJSONRequest(t, router, http.MethodPost, "/v1/auth/login", loginOwner, "")
	if ownerLoginResp.Code != http.StatusOK {
		t.Fatalf("owner login failed: status=%d body=%s", ownerLoginResp.Code, ownerLoginResp.Body.String())
	}
	ownerLoginParsed := parseJSON(t, ownerLoginResp)
	ownerData := ownerLoginParsed["data"].(map[string]any)
	ownerToken := ownerData["access_token"].(string)

	ownerID := lookupUserIDByEmail(t, dbConn, ownerEmail)
	projectID := createProjectForOwner(t, dbConn, ownerID)

	assigneeEmail := uniqueEmail("task_assignee")
	assigneeReg := map[string]any{
		"name":     "Task Assignee",
		"email":    assigneeEmail,
		"password": "assigneepass123",
	}
	assigneeResp := doJSONRequest(t, router, http.MethodPost, "/v1/auth/register", assigneeReg, "")
	if assigneeResp.Code != http.StatusCreated {
		t.Fatalf("assignee register failed: status=%d body=%s", assigneeResp.Code, assigneeResp.Body.String())
	}
	assigneeID := lookupUserIDByEmail(t, dbConn, assigneeEmail)

	createTaskBody := map[string]any{
		"title":       "Set up CI pipeline",
		"description": "Configure build, test, and lint checks",
		"status":      "todo",
		"priority":    "high",
		"assignee_id": assigneeID,
		"due_date":    "2026-05-25T18:00:00Z",
	}
	createPath := fmt.Sprintf("/v1/projects/%s/tasks", projectID)
	createResp := doJSONRequest(t, router, http.MethodPost, createPath, createTaskBody, ownerToken)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("create task failed: status=%d body=%s", createResp.Code, createResp.Body.String())
	}

	listPath := fmt.Sprintf("/v1/projects/%s/tasks?status=todo", projectID)
	listResp := doJSONRequest(t, router, http.MethodGet, listPath, nil, ownerToken)
	if listResp.Code != http.StatusOK {
		t.Fatalf("list tasks failed: status=%d body=%s", listResp.Code, listResp.Body.String())
	}

	listParsed := parseJSON(t, listResp)
	data, ok := listParsed["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected data object in list response, got %#v", listParsed["data"])
	}

	tasks, ok := data["tasks"].([]any)
	if !ok {
		t.Fatalf("expected tasks array, got %#v", data["tasks"])
	}
	if len(tasks) == 0 {
		t.Fatalf("expected at least one task in list response")
	}
}

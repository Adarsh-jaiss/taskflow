package integration

import (
	"net/http"
	"os"
	"testing"
)

func TestAuthRegisterAndLogin(t *testing.T) {
	os.Setenv("JWT_ACCESS_TOKEN_SECRET", "integration-test-secret")
	dbConn := setupTestDB(t)
	defer dbConn.Close()
	resetTestData(t, dbConn)

	router := buildTestRouter(dbConn)
	email := uniqueEmail("auth_user")

	registerBody := map[string]any{
		"name":     "Auth Tester",
		"email":    email,
		"password": "securepass123",
	}
	registerResp := doJSONRequest(t, router, http.MethodPost, "/v1/auth/register", registerBody, "")
	if registerResp.Code != http.StatusCreated {
		t.Fatalf("expected 201 for register, got %d body=%s", registerResp.Code, registerResp.Body.String())
	}

	loginBody := map[string]any{
		"email":    email,
		"password": "securepass123",
	}
	loginResp := doJSONRequest(t, router, http.MethodPost, "/v1/auth/login", loginBody, "")
	if loginResp.Code != http.StatusOK {
		t.Fatalf("expected 200 for login, got %d body=%s", loginResp.Code, loginResp.Body.String())
	}

	parsed := parseJSON(t, loginResp)
	data, ok := parsed["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected data object in login response, got %#v", parsed["data"])
	}
	token, ok := data["access_token"].(string)
	if !ok || token == "" {
		t.Fatalf("expected non-empty access token, got %#v", data["access_token"])
	}
}

func TestAuthLoginUnauthorizedForWrongPassword(t *testing.T) {
	os.Setenv("JWT_ACCESS_TOKEN_SECRET", "integration-test-secret")
	dbConn := setupTestDB(t)
	defer dbConn.Close()
	resetTestData(t, dbConn)

	router := buildTestRouter(dbConn)
	email := uniqueEmail("wrong_pass")

	registerBody := map[string]any{
		"name":     "Wrong Password User",
		"email":    email,
		"password": "correctpass123",
	}
	registerResp := doJSONRequest(t, router, http.MethodPost, "/v1/auth/register", registerBody, "")
	if registerResp.Code != http.StatusCreated {
		t.Fatalf("expected 201 for register, got %d body=%s", registerResp.Code, registerResp.Body.String())
	}

	loginBody := map[string]any{
		"email":    email,
		"password": "incorrectpass123",
	}
	loginResp := doJSONRequest(t, router, http.MethodPost, "/v1/auth/login", loginBody, "")
	if loginResp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid login, got %d body=%s", loginResp.Code, loginResp.Body.String())
	}
}

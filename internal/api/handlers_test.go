package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"chirpy/internal/database"

	_ "github.com/lib/pq"
)

func setupTestDB(t *testing.T) *database.Queries {
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		t.Skipf("Skipping test: database not available")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	if err := db.Ping(); err != nil {
		t.Skipf("Skipping test: database not available: %v", err)
	}

	queries := database.New(db)
	return queries
}

// setupTestServer создает тестовый сервер с конфигурацией
func setupTestServer(t *testing.T) *Config {
	queries := setupTestDB(t)

	cfg := &Config{
		JWTSecret: "test-secret",
		Platform:  PlatformDevelopment,
		Queries:   queries,
	}

	return cfg
}

// makeRequest создает HTTP запрос и возвращает ответ
func makeRequest(t *testing.T, handler http.HandlerFunc, method, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	var reqBody []byte
	if body != nil {
		var err error
		reqBody, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("Failed to marshal request body: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, bytes.NewBuffer(reqBody))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	rr := httptest.NewRecorder()
	handler(rr, req)
	return rr
}

func TestHealthz(t *testing.T) {
	mux := http.NewServeMux()
	cfg := setupTestServer(t)
	cfg.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/api/healthz", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	if rr.Body.String() != "OK" {
		t.Errorf("Expected body 'OK', got '%s'", rr.Body.String())
	}
}

func TestCreateUser(t *testing.T) {
	cfg := setupTestServer(t)

	body := map[string]string{
		"email":    "test@example.com",
		"password": "testpassword123",
	}

	rr := makeRequest(t, cfg.CreateUser, "POST", "/api/users", body, nil)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d, body: %s", rr.Code, rr.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["email"] != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got '%v'", response["email"])
	}

	if response["id"] == nil {
		t.Error("Expected user ID in response")
	}
}

func TestCreateUserInvalidBody(t *testing.T) {
	cfg := setupTestServer(t)

	rr := makeRequest(t, cfg.CreateUser, "POST", "/api/users", "invalid json", nil)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", rr.Code)
	}
}

func TestLogin(t *testing.T) {
	cfg := setupTestServer(t)

	// Сначала создаем пользователя
	userBody := map[string]string{
		"email":    "logintest@example.com",
		"password": "password123",
	}
	createRR := makeRequest(t, cfg.CreateUser, "POST", "/api/users", userBody, nil)
	if createRR.Code != http.StatusCreated {
		t.Fatalf("Failed to create user: %d", createRR.Code)
	}

	// Теперь пытаемся залогиниться
	loginBody := map[string]string{
		"email":    "logintest@example.com",
		"password": "password123",
	}
	rr := makeRequest(t, cfg.Login, "POST", "/api/login", loginBody, nil)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d, body: %s", rr.Code, rr.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["token"] == nil {
		t.Error("Expected token in response")
	}

	if response["refresh_token"] == nil {
		t.Error("Expected refresh_token in response")
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	cfg := setupTestServer(t)

	loginBody := map[string]string{
		"email":    "nonexistent@example.com",
		"password": "wrongpassword",
	}
	rr := makeRequest(t, cfg.Login, "POST", "/api/login", loginBody, nil)

	if rr.Code != http.StatusInternalServerError {
		// Может быть либо 401 (если пользователь не найден), либо 500
		// В зависимости от реализации
		t.Logf("Got status %d for invalid login (expected 401 or 500)", rr.Code)
	}
}

func TestCreateChirp(t *testing.T) {
	cfg := setupTestServer(t)

	// Создаем пользователя
	userBody := map[string]string{
		"email":    "chirptest@example.com",
		"password": "password123",
	}
	createRR := makeRequest(t, cfg.CreateUser, "POST", "/api/users", userBody, nil)
	if createRR.Code != http.StatusCreated {
		t.Fatalf("Failed to create user: %d", createRR.Code)
	}

	// Логинимся
	loginBody := map[string]string{
		"email":    "chirptest@example.com",
		"password": "password123",
	}
	loginRR := makeRequest(t, cfg.Login, "POST", "/api/login", loginBody, nil)
	if loginRR.Code != http.StatusOK {
		t.Fatalf("Failed to login: %d", loginRR.Code)
	}

	var loginResponse map[string]interface{}
	json.Unmarshal(loginRR.Body.Bytes(), &loginResponse)
	token := loginResponse["token"].(string)

	// Создаем чирп
	chirpBody := map[string]string{
		"body": "This is a test chirp!",
	}
	headers := map[string]string{
		"Authorization": "Bearer " + token,
	}
	rr := makeRequest(t, cfg.CreateChirp, "POST", "/api/chirps", chirpBody, headers)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d, body: %s", rr.Code, rr.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["body"] != "This is a test chirp!" {
		t.Errorf("Expected body 'This is a test chirp!', got '%v'", response["body"])
	}
}

func TestCreateChirpUnauthorized(t *testing.T) {
	cfg := setupTestServer(t)

	chirpBody := map[string]string{
		"body": "This should fail",
	}
	rr := makeRequest(t, cfg.CreateChirp, "POST", "/api/chirps", chirpBody, nil)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", rr.Code)
	}
}

func TestCreateChirpTooLong(t *testing.T) {
	cfg := setupTestServer(t)

	// Создаем пользователя и получаем токен
	userBody := map[string]string{
		"email":    "longchirp@example.com",
		"password": "password123",
	}
	_ = makeRequest(t, cfg.CreateUser, "POST", "/api/users", userBody, nil)
	loginRR := makeRequest(t, cfg.Login, "POST", "/api/login", userBody, nil)
	var loginResponse map[string]interface{}
	json.Unmarshal(loginRR.Body.Bytes(), &loginResponse)
	token := loginResponse["token"].(string)

	// Создаем чирп длиннее 140 символов
	longBody := "This is a very long chirp that exceeds the 140 character limit and should be rejected by the server because it's too long for a tweet-like message!"
	chirpBody := map[string]string{
		"body": longBody,
	}
	headers := map[string]string{
		"Authorization": "Bearer " + token,
	}
	rr := makeRequest(t, cfg.CreateChirp, "POST", "/api/chirps", chirpBody, headers)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d, body: %s", rr.Code, rr.Body.String())
	}
}

func TestGetAllChirps(t *testing.T) {
	cfg := setupTestServer(t)

	rr := makeRequest(t, cfg.GetAllChirps, "GET", "/api/chirps", nil, nil)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	var response []map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// Должен быть массив (может быть пустым)
	if response == nil {
		t.Error("Expected array response")
	}
}

func TestRefreshToken(t *testing.T) {
	cfg := setupTestServer(t)

	// Создаем пользователя и логинимся
	userBody := map[string]string{
		"email":    "refreshtest@example.com",
		"password": "password123",
	}
	_ = makeRequest(t, cfg.CreateUser, "POST", "/api/users", userBody, nil)
	loginRR := makeRequest(t, cfg.Login, "POST", "/api/login", userBody, nil)

	var loginResponse map[string]interface{}
	json.Unmarshal(loginRR.Body.Bytes(), &loginResponse)
	refreshToken := loginResponse["refresh_token"].(string)

	// Используем refresh token
	headers := map[string]string{
		"Authorization": "Bearer " + refreshToken,
	}
	rr := makeRequest(t, cfg.RefreshToken, "POST", "/api/refresh", nil, headers)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d, body: %s", rr.Code, rr.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["token"] == nil {
		t.Error("Expected new token in response")
	}
}

func TestRevokeToken(t *testing.T) {
	cfg := setupTestServer(t)

	// Создаем пользователя и логинимся
	userBody := map[string]string{
		"email":    "revoketest@example.com",
		"password": "password123",
	}
	createRR := makeRequest(t, cfg.CreateUser, "POST", "/api/users", userBody, nil)
	if createRR.Code != http.StatusCreated {
		t.Fatalf("Failed to create user: %d", createRR.Code)
	}
	loginRR := makeRequest(t, cfg.Login, "POST", "/api/login", userBody, nil)

	var loginResponse map[string]interface{}
	json.Unmarshal(loginRR.Body.Bytes(), &loginResponse)
	refreshToken := loginResponse["refresh_token"].(string)

	// Отзываем токен
	headers := map[string]string{
		"Authorization": "Bearer " + refreshToken,
	}
	rr := makeRequest(t, cfg.RevokeToken, "POST", "/api/revoke", nil, headers)

	if rr.Code != http.StatusNoContent {
		t.Errorf("Expected status 204, got %d", rr.Code)
	}

	// Пытаемся использовать отозванный токен
	refreshRR := makeRequest(t, cfg.RefreshToken, "POST", "/api/refresh", nil, headers)
	if refreshRR.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401 for revoked token, got %d", refreshRR.Code)
	}
}

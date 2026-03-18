package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"praktika/dto"
	"praktika/handler"
	"praktika/mocks"
	"praktika/middleware"
	"praktika/model"
	"praktika/service"
)

func init() {
	gin.SetMode(gin.TestMode)
}

const jwtSecret = "test-secret"

func hashPassword(p string) string {
	h, _ := bcrypt.GenerateFromPassword([]byte(p), bcrypt.MinCost)
	return string(h)
}

// setupAuthRouter создаёт Gin-роутер с ErrorHandler middleware для тестов AuthHandler.
func setupAuthRouter(repo *mocks.UserRepository) *gin.Engine {
	userSvc := service.NewUserService(repo)
	jwtSvc := service.NewJWTService(jwtSecret)
	h := handler.NewAuthHandler(userSvc, jwtSvc)

	r := gin.New()
	r.Use(middleware.ErrorHandler())
	r.POST("/auth/login", h.Login)
	r.POST("/auth/refresh", h.Refresh)
	return r
}

func postJSON(t *testing.T, r *gin.Engine, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	return rr
}

// --- Вход ---

func TestLogin_Success(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "admin").Return(&model.User{
		Username:     "admin",
		PasswordHash: hashPassword("password"),
	}, nil)

	rr := postJSON(t, setupAuthRouter(repo), "/auth/login", dto.LoginRequest{Username: "admin", Password: "password"})

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp dto.TokenResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
	assert.Equal(t, "Bearer", resp.TokenType)
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "admin").Return(&model.User{
		Username:     "admin",
		PasswordHash: hashPassword("password"),
	}, nil)

	rr := postJSON(t, setupAuthRouter(repo), "/auth/login", dto.LoginRequest{Username: "admin", Password: "wrong"})

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

func TestLogin_UserNotFound(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "nobody").Return((*model.User)(nil), nil)

	rr := postJSON(t, setupAuthRouter(repo), "/auth/login", dto.LoginRequest{Username: "nobody", Password: "pass"})

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

func TestLogin_InvalidJSON(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	r := setupAuthRouter(repo)

	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

// --- Обновление токенов ---

func TestRefresh_Success(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "admin").Return(&model.User{
		Username:     "admin",
		PasswordHash: hashPassword("password"),
	}, nil)

	r := setupAuthRouter(repo)

	// Сначала логинимся чтобы получить refresh token
	loginRR := postJSON(t, r, "/auth/login", dto.LoginRequest{Username: "admin", Password: "password"})
	require.Equal(t, http.StatusOK, loginRR.Code)

	var loginResp dto.TokenResponse
	require.NoError(t, json.NewDecoder(loginRR.Body).Decode(&loginResp))

	// Используем refresh token
	rr := postJSON(t, r, "/auth/refresh", dto.RefreshRequest{RefreshToken: loginResp.RefreshToken})

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp dto.TokenResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
}

func TestRefresh_InvalidToken(t *testing.T) {
	repo := mocks.NewUserRepository(t)

	rr := postJSON(t, setupAuthRouter(repo), "/auth/refresh", dto.RefreshRequest{RefreshToken: "bad.token.value"})

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

func TestRefresh_InvalidJSON(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	r := setupAuthRouter(repo)

	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestRefresh_EmptyToken(t *testing.T) {
	repo := mocks.NewUserRepository(t)

	rr := postJSON(t, setupAuthRouter(repo), "/auth/refresh", dto.RefreshRequest{RefreshToken: ""})

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

// --- Формат ответа ---

func TestLogin_ResponseFormat(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", mock.Anything).Return(&model.User{
		Username:     "admin",
		PasswordHash: hashPassword("password"),
	}, nil)

	rr := postJSON(t, setupAuthRouter(repo), "/auth/login", dto.LoginRequest{Username: "admin", Password: "password"})

	assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")

	var body map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&body))
	assert.Contains(t, body, "access_token")
	assert.Contains(t, body, "refresh_token")
	assert.Contains(t, body, "token_type")
}

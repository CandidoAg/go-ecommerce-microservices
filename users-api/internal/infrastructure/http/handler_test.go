package http_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"users-api/internal/domain"
	apihttp "users-api/internal/infrastructure/http"
	"users-api/internal/usecases"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type MockUserRepoForHandler struct {
	users       map[int64]*domain.User
	nextID      int64
	ShouldError bool
}

func NewMockUserRepoForHandler() *MockUserRepoForHandler {
	return &MockUserRepoForHandler{
		users:  make(map[int64]*domain.User),
		nextID: 1,
	}
}

func (m *MockUserRepoForHandler) Save(user *domain.User) error {
	if m.ShouldError {
		return errors.New("db error")
	}
	user.ID = m.nextID
	m.users[m.nextID] = user
	m.nextID++
	return nil
}

func (m *MockUserRepoForHandler) GetByID(id int64) (*domain.User, error) {
	if m.ShouldError {
		return nil, errors.New("db error")
	}
	return m.users[id], nil
}

func (m *MockUserRepoForHandler) GetAll() ([]domain.User, error) {
	if m.ShouldError {
		return nil, errors.New("db error")
	}
	var list []domain.User
	for _, u := range m.users {
		list = append(list, *u)
	}
	return list, nil
}

func setupTestRouter() (*gin.Engine, *MockUserRepoForHandler) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	repo := NewMockUserRepoForHandler()
	service := usecases.NewUserService(repo)
	handler := apihttp.NewUserHandler(service)

	r.GET("/status", handler.Status)
	r.POST("/users", handler.CreateUser)
	r.GET("/users/:id", handler.GetUserByID)
	r.GET("/users", handler.ListUsers)

	return r, repo
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	repo := NewMockUserRepoForHandler()
	service := usecases.NewUserService(repo)
	handler := apihttp.NewUserHandler(service)

	// Esto ejecuta explícitamente RegisterRoutes para cubrirlo
	handler.RegisterRoutes(r)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/status", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestStatusHandler(t *testing.T) {
	r, _ := setupTestRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/status", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "UP")
}

func TestCreateUserHandler_Success(t *testing.T) {
	r, _ := setupTestRouter()
	body, _ := json.Marshal(apihttp.CreateUserRequest{
		Name:  "Candi",
		Email: "candi@test.com",
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "Candi")
}

func TestCreateUserHandler_BadRequest(t *testing.T) {
	r, _ := setupTestRouter()
	body, _ := json.Marshal(apihttp.CreateUserRequest{
		Name: "",
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateUserHandler_ServiceError(t *testing.T) {
	r, repo := setupTestRouter()
	repo.ShouldError = true

	body, _ := json.Marshal(apihttp.CreateUserRequest{
		Name:  "Candi",
		Email: "candi@test.com",
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetUserByIDHandler_Success(t *testing.T) {
	r, repo := setupTestRouter()
	repo.users[1] = &domain.User{ID: 1, Name: "Candi", Email: "candi@test.com"}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users/1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Candi")
}

func TestGetUserByIDHandler_InvalidID(t *testing.T) {
	r, _ := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users/abc", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetUserByIDHandler_ServiceError(t *testing.T) {
	r, repo := setupTestRouter()
	repo.ShouldError = true

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users/1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGetUserByIDHandler_NotFound(t *testing.T) {
	r, _ := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users/999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestListUsersHandler_Success(t *testing.T) {
	r, repo := setupTestRouter()
	repo.users[1] = &domain.User{ID: 1, Name: "Candi", Email: "candi@test.com"}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Candi")
}

func TestListUsersHandler_ServiceError(t *testing.T) {
	r, repo := setupTestRouter()
	repo.ShouldError = true

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
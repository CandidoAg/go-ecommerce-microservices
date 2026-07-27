package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"notifications-api/internal/domain"
	infrathttp "notifications-api/internal/infrastructure/http"
	"notifications-api/internal/usecases"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	service := usecases.NewNotificationService()
	handler := infrathttp.NewNotificationHandler(service)

	r := gin.New()
	handler.RegisterRoutes(r)
	return r
}

func TestStatusHandler(t *testing.T) {
	r := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/status", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSendNotificationHandler_Success(t *testing.T) {
	r := setupTestRouter()

	notif := domain.Notification{
		UserID:  1,
		Email:   "user@test.com",
		Message: "Hola mundo",
	}
	body, _ := json.Marshal(notif)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSendNotificationHandler_BadRequestJSON(t *testing.T) {
	r := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer([]byte("invalid-json")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSendNotificationHandler_ServiceError(t *testing.T) {
	r := setupTestRouter()

	// Datos vacíos que harán fallar al service
	notif := domain.Notification{
		UserID:  1,
		Email:   "",
		Message: "",
	}
	body, _ := json.Marshal(notif)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
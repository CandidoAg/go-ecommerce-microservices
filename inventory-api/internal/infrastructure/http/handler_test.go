package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"inventory-api/internal/domain"
	infrathttp "inventory-api/internal/infrastructure/http"
	"inventory-api/internal/infrastructure/persistence"
	"inventory-api/internal/usecases"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestRouter() (*gin.Engine, *usecases.InventoryService) {
	gin.SetMode(gin.TestMode)
	repo, _ := persistence.NewSQLiteInventoryRepository(":memory:")
	service := usecases.NewInventoryService(repo)
	handler := infrathttp.NewInventoryHandler(service)

	r := gin.New()
	handler.RegisterRoutes(r)
	return r, service
}

func setAuthHeaders(req *http.Request) {
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req.Header.Set("X-User-ID", "123")
	req.Header.Set("X-User-Role", "admin")
	req.Header.Set("X-Request-ID", "test-request-id")
}

func TestStatusHandler(t *testing.T) {
	r, _ := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/status", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestCreateProduct_Success(t *testing.T) {
	r, _ := setupTestRouter()

	payload := map[string]interface{}{
		"name":  "Smartphone",
		"stock": 10,
		"price": 500.0,
	}
	body, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	setAuthHeaders(req)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestCreateProduct_BadRequest(t *testing.T) {
	r, _ := setupTestRouter()

	// JSON inválido por restricciones de binding (price <= 0)
	payload := map[string]interface{}{
		"name":  "Bad Product",
		"stock": 5,
		"price": -10.0,
	}
	body, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	setAuthHeaders(req)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListProducts_Success(t *testing.T) {
	r, service := setupTestRouter()
	service.CreateProduct("Tablet", 5, 300.0)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/products", nil)
	setAuthHeaders(req)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var products []domain.Product
	json.Unmarshal(w.Body.Bytes(), &products)
	assert.NotEmpty(t, products)
}

func TestGetProductByID(t *testing.T) {
	r, service := setupTestRouter()
	p, _ := service.CreateProduct("Monitor", 2, 150.0)

	// Caso éxito
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/products/1", nil)
	setAuthHeaders(req)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Caso ID inválido (no numérico)
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/products/abc", nil)
	setAuthHeaders(req2)
	r.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusBadRequest, w2.Code)

	// Caso No Encontrado
	w3 := httptest.NewRecorder()
	req3, _ := http.NewRequest("GET", "/products/999", nil)
	setAuthHeaders(req3)
	r.ServeHTTP(w3, req3)
	assert.Equal(t, http.StatusNotFound, w3.Code)

	_ = p
}

func TestDeductStock_Handler(t *testing.T) {
	r, service := setupTestRouter()
	service.CreateProduct("Teclado", 10, 50.0)

	// Caso Éxito
	payload := map[string]int{"quantity": 3}
	body, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/products/1/deduct", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	setAuthHeaders(req)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Caso ID inválido
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/products/abc/deduct", bytes.NewBuffer(body))
	req2.Header.Set("Content-Type", "application/json")
	setAuthHeaders(req2)
	r.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusBadRequest, w2.Code)

	// Caso JSON de deducción inválido
	w3 := httptest.NewRecorder()
	req3, _ := http.NewRequest("POST", "/products/1/deduct", bytes.NewBuffer([]byte("invalid")))
	req3.Header.Set("Content-Type", "application/json")
	setAuthHeaders(req3)
	r.ServeHTTP(w3, req3)
	assert.Equal(t, http.StatusBadRequest, w3.Code)

	// Caso Error de negocio (descontar más stock del disponible)
	payloadFail := map[string]int{"quantity": 100}
	bodyFail, _ := json.Marshal(payloadFail)
	w4 := httptest.NewRecorder()
	req4, _ := http.NewRequest("POST", "/products/1/deduct", bytes.NewBuffer(bodyFail))
	req4.Header.Set("Content-Type", "application/json")
	setAuthHeaders(req4)
	r.ServeHTTP(w4, req4)
	assert.Equal(t, http.StatusBadRequest, w4.Code)
}

func TestSecurityMiddlewares_UnauthorizedAndForbidden(t *testing.T) {
	r, _ := setupTestRouter()

	// Sin headers de Gateway Secret -> Debería fallar con 403 Forbidden
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/products", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusForbidden, w.Code)

	// Con Gateway Secret pero sin X-User-ID -> Debería fallar con 401 Unauthorized en ZeroTrust
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/products", nil)
	req2.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	r.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusUnauthorized, w2.Code)
}
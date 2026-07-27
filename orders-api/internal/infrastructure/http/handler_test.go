package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"orders-api/internal/domain"
	infrathttp "orders-api/internal/infrastructure/http"
	"orders-api/internal/usecases"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type MockExtService struct{}

func (m *MockExtService) CheckUser(userID int64) (bool, string, error) {
	if userID == 99 {
		return false, "", nil
	}
	return true, "user@test.com", nil
}

func (m *MockExtService) DeductStock(productID int64, quantity int) (float64, error) {
	if productID == 999 {
		return 0, assert.AnError
	}
	return 50.0 * float64(quantity), nil
}

func (m *MockExtService) SendNotification(userID int64, email, message string) error {
	return nil
}

type MockRepo struct {
	orders map[int64]*domain.Order
}

func (m *MockRepo) Save(o *domain.Order) error {
	o.ID = 1
	m.orders[o.ID] = o
	return nil
}

func (m *MockRepo) GetByID(id int64) (*domain.Order, error) {
	if id == 404 {
		return nil, nil
	}
	return m.orders[id], nil
}

func (m *MockRepo) GetAll() ([]domain.Order, error) {
	var list []domain.Order
	for _, o := range m.orders {
		list = append(list, *o)
	}
	return list, nil
}

func setupHandlerRouter() (*gin.Engine, *MockRepo) {
	gin.SetMode(gin.TestMode)
	repo := &MockRepo{orders: make(map[int64]*domain.Order)}
	repo.orders[1] = &domain.Order{ID: 1, UserID: 1, TotalPrice: 50.0, Status: "COMPLETED"}

	service := usecases.NewOrderService(repo, &MockExtService{})
	handler := infrathttp.NewOrderHandler(service)

	r := gin.New()
	handler.RegisterRoutes(r)
	return r, repo
}

func TestStatusHandler(t *testing.T) {
	r, _ := setupHandlerRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/status", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestCreateOrderHandler_Success(t *testing.T) {
	r, _ := setupHandlerRouter()

	payload := infrathttp.CreateOrderRequest{
		UserID: 1,
		Items:  []domain.OrderItem{{ProductID: 1, Quantity: 1}},
	}
	body, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req.Header.Set("X-User-ID", "1")
	req.Header.Set("X-User-Role", "admin")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestCreateOrderHandler_BadRequest(t *testing.T) {
	r, _ := setupHandlerRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer([]byte("invalid-json")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req.Header.Set("X-User-ID", "1")
	req.Header.Set("X-User-Role", "admin")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateOrderHandler_ServiceError(t *testing.T) {
	r, _ := setupHandlerRouter()

	// Forzar error de usuario no encontrado en el mock externo
	payload := infrathttp.CreateOrderRequest{
		UserID: 99,
		Items:  []domain.OrderItem{{ProductID: 1, Quantity: 1}},
	}
	body, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req.Header.Set("X-User-ID", "99")
	req.Header.Set("X-User-Role", "admin")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListOrdersHandler_Success(t *testing.T) {
	r, _ := setupHandlerRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/orders", nil)
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req.Header.Set("X-User-ID", "1")
	req.Header.Set("X-User-Role", "admin")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetOrderByIDHandler_Success(t *testing.T) {
	r, _ := setupHandlerRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/orders/1", nil)
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req.Header.Set("X-User-ID", "1")
	req.Header.Set("X-User-Role", "admin")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetOrderByIDHandler_InvalidID(t *testing.T) {
	r, _ := setupHandlerRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/orders/abc", nil)
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req.Header.Set("X-User-ID", "1")
	req.Header.Set("X-User-Role", "admin")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetOrderByIDHandler_NotFound(t *testing.T) {
	r, _ := setupHandlerRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/orders/404", nil)
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req.Header.Set("X-User-ID", "1")
	req.Header.Set("X-User-Role", "admin")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
package usecases_test

import (
	"errors"
	"testing"

	"orders-api/internal/domain"
	"orders-api/internal/usecases"

	"github.com/stretchr/testify/assert"
)

// MockOrderRepository simula la base de datos de órdenes en memoria
type MockOrderRepository struct {
	orders map[int64]*domain.Order
	nextID int64
}

func NewMockOrderRepository() *MockOrderRepository {
	return &MockOrderRepository{
		orders: make(map[int64]*domain.Order),
		nextID: 1,
	}
}

func (m *MockOrderRepository) Save(order *domain.Order) error {
	order.ID = m.nextID
	m.orders[m.nextID] = order
	m.nextID++
	return nil
}

func (m *MockOrderRepository) GetByID(id int64) (*domain.Order, error) {
	order, exists := m.orders[id]
	if !exists {
		return nil, nil
	}
	return order, nil
}

func (m *MockOrderRepository) GetAll() ([]domain.Order, error) {
	var list []domain.Order
	for _, o := range m.orders {
		list = append(list, *o)
	}
	return list, nil
}

// MockExternalService simula las llamadas HTTP a users, inventory y notifications
type MockExternalService struct {
	ShouldFailUser     bool
	ShouldFailStock    bool
	UserEmail          string
	ProductUnitPrice   float64
}

func (m *MockExternalService) CheckUser(userID int64) (bool, string, error) {
	if m.ShouldFailUser {
		return false, "", nil
	}
	email := m.UserEmail
	if email == "" {
		email = "test@candi.com"
	}
	return true, email, nil
}

func (m *MockExternalService) DeductStock(productID int64, quantity int) (float64, error) {
	if m.ShouldFailStock {
		return 0, errors.New("stock insuficiente")
	}
	price := m.ProductUnitPrice
	if price == 0 {
		price = 25.0
	}
	return price * float64(quantity), nil
}

func (m *MockExternalService) SendNotification(userID int64, email, message string) error {
	return nil
}

func TestCreateOrderSuccess(t *testing.T) {
	mockRepo := NewMockOrderRepository()
	mockExt := &MockExternalService{
		ProductUnitPrice: 50.0,
	}
	service := usecases.NewOrderService(mockRepo, mockExt)

	items := []domain.OrderItem{
		{ProductID: 1, Quantity: 2},
	}

	order, err := service.CreateOrder(1, items)
	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, int64(1), order.ID)
	assert.Equal(t, "COMPLETED", order.Status)
	assert.Equal(t, 100.0, order.TotalPrice)
}

func TestCreateOrderUserNotFound(t *testing.T) {
	mockRepo := NewMockOrderRepository()
	mockExt := &MockExternalService{
		ShouldFailUser: true,
	}
	service := usecases.NewOrderService(mockRepo, mockExt)

	items := []domain.OrderItem{
		{ProductID: 1, Quantity: 1},
	}

	_, err := service.CreateOrder(99, items)
	assert.Error(t, err)
}

func TestCreateOrderStockError(t *testing.T) {
	mockRepo := NewMockOrderRepository()
	mockExt := &MockExternalService{
		ShouldFailStock: true,
	}
	service := usecases.NewOrderService(mockRepo, mockExt)

	items := []domain.OrderItem{
		{ProductID: 999, Quantity: 1},
	}

	_, err := service.CreateOrder(1, items)
	assert.Error(t, err)
}

func TestGetOrder(t *testing.T) {
	mockRepo := NewMockOrderRepository()
	mockExt := &MockExternalService{}
	service := usecases.NewOrderService(mockRepo, mockExt)

	// Guardar una orden directamente en el repo de prueba
	savedOrder := &domain.Order{UserID: 1, TotalPrice: 50.0, Status: "COMPLETED"}
	_ = mockRepo.Save(savedOrder)

	order, err := service.GetOrder(savedOrder.ID)
	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, savedOrder.ID, order.ID)
}

func TestListOrders(t *testing.T) {
	mockRepo := NewMockOrderRepository()
	mockExt := &MockExternalService{}
	service := usecases.NewOrderService(mockRepo, mockExt)

	savedOrder := &domain.Order{UserID: 1, TotalPrice: 75.0, Status: "COMPLETED"}
	_ = mockRepo.Save(savedOrder)

	orders, err := service.ListOrders()
	assert.NoError(t, err)
	assert.Len(t, orders, 1)
}
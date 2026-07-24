package usecases_test

import (
	"errors"
	"testing"
	"orders-api/internal/domain"
	"orders-api/internal/usecases"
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
	ShouldFailUser      bool
	ShouldFailStock     bool
	UserEmail           string
	ProductUnitPrice    float64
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
		price = 25.0 // Precio por defecto por unidad
	}
	return price * float64(quantity), nil
}

func (m *MockExternalService) SendNotification(userID int64, email, message string) error {
	// Simula el envío sin fallar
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
	if err != nil {
		t.Fatalf("no esperaba error al crear orden: %v", err)
	}

	if order.ID != 1 || order.Status != "COMPLETED" {
		t.Errorf("estado u orden incorrecta: %+v", order)
	}

	// Comprobamos que calculó bien el precio total (50.0 * 2 = 100.0)
	if order.TotalPrice != 100.0 {
		t.Errorf("esperaba un precio total de 100.0, obtuve %.2f", order.TotalPrice)
	}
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
	if err == nil {
		t.Error("esperaba un error porque el usuario no existe, pero obtuve nil")
	}
}
package usecases_test

import (
	"errors"
	"testing"
	"inventory-api/internal/domain"
	"inventory-api/internal/usecases"
)

type MockInventoryRepository struct {
	products map[int64]*domain.Product
	nextID   int64
}

func NewMockInventoryRepository() *MockInventoryRepository {
	return &MockInventoryRepository{
		products: make(map[int64]*domain.Product),
		nextID:   1,
	}
}

func (m *MockInventoryRepository) Save(p *domain.Product) error {
	p.ID = m.nextID
	m.products[m.nextID] = p
	m.nextID++
	return nil
}

func (m *MockInventoryRepository) GetByID(id int64) (*domain.Product, error) {
	p, exists := m.products[id]
	if !exists {
		return nil, nil
	}
	return p, nil
}

func (m *MockInventoryRepository) GetAll() ([]domain.Product, error) {
	var list []domain.Product
	for _, p := range m.products {
		list = append(list, *p)
	}
	return list, nil
}

func (m *MockInventoryRepository) UpdateStock(id int64, newStock int) error {
	p, exists := m.products[id]
	if !exists {
		return errors.New("no existe")
	}
	p.Stock = newStock
	return nil
}

func TestCreateAndDeductStock(t *testing.T) {
	mockRepo := NewMockInventoryRepository()
	service := usecases.NewInventoryService(mockRepo)

	prod, err := service.CreateProduct("Teclado Mecánico", 10, 59.99)
	if err != nil {
		t.Fatalf("no esperaba error al crear producto: %v", err)
	}

	if prod.ID != 1 || prod.Stock != 10 {
		t.Errorf("datos de producto incorrectos: %+v", prod)
	}

	err = service.DeductStock(1, 4)
	if err != nil {
		t.Fatalf("no esperaba error al descontar stock: %v", err)
	}

	updated, _ := service.GetProduct(1)
	if updated.Stock != 6 {
		t.Errorf("esperaba stock 6, obtuve %d", updated.Stock)
	}

	err = service.DeductStock(1, 100)
	if err == nil {
		t.Error("esperaba un error por stock insuficiente, pero obtuve nil")
	}
}

func TestListProducts_Success(t *testing.T) {
	mockRepo := NewMockInventoryRepository()
	service := usecases.NewInventoryService(mockRepo)

	_, _ = service.CreateProduct("Mouse", 15, 20.0)
	_, _ = service.CreateProduct("Monitor", 5, 200.0)

	products, err := service.ListProducts()
	if err != nil {
		t.Fatalf("no esperaba error al listar productos: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("esperaba 2 productos, obtuve %d", len(products))
	}
}

func TestCreateProduct_ValidationErrors(t *testing.T) {
	mockRepo := NewMockInventoryRepository()
	service := usecases.NewInventoryService(mockRepo)

	_, err := service.CreateProduct("", 10, 50.0)
	if err == nil {
		t.Error("esperaba error por nombre vacío")
	}

	_, err2 := service.CreateProduct("Producto", 10, 0)
	if err2 == nil {
		t.Error("esperaba error por precio igual a cero")
	}
}

func TestDeductStock_Errors(t *testing.T) {
	mockRepo := NewMockInventoryRepository()
	service := usecases.NewInventoryService(mockRepo)

	err := service.DeductStock(999, 5)
	if err == nil {
		t.Error("esperaba error por producto no encontrado")
	}
}
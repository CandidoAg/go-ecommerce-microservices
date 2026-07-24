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

	// 1. Crear un producto
	prod, err := service.CreateProduct("Teclado Mecánico", 10, 59.99)
	if err != nil {
		t.Fatalf("no esperaba error al crear producto: %v", err)
	}

	if prod.ID != 1 || prod.Stock != 10 {
		t.Errorf("datos de producto incorrectos: %+v", prod)
	}

	// 2. Descontar stock correctamente
	err = service.DeductStock(1, 4)
	if err != nil {
		t.Fatalf("no esperaba error al descontar stock: %v", err)
	}

	updated, _ := service.GetProduct(1)
	if updated.Stock != 6 {
		t.Errorf("esperaba stock 6, obtuve %d", updated.Stock)
	}

	// 3. Fallar al intentar descontar más stock del disponible
	err = service.DeductStock(1, 100)
	if err == nil {
		t.Error("esperaba un error por stock insuficiente, pero obtuve nil")
	}
}
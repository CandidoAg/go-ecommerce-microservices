package usecases

import (
	"errors"
	"inventory-api/internal/domain"
)

type InventoryService struct {
	invRepo domain.InventoryRepository
}

func NewInventoryService(repo domain.InventoryRepository) *InventoryService {
	return &InventoryService{invRepo: repo}
}

func (s *InventoryService) CreateProduct(name string, stock int, price float64) (*domain.Product, error) {
	if name == "" || price <= 0 {
		return nil, errors.New("el nombre es obligatorio y el precio debe ser mayor a cero")
	}

	product := &domain.Product{
		Name:  name,
		Stock: stock,
		Price: price,
	}

	if err := s.invRepo.Save(product); err != nil {
		return nil, err
	}

	return product, nil
}

func (s *InventoryService) GetProduct(id int64) (*domain.Product, error) {
	return s.invRepo.GetByID(id)
}

func (s *InventoryService) ListProducts() ([]domain.Product, error) {
	return s.invRepo.GetAll()
}

func (s *InventoryService) DeductStock(id int64, quantity int) error {
	product, err := s.invRepo.GetByID(id)
	if err != nil {
		return err
	}
	if product == nil {
		return errors.New("producto no encontrado")
	}

	if product.Stock < quantity {
		return errors.New("stock insuficiente")
	}

	newStock := product.Stock - quantity
	return s.invRepo.UpdateStock(id, newStock)
}
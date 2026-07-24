package usecases

import (
	"errors"
	"fmt"
	"orders-api/internal/domain"
)

type ExternalService interface {
	CheckUser(userID int64) (bool, string, error)
	DeductStock(productID int64, quantity int) (float64, error)
	SendNotification(userID int64, email, message string) error
}

type OrderService struct {
	orderRepo domain.OrderRepository
	external  ExternalService
}

func NewOrderService(orderRepo domain.OrderRepository, external ExternalService) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
		external:  external,
	}
}

func (s *OrderService) CreateOrder(userID int64, items []domain.OrderItem) (*domain.Order, error) {
	// 1. Verificar si el usuario existe y obtener su email
	exists, email, err := s.external.CheckUser(userID)
	if err != nil || !exists {
		return nil, errors.New("el usuario no existe o no está disponible")
	}

	var totalPrice float64 = 0

	// 2. Procesar ítems y descontar stock de inventario
	for _, item := range items {
		subtotal, err := s.external.DeductStock(item.ProductID, item.Quantity)
		if err != nil {
			return nil, fmt.Errorf("fallo al procesar producto %d: %w", item.ProductID, err)
		}
		totalPrice += subtotal
	}

	// 3. Crear el objeto order
	order := &domain.Order{
		UserID:     userID,
		Items:      items,
		TotalPrice: totalPrice,
		Status:     "COMPLETED",
	}

	// 4. Guardar en SQLite (orders.db)
	if err := s.orderRepo.Save(order); err != nil {
		return nil, err
	}

	// 5. Notificar al usuario (no bloqueamos el flujo principal si falla, pero lo disparamos)
	msg := fmt.Sprintf("¡Tu pedido #%d ha sido confirmado por un total de $%.2f!", order.ID, order.TotalPrice)
	_ = s.external.SendNotification(userID, email, msg)

	return order, nil
}

func (s *OrderService) GetOrder(id int64) (*domain.Order, error) {
	return s.orderRepo.GetByID(id)
}

func (s *OrderService) ListOrders() ([]domain.Order, error) {
	return s.orderRepo.GetAll()
}
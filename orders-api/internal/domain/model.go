package domain

import "time"

type OrderItem struct {
    ProductID int64 `json:"product_id" binding:"required,min=1"`
    Quantity  int   `json:"quantity" binding:"required,min=1,max=100"`
}

type Order struct {
	ID         int64       `json:"id"`
	UserID     int64       `json:"user_id" binding:"required"`
	Items      []OrderItem `json:"items" binding:"required,dive"`
	TotalPrice float64     `json:"total_price"`
	Status     string      `json:"status"` // "CREATED", "COMPLETED", "FAILED"
	CreatedAt  time.Time   `json:"created_at"`
}

type OrderRepository interface {
	Save(order *Order) error
	GetByID(id int64) (*Order, error)
	GetAll() ([]Order, error)
}
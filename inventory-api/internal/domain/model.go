package domain

type Product struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name" binding:"required"`
	Stock int     `json:"stock" binding:"required,min=0"`
	Price float64 `json:"price" binding:"required,gt=0"`
}

type InventoryRepository interface {
	Save(product *Product) error
	GetByID(id int64) (*Product, error)
	GetAll() ([]Product, error)
	UpdateStock(id int64, newStock int) error
}
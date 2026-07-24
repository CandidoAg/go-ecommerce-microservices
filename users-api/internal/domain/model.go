package domain

import "time"

// User representa la entidad de negocio pura dentro de nuestro sistema
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name" binding:"required"`
	Email     string    `json:"email" binding:"required,email"`
	CreatedAt time.Time `json:"created_at"`
}

// UserRepository define el Puerto (interface) que la infraestructura de persistencia debe cumplir.
// Esto desacopla el negocio de si usamos SQLite, PostgreSQL o un mapa en memoria.
type UserRepository interface {
	Save(user *User) error
	GetByID(id int64) (*User, error)
	GetAll() ([]User, error)
}
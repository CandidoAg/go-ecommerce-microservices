package domain

import "time"

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name" binding:"required"`
	Email     string    `json:"email" binding:"required,email"`
	CreatedAt time.Time `json:"created_at"`
}

type UserRepository interface {
	Save(user *User) error
	GetByID(id int64) (*User, error)
	GetAll() ([]User, error)
}
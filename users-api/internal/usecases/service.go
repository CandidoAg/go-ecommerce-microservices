package usecases

import (
	"errors"
	"users-api/internal/domain"
)

type UserService struct {
	userRepo domain.UserRepository
}

func NewUserService(repo domain.UserRepository) *UserService {
	return &UserService{userRepo: repo}
}

func (s *UserService) RegisterUser(name, email string) (*domain.User, error) {
	if name == "" || email == "" {
		return nil, errors.New("el nombre y el correo son obligatorios")
	}

	user := &domain.User{
		Name:  name,
		Email: email,
	}

	err := s.userRepo.Save(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) GetUser(id int64) (*domain.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *UserService) ListUsers() ([]domain.User, error) {
	return s.userRepo.GetAll()
}
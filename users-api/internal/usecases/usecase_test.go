package usecases_test

import (
	"testing"
	"users-api/internal/domain"
	"users-api/internal/usecases"
)

// MockUserRepository simula una base de datos en memoria para los tests unitarios
type MockUserRepository struct {
	users map[int64]*domain.User
	nextID int64
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:  make(map[int64]*domain.User),
		nextID: 1,
	}
}

func (m *MockUserRepository) Save(user *domain.User) error {
	user.ID = m.nextID
	m.users[m.nextID] = user
	m.nextID++
	return nil
}

func (m *MockUserRepository) GetByID(id int64) (*domain.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}

func (m *MockUserRepository) GetAll() ([]domain.User, error) {
	var list []domain.User
	for _, u := range m.users {
		list = append(list, *u)
	}
	return list, nil
}

// TestRegisterUser comprueba que la regla de negocio de registro funciona correctamente
func TestRegisterUser(t *testing.T) {
	mockRepo := NewMockUserRepository()
	service := usecases.NewUserService(mockRepo)

	// Caso 1: Registro exitoso
	user, err := service.RegisterUser("Candi", "candi@test.com")
	if err != nil {
		t.Fatalf("no esperaba error al registrar usuario, obtuve: %v", err)
	}

	if user.ID != 1 || user.Name != "Candi" {
		t.Errorf("datos de usuario incorrectos, obtuve: %+v", user)
	}

	// Caso 2: Error por campos vacíos
	_, err = service.RegisterUser("", "")
	if err == nil {
		t.Error("esperaba un error al registrar con campos vacíos, pero obtuve nil")
	}
}
package usecases_test

import (
	"testing"
	"users-api/internal/domain"
	"users-api/internal/usecases"

	"github.com/stretchr/testify/assert"
)

type MockUserRepository struct {
	users  map[int64]*domain.User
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
	return m.users[id], nil
}

func (m *MockUserRepository) GetAll() ([]domain.User, error) {
	var list []domain.User
	for _, u := range m.users {
		list = append(list, *u)
	}
	return list, nil
}

func TestRegisterUser(t *testing.T) {
	mockRepo := NewMockUserRepository()
	service := usecases.NewUserService(mockRepo)

	// Caso 1: Registro exitoso
	user, err := service.RegisterUser("Candi", "candi@test.com")
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, int64(1), user.ID)

	// Caso 2: Error por campos vacíos
	_, err = service.RegisterUser("", "")
	assert.Error(t, err)
}

func TestGetUser(t *testing.T) {
	mockRepo := NewMockUserRepository()
	service := usecases.NewUserService(mockRepo)

	savedUser := &domain.User{Name: "Candi", Email: "candi@test.com"}
	_ = mockRepo.Save(savedUser)

	user, err := service.GetUser(savedUser.ID)
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, savedUser.ID, user.ID)
}

func TestListUsers(t *testing.T) {
	mockRepo := NewMockUserRepository()
	service := usecases.NewUserService(mockRepo)

	savedUser := &domain.User{Name: "Candi", Email: "candi@test.com"}
	_ = mockRepo.Save(savedUser)

	users, err := service.ListUsers()
	assert.NoError(t, err)
	assert.Len(t, users, 1)
}
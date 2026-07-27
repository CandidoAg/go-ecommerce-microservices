package persistence_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"users-api/internal/domain"
	"users-api/internal/infrastructure/persistence"

	"github.com/stretchr/testify/assert"
)

func TestSQLiteRepository(t *testing.T) {
	dbFile := fmt.Sprintf("test_users_%d.db", time.Now().UnixNano())
	defer os.Remove(dbFile)

	repo, err := persistence.NewSQLiteRepository(dbFile)
	assert.NoError(t, err)
	assert.NotNil(t, repo)

	user := &domain.User{
		Name:  "Candi",
		Email: fmt.Sprintf("candi_%d@test.com", time.Now().UnixNano()),
	}

	err = repo.Save(user)
	assert.NoError(t, err)
	assert.NotZero(t, user.ID)

	fetched, err := repo.GetByID(user.ID)
	assert.NoError(t, err)
	assert.NotNil(t, fetched)
	assert.Equal(t, user.Name, fetched.Name)

	users, err := repo.GetAll()
	assert.NoError(t, err)
	assert.Len(t, users, 1)
}
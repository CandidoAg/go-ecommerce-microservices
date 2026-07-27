package persistence_test

import (
	"testing"

	"inventory-api/internal/domain"
	"inventory-api/internal/infrastructure/persistence"

	"github.com/stretchr/testify/assert"
)

func TestSQLiteRepositoryOperations(t *testing.T) {
	repo, err := persistence.NewSQLiteInventoryRepository(":memory:")
	assert.NoError(t, err)
	assert.NotNil(t, repo)

	// 1. Probar Save
	p := &domain.Product{
		Name:  "Ratón Inalámbrico",
		Stock: 25,
		Price: 25.99,
	}
	err = repo.Save(p)
	assert.NoError(t, err)
	assert.NotZero(t, p.ID)

	// 2. Probar GetByID (Existe)
	fetched, err := repo.GetByID(p.ID)
	assert.NoError(t, err)
	assert.NotNil(t, fetched)
	assert.Equal(t, p.Name, fetched.Name)

	// 3. Probar GetByID (No existe)
	notFound, err := repo.GetByID(9999)
	assert.NoError(t, err)
	assert.Nil(t, notFound)

	// 4. Probar GetAll
	all, err := repo.GetAll()
	assert.NoError(t, err)
	assert.NotEmpty(t, all)

	// 5. Probar UpdateStock
	err = repo.UpdateStock(p.ID, 20)
	assert.NoError(t, err)

	updated, _ := repo.GetByID(p.ID)
	assert.Equal(t, 20, updated.Stock)
}

func TestSQLiteRepositoryInvalidPath(t *testing.T) {
	// Ruta inválida de base de datos para forzar error en apertura/ping
	repo, err := persistence.NewSQLiteInventoryRepository("/invalid/path/to/db.sqlite")
	assert.Error(t, err)
	assert.Nil(t, repo)
}
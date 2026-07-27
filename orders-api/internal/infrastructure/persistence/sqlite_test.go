package persistence_test

import (
	"os"
	"testing"

	"orders-api/internal/domain"
	"orders-api/internal/infrastructure/persistence"

	"github.com/stretchr/testify/assert"
)

func TestSQLiteOrderRepository(t *testing.T) {
	dbPath := "test_orders.db"
	defer os.Remove(dbPath)

	repo, err := persistence.NewSQLiteOrderRepository(dbPath)
	assert.NoError(t, err)
	assert.NotNil(t, repo)

	// Test Save
	order := &domain.Order{
		UserID: 1,
		Items: []domain.OrderItem{
			{ProductID: 1, Quantity: 2},
		},
		TotalPrice: 100.0,
		Status:     "COMPLETED",
	}

	err = repo.Save(order)
	assert.NoError(t, err)
	assert.NotZero(t, order.ID)

	// Test GetByID
	fetched, err := repo.GetByID(order.ID)
	assert.NoError(t, err)
	assert.NotNil(t, fetched)
	assert.Equal(t, order.UserID, fetched.UserID)
	assert.Equal(t, len(order.Items), len(fetched.Items))

	// Test GetByID Not Found
	notFound, err := repo.GetByID(999)
	assert.NoError(t, err)
	assert.Nil(t, notFound)

	// Test GetAll
	all, err := repo.GetAll()
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(all), 1)
}
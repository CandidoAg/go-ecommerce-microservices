package persistence

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"orders-api/internal/domain"

	_ "modernc.org/sqlite"
)

type SQLiteOrderRepository struct {
	db *sql.DB
}

func NewSQLiteOrderRepository(dbPath string) (*SQLiteOrderRepository, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("error al abrir orders.db: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error al hacer ping a orders.db: %w", err)
	}

	repo := &SQLiteOrderRepository{db: db}
	if err := repo.initTable(); err != nil {
		return nil, err
	}

	return repo, nil
}

func (r *SQLiteOrderRepository) initTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		items TEXT NOT NULL,
		total_price REAL NOT NULL,
		status TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := r.db.Exec(query)
	return err
}

func (r *SQLiteOrderRepository) Save(order *domain.Order) error {
	// Serializamos el array de items a JSON para guardarlo cómodamente en SQLite
	itemsJSON, err := json.Marshal(order.Items)
	if err != nil {
		return err
	}

	query := `INSERT INTO orders (user_id, items, total_price, status) VALUES (?, ?, ?, ?)`
	result, err := r.db.Exec(query, order.UserID, string(itemsJSON), order.TotalPrice, order.Status)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	order.ID = id
	return nil
}

func (r *SQLiteOrderRepository) GetByID(id int64) (*domain.Order, error) {
	query := `SELECT id, user_id, items, total_price, status, created_at FROM orders WHERE id = ?`
	row := r.db.QueryRow(query, id)

	var o domain.Order
	var itemsJSON string
	err := row.Scan(&o.ID, &o.UserID, &itemsJSON, &o.TotalPrice, &o.Status, &o.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(itemsJSON), &o.Items)
	return &o, nil
}

func (r *SQLiteOrderRepository) GetAll() ([]domain.Order, error) {
	query := `SELECT id, user_id, items, total_price, status, created_at FROM orders`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []domain.Order
	for rows.Next() {
		var o domain.Order
		var itemsJSON string
		if err := rows.Scan(&o.ID, &o.UserID, &itemsJSON, &o.TotalPrice, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(itemsJSON), &o.Items)
		orders = append(orders, o)
	}
	return orders, nil
}
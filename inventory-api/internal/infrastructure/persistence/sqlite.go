package persistence

import (
	"database/sql"
	"fmt"
	"inventory-api/internal/domain"

	_ "modernc.org/sqlite"
)

type SQLiteInventoryRepository struct {
	db *sql.DB
}

func NewSQLiteInventoryRepository(dbPath string) (*SQLiteInventoryRepository, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("error al abrir SQLite de inventario: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error al hacer ping a inventory.db: %w", err)
	}

	repo := &SQLiteInventoryRepository{db: db}
	if err := repo.initTable(); err != nil {
		return nil, err
	}

	return repo, nil
}

func (r *SQLiteInventoryRepository) initTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		stock INTEGER NOT NULL,
		price REAL NOT NULL
	);`
	_, err := r.db.Exec(query)
	return err
}

func (r *SQLiteInventoryRepository) Save(product *domain.Product) error {
	query := `INSERT INTO products (name, stock, price) VALUES (?, ?, ?)`
	result, err := r.db.Exec(query, product.Name, product.Stock, product.Price)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	product.ID = id
	return nil
}

func (r *SQLiteInventoryRepository) GetByID(id int64) (*domain.Product, error) {
	query := `SELECT id, name, stock, price FROM products WHERE id = ?`
	row := r.db.QueryRow(query, id)

	var p domain.Product
	err := row.Scan(&p.ID, &p.Name, &p.Stock, &p.Price)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *SQLiteInventoryRepository) GetAll() ([]domain.Product, error) {
	query := `SELECT id, name, stock, price FROM products`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Stock, &p.Price); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *SQLiteInventoryRepository) UpdateStock(id int64, newStock int) error {
	query := `UPDATE products SET stock = ? WHERE id = ?`
	_, err := r.db.Exec(query, newStock, id)
	return err
}
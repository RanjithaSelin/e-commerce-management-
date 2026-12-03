package dao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"ecommerce_management/models"
)

type ProductDaoImpl struct {
	db *pgxpool.Pool
}

func NewProductDao(db *pgxpool.Pool) ProductDao {
	return &ProductDaoImpl{db: db}
}

func (d *ProductDaoImpl) Save(ctx context.Context, p models.Product) error {
	query := `INSERT INTO products (name, price, stock) VALUES ($1, $2, $3) RETURNING id`
	return d.db.QueryRow(ctx, query, p.Name, p.Price, p.Stock).Scan(&p.ID)
}

func (d *ProductDaoImpl) FindById(ctx context.Context, id int) (models.Product, error) {
	var p models.Product
	query := `SELECT id, name, price, stock FROM products WHERE id = $1`
	err := d.db.QueryRow(ctx, query, id).Scan(&p.ID, &p.Name, &p.Price, &p.Stock)
	if err == pgx.ErrNoRows {
		return p, fmt.Errorf("product with ID %d not found", id)
	}
	return p, err
}

func (d *ProductDaoImpl) FindByName(ctx context.Context, name string) ([]models.Product, error) {
	query := `SELECT id, name, price, stock FROM products WHERE name ILIKE $1 ORDER BY id`
	rows, err := d.db.Query(ctx, query, "%"+name+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (d *ProductDaoImpl) FindAll(ctx context.Context) ([]models.Product, error) {
	query := `SELECT id, name, price, stock FROM products ORDER BY id`
	rows, err := d.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (d *ProductDaoImpl) Update(ctx context.Context, p models.Product) error {
	query := `UPDATE products SET price = $1, stock = $2 WHERE id = $3`
	res, err := d.db.Exec(ctx, query, p.Price, p.Stock, p.ID)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("product with ID %d not found", p.ID)
	}
	return nil
}

func (d *ProductDaoImpl) UpdateStock(ctx context.Context, id int, stockDelta int) error {
	query := `UPDATE products SET stock = stock + $1 WHERE id = $2 AND stock + $1 >= 0`
	res, err := d.db.Exec(ctx, query, stockDelta, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("insufficient stock or product ID %d not found", id)
	}
	return nil
}
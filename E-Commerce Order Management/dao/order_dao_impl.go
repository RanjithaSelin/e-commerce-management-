package dao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"ecommerce_management/models"
)

type OrderDaoImpl struct {
	db *pgxpool.Pool
}

func NewOrderDao(db *pgxpool.Pool) OrderDao {
	return &OrderDaoImpl{db: db}
}

func (d *OrderDaoImpl) Save(ctx context.Context, o models.Order) error {
	query := `INSERT INTO orders (product_id, customer_name, total_amount, status) VALUES ($1, $2, $3, $4) RETURNING id`
	return d.db.QueryRow(ctx, query, o.ProductID, o.CustomerName, o.TotalAmount, o.Status).Scan(&o.ID)
}

func (d *OrderDaoImpl) FindById(ctx context.Context, id int) (models.Order, error) {
	var o models.Order
	query := `SELECT id, product_id, customer_name, total_amount, status FROM orders WHERE id = $1`
	err := d.db.QueryRow(ctx, query, id).Scan(&o.ID, &o.ProductID, &o.CustomerName, &o.TotalAmount, &o.Status)
	if err == pgx.ErrNoRows {
		return o, fmt.Errorf("order with ID %d not found", id)
	}
	return o, err
}

func (d *OrderDaoImpl) FindAll(ctx context.Context) ([]models.Order, error) {
	query := `SELECT id, product_id, customer_name, total_amount, status FROM orders ORDER BY id`
	rows, err := d.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.ProductID, &o.CustomerName, &o.TotalAmount, &o.Status); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (d *OrderDaoImpl) UpdateStatus(ctx context.Context, id int, status string) error {
	query := `UPDATE orders SET status = $1 WHERE id = $2`
	res, err := d.db.Exec(ctx, query, status, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("order with ID %d not found", id)
	}
	return nil
}
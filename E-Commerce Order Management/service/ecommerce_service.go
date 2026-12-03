package service

import (
	"context"
	"ecommerce_management/models"
)

type ECommerceService interface {
	AddProduct(ctx context.Context, p models.Product) error
	GetProduct(ctx context.Context, id int) (models.Product, error)
	SearchProductsByName(ctx context.Context, name string) ([]models.Product, error)
	GetAllProducts(ctx context.Context) ([]models.Product, error)
	UpdateProduct(ctx context.Context, p models.Product) error

	CreateOrder(ctx context.Context, productID int, qty int, customerName string) (models.Order, error)
	GetOrder(ctx context.Context, id int) (models.Order, error)
	GetAllOrders(ctx context.Context) ([]models.Order, error)
	CancelOrder(ctx context.Context, orderID int) error

	ProcessOrdersConcurrently(ctx context.Context, orders []models.Order, numWorkers int) error
	ProcessReports(ctx context.Context)
}
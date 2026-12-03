package dao

import (
	"context"
	"ecommerce_management/models"
)

type ProductDao interface {
	Save(ctx context.Context, product models.Product) error
	FindById(ctx context.Context, id int) (models.Product, error)
	FindByName(ctx context.Context, name string) ([]models.Product, error)
	FindAll(ctx context.Context) ([]models.Product, error)
	Update(ctx context.Context, product models.Product) error
	UpdateStock(ctx context.Context, id int, stockDelta int) error
}
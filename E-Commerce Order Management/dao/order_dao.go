package dao

import (
	"context"
	"ecommerce_management/models"
)

type OrderDao interface {
	Save(ctx context.Context, order models.Order) error
	FindById(ctx context.Context, id int) (models.Order, error)
	FindAll(ctx context.Context) ([]models.Order, error)
	UpdateStatus(ctx context.Context, id int, status string) error
}
package controller

import (
	"context"
	"ecommerce_management/models"
	"ecommerce_management/service"
)

type ECommerceController struct {
	service service.ECommerceService
}

func NewECommerceController(svc service.ECommerceService) *ECommerceController {
	return &ECommerceController{service: svc}
}

func (c *ECommerceController) AddProduct(ctx context.Context, p models.Product) error {
	return c.service.AddProduct(ctx, p)
}

func (c *ECommerceController) GetProduct(ctx context.Context, id int) (models.Product, error) {
	return c.service.GetProduct(ctx, id)
}

func (c *ECommerceController) SearchProduct(ctx context.Context, name string) ([]models.Product, error) {
	return c.service.SearchProductsByName(ctx, name)
}

func (c *ECommerceController) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	return c.service.GetAllProducts(ctx)
}

func (c *ECommerceController) UpdateProduct(ctx context.Context, p models.Product) error {
	return c.service.UpdateProduct(ctx, p)
}

func (c *ECommerceController) CreateOrder(ctx context.Context, productID int, qty int, customer string) (models.Order, error) {
	return c.service.CreateOrder(ctx, productID, qty, customer)
}

func (c *ECommerceController) GetOrder(ctx context.Context, id int) (models.Order, error) {
	return c.service.GetOrder(ctx, id)
}

func (c *ECommerceController) GetAllOrders(ctx context.Context) ([]models.Order, error) {
	return c.service.GetAllOrders(ctx)
}

func (c *ECommerceController) CancelOrder(ctx context.Context, orderID int) error {
	return c.service.CancelOrder(ctx, orderID)
}

func (c *ECommerceController) ProcessOrdersConcurrently(ctx context.Context, workers int) error {
	orders, err := c.service.GetAllOrders(ctx)
	if err != nil {
		return err
	}
	return c.service.ProcessOrdersConcurrently(ctx, orders, workers)
}

func (c *ECommerceController) ProcessReports(ctx context.Context) {
	c.service.ProcessReports(ctx)
}
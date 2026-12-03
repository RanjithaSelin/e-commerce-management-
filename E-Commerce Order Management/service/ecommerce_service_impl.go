package service

import (
	"context"
	"fmt"
	"sync"
	"ecommerce_management/dao"
	"ecommerce_management/models"
	"ecommerce_management/utils"
)

type ECommerceServiceImpl struct {
	productDao dao.ProductDao
	orderDao   dao.OrderDao
}

func NewECommerceService(pDao dao.ProductDao, oDao dao.OrderDao) ECommerceService {
	return &ECommerceServiceImpl{
		productDao: pDao,
		orderDao:   oDao,
	}
}

func (s *ECommerceServiceImpl) AddProduct(ctx context.Context, p models.Product) error {
	if err := utils.ValidateName(p.Name); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}
	if err := utils.ValidatePrice(p.Price); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}
	if err := utils.ValidateStock(p.Stock); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}
	return s.productDao.Save(ctx, p)
}

func (s *ECommerceServiceImpl) GetProduct(ctx context.Context, id int) (models.Product, error) {
	if err := utils.ValidateID(id); err != nil {
		return models.Product{}, err
	}
	return s.productDao.FindById(ctx, id)
}

func (s *ECommerceServiceImpl) SearchProductsByName(ctx context.Context, name string) ([]models.Product, error) {
	return s.productDao.FindByName(ctx, name)
}

func (s *ECommerceServiceImpl) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	return s.productDao.FindAll(ctx)
}

func (s *ECommerceServiceImpl) UpdateProduct(ctx context.Context, p models.Product) error {
	if err := utils.ValidateID(p.ID); err != nil {
		return err
	}
	if err := utils.ValidatePrice(p.Price); err != nil {
		return err
	}
	if err := utils.ValidateStock(p.Stock); err != nil {
		return err
	}
	return s.productDao.Update(ctx, p)
}

func (s *ECommerceServiceImpl) CreateOrder(ctx context.Context, productID int, qty int, customerName string) (models.Order, error) {
	if err := utils.ValidateID(productID); err != nil {
		return models.Order{}, err
	}
	if qty <= 0 {
		return models.Order{}, fmt.Errorf("quantity must be greater than zero")
	}
	if err := utils.ValidateName(customerName); err != nil {
		return models.Order{}, err
	}

	product, err := s.productDao.FindById(ctx, productID)
	if err != nil {
		return models.Order{}, err
	}

	if product.Stock < qty {
		return models.Order{}, fmt.Errorf("insufficient stock: available %d, requested %d", product.Stock, qty)
	}

	total := product.Price * float64(qty)
	if err := s.productDao.UpdateStock(ctx, productID, -qty); err != nil {
		return models.Order{}, err
	}

	order := models.Order{
		ProductID:    productID,
		CustomerName: customerName,
		TotalAmount:  total,
		Status:       "PENDING",
	}

	if err := s.orderDao.Save(ctx, order); err != nil {
		_ = s.productDao.UpdateStock(ctx, productID, qty)
		return models.Order{}, err
	}

	return order, nil
}

func (s *ECommerceServiceImpl) GetOrder(ctx context.Context, id int) (models.Order, error) {
	if err := utils.ValidateID(id); err != nil {
		return models.Order{}, err
	}
	return s.orderDao.FindById(ctx, id)
}

func (s *ECommerceServiceImpl) GetAllOrders(ctx context.Context) ([]models.Order, error) {
	return s.orderDao.FindAll(ctx)
}

func (s *ECommerceServiceImpl) CancelOrder(ctx context.Context, orderID int) error {
	order, err := s.orderDao.FindById(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status != "PENDING" {
		return fmt.Errorf("cannot cancel order with status '%s'", order.Status)
	}

	if err := s.orderDao.UpdateStatus(ctx, orderID, "CANCELLED"); err != nil {
		return err
	}

	product, err := s.productDao.FindById(ctx, order.ProductID)
	if err == nil && product.Price > 0 {
		qty := int(order.TotalAmount / product.Price)
		_ = s.productDao.UpdateStock(ctx, order.ProductID, qty)
	}

	return nil
}

func (s *ECommerceServiceImpl) ProcessOrdersConcurrently(ctx context.Context, orders []models.Order, numWorkers int) error {
	jobs := make(chan models.Order, len(orders))
	var wg sync.WaitGroup

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					fmt.Printf("[Worker %d] Cancelled via context: %v\n", workerID, ctx.Err())
					return
				case order, ok := <-jobs:
					if !ok {
						return
					}
					fmt.Printf("[Worker %d] Processing Order ID: %d for Customer: %s\n", workerID, order.ID, order.CustomerName)
					_ = s.orderDao.UpdateStatus(ctx, order.ID, "PROCESSED")
				}
			}
		}(w)
	}

	for _, o := range orders {
		jobs <- o
	}
	close(jobs)

	wg.Wait()
	return ctx.Err()
}

func (s *ECommerceServiceImpl) ProcessReports(ctx context.Context) {
	fmt.Println("Processing Concurrent Reports with Mutex...")
	summary := &models.ReportSummary{}
	var wg sync.WaitGroup
	wg.Add(2)

	// Goroutine 1: Process Product Report
	go func() {
		defer wg.Done()
		products, err := s.productDao.FindAll(ctx)
		if err != nil {
			fmt.Println("Error reading products:", err)
			return
		}
		var count int
		var value float64
		for _, p := range products {
			count += p.Stock
			value += (float64(p.Stock) * p.Price)
		}

		summary.Mu.Lock()
		summary.TotalProducts = count
		summary.TotalInventoryValue = value
		summary.Mu.Unlock()
	}()

	// Goroutine 2: Process Order Details Report
	go func() {
		defer wg.Done()
		orders, err := s.orderDao.FindAll(ctx)
		if err != nil {
			fmt.Println("Error reading orders:", err)
			return
		}
		var revenue float64
		for _, o := range orders {
			revenue += o.TotalAmount
		}

		summary.Mu.Lock()
		summary.TotalOrders = len(orders)
		summary.GrandTotalRevenue = revenue
		summary.Mu.Unlock()
	}()

	wg.Wait()

	fmt.Println("\n==============================================")
	fmt.Println("      CONCURRENT REPORT SUMMARY (MUTEX SAFE)  ")
	fmt.Println("==============================================")
	fmt.Printf("Total Stock Items Inventory : %d\n", summary.TotalProducts)
	fmt.Printf("Total Inventory Valuation   : $%.2f\n", summary.TotalInventoryValue)
	fmt.Printf("Total Orders Processed      : %d\n", summary.TotalOrders)
	fmt.Printf("Grand Total Revenue         : $%.2f\n", summary.GrandTotalRevenue)
	fmt.Println("==============================================")
}
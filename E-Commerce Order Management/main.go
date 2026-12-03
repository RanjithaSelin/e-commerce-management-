package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"ecommerce_management/config"
	"ecommerce_management/controller"
	"ecommerce_management/dao"
	"ecommerce_management/service"
	"ecommerce_management/view"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	fmt.Println("E-Commerce Management System Startup...")

	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var dbPool *pgxpool.Pool
	var dbErr error
	var wg sync.WaitGroup

	// Goroutine 1: Connection Pool Setup
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("[Goroutine Init] Initializing Database Connection Pool...")
		dbPool, dbErr = pgxpool.New(ctx, cfg.DatabaseURL())
	}()
	wg.Wait()

	if dbErr != nil {
		log.Fatal("Failed to create connection pool:", dbErr)
	}
	defer dbPool.Close()

	// Goroutine 2
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := dbPool.Ping(ctx); err != nil {
			log.Fatal("Database ping failed:", err)
		}
		fmt.Println("[Goroutine Ping] Database connected successfully.")
	}()
	wg.Wait()

	//  Dependency Injection 
	productDao := dao.NewProductDao(dbPool)
	orderDao := dao.NewOrderDao(dbPool)
	eCommerceService := service.NewECommerceService(productDao, orderDao)
	eCommerceController := controller.NewECommerceController(eCommerceService)
	uiView := view.NewECommerceView(eCommerceController)

	// here strts User Interface
	uiView.Start()
}

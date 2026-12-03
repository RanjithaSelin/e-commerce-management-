package view

import (
	"context"
	"fmt"
	"strings"
	"ecommerce_management/controller"
	"ecommerce_management/models"
)

type ECommerceView struct {
	controller *controller.ECommerceController
}

func NewECommerceView(controller *controller.ECommerceController) *ECommerceView {
	return &ECommerceView{controller: controller}
}

func (v *ECommerceView) showMenu() {
	fmt.Println("========================================")
	fmt.Println("       E-COMMERCE MANAGEMENT SYSTEM     ")
	fmt.Println("========================================")
	fmt.Println("1. Add Product")
	fmt.Println("2. Search Product (ID / Name)")
	fmt.Println("3. List All Products")
	fmt.Println("4. Update Product Price & Stock")
	fmt.Println("5. Create Order")
	fmt.Println("6. List Orders")
	fmt.Println("7. Cancel Order")
	fmt.Println("8. Process Orders Concurrently (Workers)")
	fmt.Println("9. Run Mutex Reports")
	fmt.Println("10. Exit")
	fmt.Println("========================================")
}

func (v *ECommerceView) Start() {
	ctx := context.Background()
	for {
		v.showMenu()
		var choice int
		fmt.Print("Enter choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var p models.Product
			fmt.Print("Name: ")
			fmt.Scan(&p.Name)
			fmt.Print("Price: ")
			fmt.Scan(&p.Price)
			fmt.Print("Stock: ")
			fmt.Scan(&p.Stock)
			if err := v.controller.AddProduct(ctx, p); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Product added successfully.")
			}
		case 2:
			var search string
			fmt.Print("Enter Product ID or Name to search: ")
			fmt.Scan(&search)
			var id int
			if _, err := fmt.Sscanf(search, "%d", &id); err == nil {
				p, err := v.controller.GetProduct(ctx, id)
				if err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Printf("ID: %d | Name: %s | Price: $%.2f | Stock: %d\n", p.ID, p.Name, p.Price, p.Stock)
				}
			} else {
				products, err := v.controller.SearchProduct(ctx, search)
				if err != nil {
					fmt.Println("Error:", err)
				} else {
					for _, p := range products {
						fmt.Printf("ID: %d | Name: %s | Price: $%.2f | Stock: %d\n", p.ID, p.Name, p.Price, p.Stock)
					}
				}
			}
		case 3:
			products, err := v.controller.GetAllProducts(ctx)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				for _, p := range products {
					fmt.Printf("ID: %d | Name: %s | Price: $%.2f | Stock: %d\n", p.ID, p.Name, p.Price, p.Stock)
				}
			}
		case 4:
			var p models.Product
			fmt.Print("Product ID: ")
			fmt.Scan(&p.ID)
			fmt.Print("New Price: ")
			fmt.Scan(&p.Price)
			fmt.Print("New Stock: ")
			fmt.Scan(&p.Stock)
			if err := v.controller.UpdateProduct(ctx, p); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Product updated.")
			}
		case 5:
			var pid, qty int
			var customer string
			fmt.Print("Product ID: ")
			fmt.Scan(&pid)
			fmt.Print("Quantity: ")
			fmt.Scan(&qty)
			fmt.Print("Customer Name: ")
			fmt.Scan(&customer)
			order, err := v.controller.CreateOrder(ctx, pid, qty, customer)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Order Created ID: %d, Total: $%.2f\n", order.ID, order.TotalAmount)
			}
		case 6:
			orders, err := v.controller.GetAllOrders(ctx)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				for _, o := range orders {
					fmt.Printf("ID: %d | Product ID: %d | Customer: %s | Total: $%.2f | Status: %s\n", o.ID, o.ProductID, o.CustomerName, o.TotalAmount, o.Status)
				}
			}
		case 7:
			var oid int
			fmt.Print("Order ID to cancel: ")
			fmt.Scan(&oid)
			if err := v.controller.CancelOrder(ctx, oid); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Order cancelled successfully.")
			}
		case 8:
			var workers int
			fmt.Print("Enter number of worker goroutines: ")
			fmt.Scan(&workers)
			if err := v.controller.ProcessOrdersConcurrently(ctx, workers); err != nil {
				fmt.Println("Worker processing error:", err)
			}
		case 9:
			v.controller.ProcessReports(ctx)
		case 10:
			fmt.Println("Exiting application...")
			return
		default:
			fmt.Println("Invalid choice")
		}
		fmt.Println(strings.Repeat("-", 40))
	}
}
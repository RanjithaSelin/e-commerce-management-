
```markdown
# E-Commerce Order Management System

A layered console-based application built with Go and PostgreSQL, featuring interface-driven repositories, dependency injection, unit testing, and concurrent order processing[cite: 1, 2].

---

## 🚀 Quick Setup Instructions

### 1. Database Setup
Ensure PostgreSQL is running, then create your database and run the table initialization script[cite: 1, 21]:

```bash
psql -U postgres -d ecommerce -f database/init.sql

```

### 2. Environment Configuration

Update or verify your `.env` file in the root folder:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=ecommerce
DB_SSLMODE=disable

```

> **Note:** If your password contains spaces or special characters, URL-encode them (e.g., use `%20` for spaces).
> 
> 

---

## 🧪 Running Unit Tests

Run all table-driven unit tests across the application:

```bash
go test ./...

```

---

## ▶️ Running the Application

Launch the interactive CLI console:

```bash
go run main.go

```

---

## ✨ System Features

1. **Add Product**: Add new products with validation for price and stock.


2. **Search Product**: Search products by ID or Name.


3. **List Products**: View all products with pricing and current stock.


4. **Update Product**: Modify product price and stock levels.


5. **Create Order**: Validate stock availability, calculate totals, and place pending orders.


6. **List Orders**: View all created orders and their status.


7. **Cancel Order**: Cancel pending orders and restore inventory stock.


8. **Concurrent Order Processing**: Process pending orders using worker goroutines, channels, WaitGroups, and Context timeouts.


9. **Mutex Inventory Reports**: Generate safe concurrent reports for total inventory value and sales revenue.



---

## 🔍 Debugging

For step-by-step instructions on setting breakpoints and debugging active worker goroutines using Delve, see `DELVE_DEBUGGING.md`.

```

```
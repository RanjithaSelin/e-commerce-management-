package service_test

import (
	"ecommerce_management/models"
	"ecommerce_management/utils"
	"testing"
)

// 1. here original table-driven validation test
func TestValidations_TableDriven(t *testing.T) {
	tests := []struct {
		name      string
		inputName string
		price     float64
		stock     int
		expectErr bool
	}{
		{"Valid Product Input", "Laptop", 1200.0, 10, false},
		{"Empty Product Name", "", 1200.0, 10, true},
		{"Zero/Negative Price", "Mouse", -5.0, 10, true},
		{"Negative Stock Level", "Keyboard", 50.0, -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errName := utils.ValidateName(tt.inputName)
			errPrice := utils.ValidatePrice(tt.price)
			errStock := utils.ValidateStock(tt.stock)

			hasError := (errName != nil || errPrice != nil || errStock != nil)
			if hasError != tt.expectErr {
				t.Errorf("Validation mismatch for %s: expected error %v, got nameErr=%v, priceErr=%v, stockErr=%v",
					tt.name, tt.expectErr, errName, errPrice, errStock)
			}
		})
	}
}

// 2. Here one more additional table-driven test covering Product
func TestProductModel_TableDriven(t *testing.T) {
	tests := []struct {
		name    string
		product models.Product
		valid   bool
	}{
		{"Valid Product Struct", models.Product{ID: 1, Name: "Monitor", Price: 250.0, Stock: 5}, true},
		{"Invalid Product Price", models.Product{ID: 2, Name: "Webcam", Price: -10.0, Stock: 5}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errPrice := utils.ValidatePrice(tt.product.Price)
			if (errPrice == nil) != tt.valid {
				t.Errorf("Product test %s failed: expected valid=%v", tt.name, tt.valid)
			}
		})
	}
}

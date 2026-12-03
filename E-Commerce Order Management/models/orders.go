package models

type Order struct {
	ID           int     `json:"id"`
	ProductID    int     `json:"product_id"`    	//foreign key
	CustomerName string  `json:"customer_name"`
	TotalAmount  float64 `json:"total_amount"`
	Status       string  `json:"status"`
}
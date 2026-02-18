package models

type Order struct {
	ID           int    `json:"id"`
	CustomerName string `json:"customer_name"`
	TotalPrice   int    `json:"total_price"`
	CreatedAt    string `json:"created_ad"`
}

type OrderItemDetail struct {
	ID        int    `json:"id"`
	ProductID int    `json:"product_id"`
	Name      string `json:"name"`
	Qty       int    `json:"qty"`
	Price     int    `json:"price"`
	Subtotal  int    `json:"subtotal"`
}

type OrderDetailResponse struct {
	ID           int               `json:"id"`
	CustomerName string            `json:"customer_name"`
	TotalPrice   int               `json:"total_price"`
	CreatedAt    string            `json:"created_ad"`
	Items        []OrderItemDetail `json:"items"`
}

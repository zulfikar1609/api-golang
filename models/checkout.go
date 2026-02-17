package models

type CheckuoutItem struct {
	ProductID int `json:"product_id"`
	Qty       int `json:"qty"`
}

type CheckoutRequest struct {
	CustomerName string          `json:"customer_name"`
	Items        []CheckuoutItem `json:"items"`
}
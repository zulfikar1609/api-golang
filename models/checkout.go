package models

type CheckoutItem struct {
	ProductID int `json:"product_id"`
	Qty       int `json:"qty"`
}

type CheckoutRequest struct {
	CustomerName string         `json:"customer_name"`
	Items        []CheckoutItem `json:"items"`
}
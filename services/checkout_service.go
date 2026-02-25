package services

import (
	"api-golang/config"
	"api-golang/models"
	"api-golang/repositories"
	"errors"

	"github.com/gin-gonic/gin"
)




func Checkout(req models.CheckoutRequest) (gin.H, error) {

	if req.CustomerName == "" {
		return nil, errors.New("customer_name wajib diisi")
	}

	if len(req.Items) == 0 {
		return nil, errors.New("items tidak boleh kosong")
	}

	tx, err := config.DB.Begin()
	if err != nil {
		return nil, err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	orderID, err := repositories.InsertOrder(tx, req.CustomerName)
	if err != nil {
		return nil, err
	}

	totalPrice := 0

	for _, item := range req.Items {

		if item.ProductID <= 0 || item.Qty <= 0 {
			return nil, errors.New("product_id dan qty harus valid")
		}

		product, err := repositories.GetProductForUpdate(tx, item.ProductID)
		if err != nil {
			return nil, errors.New("product tidak ditemukan")
		}

		if product.Stock < item.Qty {
			return nil, errors.New("stock tidak cukup")
		}

		subtotal := product.Price * item.Qty
		totalPrice += subtotal

		err = repositories.InsertOrderItem(
			tx,
			orderID,
			item.ProductID,
			item.Qty,
			product.Price,
			subtotal,
		)
		if err != nil {
			return nil, err
		}

		err = repositories.UpdateStock(tx, item.ProductID, item.Qty)
		if err != nil {
			return nil, err
		}
	}

	err = repositories.UpdateOrderTotal(tx, orderID, totalPrice)
	if err != nil {
		return nil, err
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return gin.H{
		"message":       "Checkout berhasil",
		"order_id":      orderID,
		"customer_name": req.CustomerName,
		"total_price":   totalPrice,
	}, nil
}

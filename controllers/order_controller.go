package controllers

import (
	"net/http"

	"api-golang/config"
	"api-golang/models"

	"github.com/gin-gonic/gin"
)

// GET /orders
func GetOrders(c *gin.Context) {
	rows, err := config.DB.Query("SELECT id, customer_name, total_price, created_at FROM orders ORDER BY id DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var orders []models.Order

	for rows.Next() {
		var order models.Order
		err := rows.Scan(&order.ID, &order.CustomerName, &order.TotalPrice, &order.CreatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		orders = append(orders, order)
	}

	c.JSON(http.StatusOK, orders)
}

// GET /orders/:id
func GetOrderDetail(c *gin.Context) {
	id := c.Param("id")

	// 1) ambil order
	var order models.OrderDetailResponse
	err := config.DB.QueryRow(
		"SELECT id, customer_name, total_price, created_at FROM orders WHERE id=?",
		id,
	).Scan(&order.ID, &order.CustomerName, &order.TotalPrice, &order.CreatedAt)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Order tidak ditemukan"})
		return
	}

	// 2) ambil item detail
	rows, err := config.DB.Query(`
		SELECT 
			oi.id,
			oi.product_id,
			p.name,
			oi.qty,
			oi.price,
			oi.subtotal
		FROM order_items oi
		LEFT JOIN products p ON oi.product_id = p.id
		WHERE oi.order_id=?
		ORDER BY oi.id ASC
	`, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var items []models.OrderItemDetail
	for rows.Next() {
		var item models.OrderItemDetail
		err := rows.Scan(&item.ID, &item.ProductID, &item.Name, &item.Qty, &item.Price, &item.Subtotal)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		items = append(items, item)
	}

	order.Items = items

	c.JSON(http.StatusOK, order)
}

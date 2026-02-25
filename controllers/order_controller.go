package controllers

import (
	"net/http"

	"api-golang/services"

	"github.com/gin-gonic/gin"
)

// GET /orders
func GetOrders(c *gin.Context) {
    orders, err := services.GetOdersService()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, orders)
}

// func GetOrders(c *gin.Context) {
// 	rows, err := config.DB.Query("SELECT id, customer_name, total_price, created_at FROM orders ORDER BY id DESC")
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 	defer rows.Close()

// 	var orders []models.Order

// 	for rows.Next() {
// 		var order models.Order
// 		err := rows.Scan(&order.ID, &order.CustomerName, &order.TotalPrice, &order.CreatedAt)
// 		if err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 			return
// 		}
// 		orders = append(orders, order)
// 	}

// 	c.JSON(http.StatusOK, orders)
// }


// GET /orders/:id
func GetOrderDetail(c *gin.Context) {
	id := c.Param("id")

	order, err := services.GetOrderDetail(id)
	if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": err.Error(),
        })
        return
    }
	c.JSON(http.StatusOK, order)
}

package controllers

import (
	"database/sql"
	"net/http"

	"api-golang/config"
	"api-golang/models"

	"github.com/gin-gonic/gin"
)

func Checkout(c *gin.Context) {
	var req models.CheckoutRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON salah"})
		return
	}

	if req.CustomerName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "customer_name wajib diisi"})
		return
	}

	if len(req.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "items tidak boleh kosong"})
		return
	}

	// transaction start
	tx, err := config.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi"})
		return
	}

	// kalau ada error di tengah jalan, rollback otomatis
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	totalPrice := 0

	// 1) Insert order dulu (total sementara 0)
	result, err := tx.Exec(
		"INSERT INTO orders (customer_name, total_price) VALUES (?, ?)",
		req.CustomerName, 0,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat order"})
		return
	}

	orderID64, _ := result.LastInsertId()
	orderID := int(orderID64)

	// 2) Loop items
	for _, item := range req.Items {

		if item.ProductID <= 0 || item.Qty <= 0 {
			err = sql.ErrNoRows
			c.JSON(http.StatusBadRequest, gin.H{"error": "product_id dan qty harus valid"})
			return
		}

		// Ambil product + lock row supaya stok aman
		var productName string
		var price int
		var stock int

		err = tx.QueryRow(
			"SELECT name, price, stock FROM products WHERE id=? FOR UPDATE",
			item.ProductID,
		).Scan(&productName, &price, &stock)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Product tidak ditemukan",
				"product_id": item.ProductID,
			})
			return
		}

		// cek stok
		if stock < item.Qty {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Stock tidak cukup",
				"product_id": item.ProductID,
				"stock": stock,
				"qty": item.Qty,
			})
			return
		}

		subtotal := price * item.Qty
		totalPrice += subtotal

		// insert order_items
		_, err = tx.Exec(
			`INSERT INTO order_items (order_id, product_id, qty, price, subtotal)
			 VALUES (?, ?, ?, ?, ?)`,
			orderID, item.ProductID, item.Qty, price, subtotal,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal insert order_items"})
			return
		}

		// kurangi stock
		_, err = tx.Exec(
			"UPDATE products SET stock = stock - ? WHERE id=?",
			item.Qty, item.ProductID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update stock"})
			return
		}
	}

	// 3) update total_price order
	_, err = tx.Exec("UPDATE orders SET total_price=? WHERE id=?", totalPrice, orderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update total order"})
		return
	}

	// 4) commit
	err = tx.Commit()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal commit transaksi"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":      "Checkout berhasil",
		"order_id":     orderID,
		"customer_name": req.CustomerName,
		"total_price":  totalPrice,
	})
}

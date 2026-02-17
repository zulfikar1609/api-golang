package controllers

import (
	"net/http"
	"strconv"

	"api-golang/config"
	"api-golang/models"

	"github.com/gin-gonic/gin"
)

// GET /products
func GetProducts(c *gin.Context) {
	rows, err := config.DB.Query("SELECT id, name, price, stock FROM products")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var products []models.Product

	for rows.Next() {
		var product models.Product
		err := rows.Scan(&product.ID, &product.Name, &product.Price, &product.Stock)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		products = append(products, product)
	}

	c.JSON(http.StatusOK, products)
}

// GET /products/:id
func GetProductByID(c *gin.Context) {
	id := c.Param("id")

	var product models.Product
	err := config.DB.QueryRow("SELECT id, name, price, stock FROM products WHERE id=?", id).
		Scan(&product.ID, &product.Name, &product.Price, &product.Stock)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Product tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, product)
}

// POST /products
func CreateProduct(c *gin.Context) {
	var product models.Product

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON salah"})
		return
	}

	result, err := config.DB.Exec(
		"INSERT INTO products (name, price, stock) VALUES (?, ?, ?)",
		product.Name, product.Price, product.Stock,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	lastID, _ := result.LastInsertId()
	product.ID = int(lastID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Product berhasil ditambahkan",
		"data":    product,
	})
}

// PUT /products/:id
func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON salah"})
		return
	}

	_, err := config.DB.Exec(
		"UPDATE products SET name=?, price=?, stock=? WHERE id=?",
		product.Name, product.Price, product.Stock, id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	idInt, _ := strconv.Atoi(id)
	product.ID = idInt

	c.JSON(http.StatusOK, gin.H{
		"message": "Product berhasil diupdate",
		"data":    product,
	})
}

// DELETE /products/:id
func DeleteProduct(c *gin.Context) {
	id := c.Param("id")

	_, err := config.DB.Exec("DELETE FROM products WHERE id=?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product berhasil dihapus"})
}

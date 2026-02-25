package repositories

import (
	"api-golang/config"
	"api-golang/models"
	"strconv"
)

func GetAllProduct() ([]models.Product, error){
	rows, err := config.DB.Query("SELECT id, name, price, stock FROM products")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product

	for rows.Next() {
		var product models.Product
		err := rows.Scan(&product.ID, &product.Name, &product.Price, &product.Stock)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, err

}

func GetProductId(id string) (models.Product, error){
	var product models.Product
	err := config.DB.QueryRow("SELECT id, name, price, stock FROM products WHERE id=?", id).
		Scan(&product.ID, &product.Name, &product.Price, &product.Stock)

	if err != nil {
		return models.Product{}, err
	}

	return product, err
}

func CreateProduct(product models.Product) (models.Product, error) {

	result, err := config.DB.Exec(
		"INSERT INTO products (name, price, stock) VALUES (?, ?, ?)",
		product.Name, product.Price, product.Stock,
	)

	if err != nil {
		return models.Product{}, err
	}

	lastID, _ := result.LastInsertId()
	product.ID = int(lastID)

	return product, nil
}

func UpdateProduct(id string, product models.Product) (models.Product, error){
	_, err := config.DB.Exec(
		"UPDATE products SET name=?, price=?, stock=? WHERE id=?",
		product.Name, product.Price, product.Stock, id,
	)

	if err != nil {
		return models.Product{}, err
	}

	idInt, _ := strconv.Atoi(id)
	product.ID = idInt

	return product,  nil
}

func DeteleProduct(id string, product models.Product) (models.Product, error){
	_, err := config.DB.Exec("DELETE FROM products WHERE id=?", id)
	if err != nil {
		return models.Product{}, err
	}

	return product, nil 
}

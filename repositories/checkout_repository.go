package repositories

import (
	"api-golang/models"
	"database/sql"
)

func InsertOrder(tx *sql.Tx, customerName string) (int, error) {

	result, err := tx.Exec(
		"INSERT INTO orders (customer_name, total_price) VALUES (?, ?)",
		customerName, 0,
	)
	if err != nil {
		return 0, err
	}

	lastID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(lastID), nil
}

func GetProductForUpdate(tx *sql.Tx, productID int) (models.Product, error) {

	var product models.Product

	err := tx.QueryRow(
		"SELECT id, name, price, stock FROM products WHERE id=? FOR UPDATE",
		productID,
	).Scan(&product.ID, &product.Name, &product.Price, &product.Stock)

	if err != nil {
		return models.Product{}, err
	}

	return product, nil
}

func InsertOrderItem(
	tx *sql.Tx,
	orderID int,
	productID int,
	qty int,
	price int,
	subtotal int,
) error {

	_, err := tx.Exec(
		`INSERT INTO order_items 
		(order_id, product_id, qty, price, subtotal)
		VALUES (?, ?, ?, ?, ?)`,
		orderID, productID, qty, price, subtotal,
	)

	return err
}


func UpdateStock(tx *sql.Tx, productID int, qty int) error {

	_, err := tx.Exec(
		"UPDATE products SET stock = stock - ? WHERE id=?",
		qty, productID,
	)

	return err
}

func UpdateOrderTotal(tx *sql.Tx, orderID int, total int) error {

	_, err := tx.Exec(
		"UPDATE orders SET total_price=? WHERE id=?",
		total, orderID,
	)

	return err
}


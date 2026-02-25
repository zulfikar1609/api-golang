package services

import (
	"api-golang/models"
	"api-golang/repositories"
)

func GetProductServices() ([]models.Product, error) {
	return repositories.GetAllProduct()
}

func GetProductServicesID(id string) (models.Product, error) {
    return repositories.GetProductId(id)
}

func CreateProduct(product models.Product) (models.Product, error) {
	return repositories.CreateProduct(product)
}

func UpdateProduct(id string, product models.Product) (models.Product, error) {
	return repositories.UpdateProduct(id, product)
}

func DeleteProduct(id string, product models.Product) (models.Product, error) {
	return repositories.DeteleProduct(id, product)
}
package services

import (
	"api-golang/models"
	"api-golang/repositories"
)

func GetOdersService() ([]models.Order, error){
	return repositories.GetAllOrders()
}

func GetOrderDetail(id string) (models.OrderDetailResponse, error) {
    return repositories.GetOrderByID(id)
}

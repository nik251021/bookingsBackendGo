package repository

import (
	"booking-backend/internal/database"
	"booking-backend/internal/models"
)

func GetAllServices() []models.Service {
	var services []models.Service
	database.DB.Find(&services)
	return services
}

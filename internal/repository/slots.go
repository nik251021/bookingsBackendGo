package repository

import (
	"booking-backend/internal/database"
	"booking-backend/internal/models"
)

func GetAllSlots() []models.Slot {
	var slots []models.Slot
	database.DB.Find(&slots)
	return slots
}

func GetAvailableSlots() []models.Slot {
	var slots []models.Slot
	database.DB.Where("is_booked = ?", false).Find(&slots)
	return slots
}

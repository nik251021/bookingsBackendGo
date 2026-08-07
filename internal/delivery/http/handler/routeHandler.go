package handler

import (
	"booking-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

func GetServices(c *gin.Context) {
	services := repository.GetAllServices()

	c.JSON(200, gin.H{
		"services": services,
	})
}

func GetSlots(c *gin.Context) {
	slots := repository.GetAvailableSlots()

	c.JSON(200, gin.H{
		"slots": slots,
	})
}

type CreateBookingInput struct {
	SlotID      uint   `json:"slot_id" binding:"required"`
	ClientName  string `json:"client_name" binding:"required"`
	ClientPhone string `json:"client_phone" binding:"required"`
}

func CreateBooking(c *gin.Context) {
	var input CreateBookingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := repository.CreateBookingTx(input.SlotID, input.ClientName, input.ClientPhone)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"status":  "success",
		"message": "booking created successfully",
	})
}

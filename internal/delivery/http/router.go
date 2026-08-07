package http

import (
	"booking-backend/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/services", handler.GetServices)
		api.GET("/slots", handler.GetSlots)
		api.POST("/bookings", handler.CreateBooking)
	}

	return r
}

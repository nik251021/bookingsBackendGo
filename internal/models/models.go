package models

import (
	"time"

	"gorm.io/gorm"
)

type Service struct {
	gorm.Model
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	DurationMinutes int     `json:"duration_minutes"`
	Price           float64 `json:"price"`
}

type Slot struct {
	gorm.Model
	ServiceID uint      `json:"service_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	IsBooked  bool      `json:"is_booked" gorm:"default:false"`
}

type Booking struct {
	gorm.Model
	SlotId      uint   `json:"slot_id"`
	Slot        Slot   `json:"slot"`
	ClientName  string `json:"client_name"`
	ClientPhone string `json:"client_phone"`
	Status      string `json:"status" gorm:"default:'pending'"`
}

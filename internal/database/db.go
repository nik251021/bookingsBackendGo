package database

import (
	"booking-backend/internal/models"
	"log"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("database.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = DB.AutoMigrate(&models.Service{}, &models.Slot{}, &models.Booking{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	var count int64
	DB.Model(&models.Service{}).Count(&count)
	if count == 0 {
		service := models.Service{Title: "Тестовая услуга", DurationMinutes: 60, Price: 100.0}
		DB.Create(&service)

		slot := models.Slot{ServiceID: service.ID, StartTime: time.Now(), EndTime: time.Now().Add(time.Hour)}
		DB.Create(&slot)
		log.Println("Database seeded with test data!")
	}

	log.Println("Database connected and migrated successfully!")
}

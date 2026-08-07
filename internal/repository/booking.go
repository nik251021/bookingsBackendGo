package repository

import (
	"booking-backend/internal/database"
	"booking-backend/internal/models"
	"errors"

	"gorm.io/gorm"
)

func CreateBookingTx(slotID uint, clientName, clientPhone string) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		var slot models.Slot

		if err := tx.First(&slot, slotID).Error; err != nil {
			return errors.New("slot not found")
		}

		if slot.IsBooked {
			return errors.New("slot is already booked")
		}

		slot.IsBooked = true
		if err := tx.Save(&slot).Error; err != nil {
			return err
		}

		booking := models.Booking{
			SlotId:      slotID,
			ClientName:  clientName,
			ClientPhone: clientPhone,
			Status:      "confirmed",
		}

		if err := tx.Create(&booking).Error; err != nil {
			return err
		}

		return nil
	})
}

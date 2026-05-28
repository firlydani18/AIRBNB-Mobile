package repository

import (
	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"gorm.io/gorm"
)

type BookingRepository interface {
	Create(booking *domain.Booking) error
	FindByUser(userID uint) ([]domain.Booking, error)
}

type bookingRepository struct {
	db *gorm.DB
}

// NewBookingRepository membuat implementasi repository booking.
func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepository{db: db}
}

// Create menyimpan booking baru ke database.
func (r *bookingRepository) Create(booking *domain.Booking) error {
	return r.db.Create(booking).Error
}

// FindByUser mengambil booking milik user (beserta data property).
func (r *bookingRepository) FindByUser(userID uint) ([]domain.Booking, error) {
	var bookings []domain.Booking
	err := r.db.
		Preload("Property").
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("created_at DESC").
		Find(&bookings).Error
	if err != nil {
		return nil, err
	}
	return bookings, nil
}

package usecase

import (
	"errors"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/repository"
)

type BookingUsecase interface {
	Create(input BookingInput) (*domain.Booking, error)
	FindByUser(userID uint) ([]domain.Booking, error)
}

type BookingInput struct {
	UserID       uint
	PropertyID   uint
	CheckInDate  time.Time
	CheckOutDate time.Time
	GuestCount   int
}

type bookingUsecase struct {
	bookingRepo  repository.BookingRepository
	propertyRepo repository.PropertyRepository
}

// NewBookingUsecase membuat usecase booking.
func NewBookingUsecase(bookingRepo repository.BookingRepository, propertyRepo repository.PropertyRepository) BookingUsecase {
	return &bookingUsecase{
		bookingRepo:  bookingRepo,
		propertyRepo: propertyRepo,
	}
}

// Create memvalidasi input booking lalu menghitung total biaya.
func (u *bookingUsecase) Create(input BookingInput) (*domain.Booking, error) {
	if !input.CheckOutDate.After(input.CheckInDate) {
		return nil, errors.New("check_out_date must be after check_in_date")
	}
	if input.GuestCount <= 0 {
		return nil, errors.New("guest_count must be positive")
	}

	property, err := u.propertyRepo.FindByID(input.PropertyID)
	if err != nil {
		return nil, err
	}
	if property == nil {
		return nil, errors.New("property not found")
	}
	if input.GuestCount > property.MaxGuest {
		return nil, errors.New("guest_count exceeds property max guest")
	}

	nights := int(input.CheckOutDate.Sub(input.CheckInDate).Hours() / 24)
	if nights <= 0 {
		return nil, errors.New("minimum stay is one night")
	}

	baseAmount := float64(nights) * property.PricePerNight
	cleaningFee := 12.0
	serviceFee := baseAmount * 0.1
	totalAmount := baseAmount + cleaningFee + serviceFee

	booking := &domain.Booking{
		UserID:       input.UserID,
		PropertyID:   input.PropertyID,
		CheckInDate:  input.CheckInDate,
		CheckOutDate: input.CheckOutDate,
		GuestCount:   input.GuestCount,
		Nights:       nights,
		BaseAmount:   baseAmount,
		CleaningFee:  cleaningFee,
		ServiceFee:   serviceFee,
		TotalAmount:  totalAmount,
		Status:       "pending",
	}
	if err := u.bookingRepo.Create(booking); err != nil {
		return nil, err
	}
	return booking, nil
}

// FindByUser mengambil daftar booking user.
func (u *bookingUsecase) FindByUser(userID uint) ([]domain.Booking, error) {
	return u.bookingRepo.FindByUser(userID)
}

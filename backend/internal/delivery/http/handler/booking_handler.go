package handler

import (
	"net/http"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/helper"
	"github.com/aku/mobile-airbnb/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BookingHandler struct {
	uc usecase.BookingUsecase
	db *gorm.DB
}

// NewBookingHandler membuat handler booking.
func NewBookingHandler(uc usecase.BookingUsecase, db *gorm.DB) *BookingHandler {
	return &BookingHandler{uc: uc, db: db}
}

type createBookingRequest struct {
	PropertyID   uint   `json:"property_id" binding:"required"`
	CheckInDate  string `json:"check_in_date" binding:"required"`
	CheckOutDate string `json:"check_out_date" binding:"required"`
	GuestCount   int    `json:"guest_count" binding:"required,gte=1"`
}

// Create membuat booking baru dari input tanggal dan jumlah tamu.
func (h *BookingHandler) Create(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	checkIn, err := time.Parse("2006-01-02", req.CheckInDate)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "invalid check_in_date format, use YYYY-MM-DD")
		return
	}
	checkOut, err := time.Parse("2006-01-02", req.CheckOutDate)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "invalid check_out_date format, use YYYY-MM-DD")
		return
	}

	booking, err := h.uc.Create(usecase.BookingInput{
		UserID:       userID,
		PropertyID:   req.PropertyID,
		CheckInDate:  checkIn,
		CheckOutDate: checkOut,
		GuestCount:   req.GuestCount,
	})
	if err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	// Simpan notifikasi in-app sebagai feedback booking berhasil dibuat.
	_ = h.db.Create(&domain.Notification{
		UserID: userID,
		Type:   "booking",
		Title:  "Booking Created",
		Body:   "Booking kamu berhasil dibuat dan menunggu pembayaran.",
	}).Error
	helper.Success(c, http.StatusCreated, booking)
}

// FindMyBookings mengambil riwayat booking milik user yang login.
func (h *BookingHandler) FindMyBookings(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	bookings, err := h.uc.FindByUser(userID)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, bookings)
}

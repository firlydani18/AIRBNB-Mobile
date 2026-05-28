package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/helper"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/queue"
	"github.com/aku/mobile-airbnb/backend/internal/usecase"
	"github.com/gin-gonic/gin"
)

type BookingHandler struct {
	uc  usecase.BookingUsecase
	pub queue.Publisher
}

// NewBookingHandler membuat handler booking.
func NewBookingHandler(uc usecase.BookingUsecase, pub queue.Publisher) *BookingHandler {
	return &BookingHandler{uc: uc, pub: pub}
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
	// Publikasi job booking.created; worker akan mengurus notifikasi async.
	idem := fmt.Sprintf("booking-created-%d", booking.ID)
	if err := h.pub.PublishBookingCreated(context.Background(), queue.BookingCreatedPayload{
		BookingID: booking.ID,
		UserID:    userID,
	}, idem); err != nil {
		log.Printf("publish booking job failed: %v", err)
	}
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

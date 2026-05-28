package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/helper"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/queue"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PaymentHandler struct {
	db  *gorm.DB
	cfg config.Config
	pub queue.Publisher
}

// NewPaymentHandler membuat handler pembayaran.
func NewPaymentHandler(db *gorm.DB, cfg config.Config, pub queue.Publisher) *PaymentHandler {
	return &PaymentHandler{db: db, cfg: cfg, pub: pub}
}

type mockPayRequest struct {
	BookingID uint `json:"booking_id" binding:"required"`
}

// MockPay mensimulasikan pembayaran booking untuk mode demo/portfolio.
func (h *PaymentHandler) MockPay(c *gin.Context) {
	// Mock payment dipakai untuk demo portfolio saat gateway real belum diaktifkan.
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req mockPayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	var booking domain.Booking
	if err := h.db.Where("id = ? AND user_id = ? AND deleted_at IS NULL", req.BookingID, userID).First(&booking).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "booking not found")
		return
	}

	if booking.Status == "paid" {
		helper.Error(c, http.StatusBadRequest, "booking already paid")
		return
	}

	idem := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	if idem == "" {
		idem = fmt.Sprintf("payment-process-%d", booking.ID)
	}
	if h.pub.Enabled() {
		err := h.pub.PublishPaymentProcess(context.Background(), queue.PaymentProcessPayload{
			BookingID: booking.ID,
			UserID:    userID,
			Provider:  "mock-payment",
		}, idem)
		if err != nil {
			helper.Error(c, http.StatusServiceUnavailable, "queue unavailable, please retry")
			return
		}
		helper.Success(c, http.StatusAccepted, gin.H{
			"message":         "payment job queued",
			"booking_id":      booking.ID,
			"idempotency_key": idem,
		})
		return
	}
	// Fallback sinkron jika queue tidak aktif.
	if err := h.processMockSync(userID, &booking); err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusCreated, gin.H{
		"message":    "payment processed synchronously",
		"booking_id": booking.ID,
	})
}

// History mengambil riwayat pembayaran milik user login.
func (h *PaymentHandler) History(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var bookings []domain.Booking
	if err := h.db.Where("user_id = ? AND deleted_at IS NULL", userID).Find(&bookings).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	if len(bookings) == 0 {
		helper.Success(c, http.StatusOK, []domain.Payment{})
		return
	}

	ids := make([]uint, 0, len(bookings))
	for _, b := range bookings {
		ids = append(ids, b.ID)
	}

	var payments []domain.Payment
	if err := h.db.Where("booking_id IN ?", ids).Order("created_at DESC").Find(&payments).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, payments)
}

// Invoice mengembalikan ringkasan invoice berdasarkan booking.
func (h *PaymentHandler) Invoice(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	bookingID, err := parseUintParam(c, "bookingId")
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "invalid booking id")
		return
	}

	var booking domain.Booking
	if err := h.db.Preload("Property").Where("id = ? AND user_id = ?", bookingID, userID).First(&booking).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "booking not found")
		return
	}

	var payment domain.Payment
	if err := h.db.Where("booking_id = ?", booking.ID).First(&payment).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "payment not found")
		return
	}

	helper.Success(c, http.StatusOK, gin.H{
		"invoice_no": fmt.Sprintf("INV-%06d", booking.ID),
		"booking":    booking,
		"payment":    payment,
		"issued_at":  time.Now(),
	})
}

type checkoutRequest struct {
	BookingID uint   `json:"booking_id" binding:"required"`
	Method    string `json:"method" binding:"required"`
}

// Checkout memilih metode checkout (mock atau midtrans) dan menyiapkan respons lanjutannya.
func (h *PaymentHandler) Checkout(c *gin.Context) {
	// Endpoint ini bertindak sebagai gateway selector:
	// method=mock -> alur demo
	// method=midtrans -> generate payload redirect config-based
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req checkoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	var booking domain.Booking
	if err := h.db.Where("id = ? AND user_id = ? AND deleted_at IS NULL", req.BookingID, userID).First(&booking).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "booking not found")
		return
	}

	method := strings.ToLower(strings.TrimSpace(req.Method))
	if method == "mock" {
		helper.Success(c, http.StatusOK, gin.H{
			"method":      "mock",
			"booking_id":  booking.ID,
			"next_action": "call /api/v1/payments/mock/pay to enqueue payment worker",
		})
		return
	}

	if method != "midtrans" {
		helper.Error(c, http.StatusBadRequest, "unsupported method")
		return
	}

	if strings.TrimSpace(h.cfg.MidtransServerKey) == "" || strings.TrimSpace(h.cfg.MidtransClientKey) == "" {
		// Validasi konfigurasi supaya error cepat terlihat di tahap setup.
		helper.Error(c, http.StatusBadRequest, "midtrans is not configured, fill MIDTRANS_SERVER_KEY and MIDTRANS_CLIENT_KEY")
		return
	}

	orderID := fmt.Sprintf("ORDER-%d-%d", booking.ID, time.Now().Unix())
	redirectURL := fmt.Sprintf("%s?order_id=%s&gross_amount=%.0f", strings.TrimSpace(h.cfg.MidtransSnapURL), orderID, booking.TotalAmount)
	helper.Success(c, http.StatusOK, gin.H{
		"method":          "midtrans",
		"order_id":        orderID,
		"redirect_url":    redirectURL,
		"client_key":      h.cfg.MidtransClientKey,
		"merchant_id":     h.cfg.MidtransMerchantID,
		"status":          "pending",
		"message":         "manual integration point ready, connect webhook to finalize booking status",
		"booking_id":      booking.ID,
		"transaction_amt": booking.TotalAmount,
	})
}

func (h *PaymentHandler) processMockSync(userID uint, booking *domain.Booking) error {
	ref := fmt.Sprintf("MOCK-%d-%d", booking.ID, time.Now().Unix())
	payment := &domain.Payment{
		BookingID:   booking.ID,
		Provider:    "mock-payment",
		Status:      "paid",
		ReferenceNo: ref,
		Amount:      booking.TotalAmount,
		PaidAt:      time.Now(),
	}

	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("booking_id = ?", booking.ID).Delete(&domain.Payment{}).Error; err != nil {
			return err
		}
		if err := tx.Create(payment).Error; err != nil {
			return err
		}
		if err := tx.Model(booking).Update("status", "paid").Error; err != nil {
			return err
		}
		return tx.Create(&domain.Notification{
			UserID: userID,
			Type:   "payment",
			Title:  "Payment Success",
			Body:   fmt.Sprintf("Booking #%d berhasil dibayar.", booking.ID),
		}).Error
	}); err != nil {
		log.Printf("sync payment failed: %v", err)
		return err
	}
	return nil
}

package handler

import (
	"net/http"
	"strconv"

	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/helper"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ReviewHandler struct {
	db *gorm.DB
}

// NewReviewHandler membuat handler review.
func NewReviewHandler(db *gorm.DB) *ReviewHandler {
	return &ReviewHandler{db: db}
}

type createReviewRequest struct {
	BookingID  uint   `json:"booking_id" binding:"required"`
	PropertyID uint   `json:"property_id" binding:"required"`
	Rating     int    `json:"rating" binding:"required,gte=1,lte=5"`
	Comment    string `json:"comment" binding:"required,min=2"`
}

// Create menambahkan review baru untuk property yang sudah dibooking.
func (h *ReviewHandler) Create(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	review := &domain.Review{
		BookingID:  req.BookingID,
		UserID:     userID,
		PropertyID: req.PropertyID,
		Rating:     req.Rating,
		Comment:    req.Comment,
	}
	if err := h.db.Create(review).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusCreated, review)
}

// FindByProperty mengambil seluruh review milik sebuah property.
func (h *ReviewHandler) FindByProperty(c *gin.Context) {
	propertyID, err := strconv.Atoi(c.Param("propertyId"))
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "invalid property id")
		return
	}

	var reviews []domain.Review
	if err := h.db.Where("property_id = ? AND deleted_at IS NULL", propertyID).Order("created_at DESC").Find(&reviews).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, reviews)
}

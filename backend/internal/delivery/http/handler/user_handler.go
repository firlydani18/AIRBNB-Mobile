package handler

import (
	"net/http"

	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/helper"
	"github.com/aku/mobile-airbnb/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct {
	uc usecase.UserUsecase
	db *gorm.DB
}

// NewUserHandler membuat handler untuk endpoint user/profile.
func NewUserHandler(uc usecase.UserUsecase, db *gorm.DB) *UserHandler {
	return &UserHandler{uc: uc, db: db}
}

// Me mengambil profil user yang sedang login.
func (h *UserHandler) Me(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.uc.GetMe(userID)
	if err != nil {
		helper.Error(c, http.StatusNotFound, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, user)
}

type updateProfileRequest struct {
	FullName  string `json:"full_name" binding:"required,min=3"`
	Phone     string `json:"phone"`
	AvatarURL string `json:"avatar_url"`
}

// UpdateProfile memperbarui data profil dasar user.
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.uc.UpdateProfile(userID, usecase.UpdateProfileInput{
		FullName:  req.FullName,
		Phone:     req.Phone,
		AvatarURL: req.AvatarURL,
	})
	if err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, user)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

// ChangePassword mengubah password setelah validasi password lama.
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.uc.ChangePassword(userID, req.CurrentPassword, req.NewPassword); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, gin.H{"message": "password changed"})
}

type updateSettingsRequest struct {
	BookingNotif    bool   `json:"booking_notif"`
	PaymentNotif    bool   `json:"payment_notif"`
	ChatNotif       bool   `json:"chat_notif"`
	MarketingNotif  bool   `json:"marketing_notif"`
	DarkModeEnabled bool   `json:"dark_mode_enabled"`
	PushToken       string `json:"push_token"`
}

// GetSettings mengambil preferensi notifikasi/tampilan user.
func (h *UserHandler) GetSettings(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	settings, err := h.uc.GetSettings(userID)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, settings)
}

// UpdateSettings menyimpan perubahan preferensi user.
func (h *UserHandler) UpdateSettings(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req updateSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	settings, err := h.uc.UpdateSettings(userID, usecase.UpdateSettingInput{
		BookingNotif:    req.BookingNotif,
		PaymentNotif:    req.PaymentNotif,
		ChatNotif:       req.ChatNotif,
		MarketingNotif:  req.MarketingNotif,
		DarkModeEnabled: req.DarkModeEnabled,
		PushToken:       req.PushToken,
	})
	if err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, settings)
}

// GetWishlist mengambil daftar property favorit user.
func (h *UserHandler) GetWishlist(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var wishlists []domain.Wishlist
	if err := h.db.Where("user_id = ?", userID).Find(&wishlists).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	propertyIDs := make([]uint, 0, len(wishlists))
	for _, w := range wishlists {
		propertyIDs = append(propertyIDs, w.PropertyID)
	}

	var properties []domain.Property
	if len(propertyIDs) > 0 {
		if err := h.db.Where("id IN ? AND deleted_at IS NULL", propertyIDs).Preload("Images").Find(&properties).Error; err != nil {
			helper.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
	}

	helper.Success(c, http.StatusOK, gin.H{
		"items": properties,
		"count": len(properties),
	})
}

// AddWishlist menambahkan property ke wishlist user.
func (h *UserHandler) AddWishlist(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	propertyID, err := parseUintParam(c, "propertyId")
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "invalid property id")
		return
	}

	item := &domain.Wishlist{
		UserID:     userID,
		PropertyID: propertyID,
	}
	if err := h.db.Where("user_id = ? AND property_id = ?", userID, propertyID).FirstOrCreate(item).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusCreated, item)
}

// RemoveWishlist menghapus property dari wishlist user.
func (h *UserHandler) RemoveWishlist(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	propertyID, err := parseUintParam(c, "propertyId")
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "invalid property id")
		return
	}

	if err := h.db.Where("user_id = ? AND property_id = ?", userID, propertyID).Delete(&domain.Wishlist{}).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, gin.H{"message": "wishlist removed"})
}

// Notifications mengambil notifikasi in-app user.
func (h *UserHandler) Notifications(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var items []domain.Notification
	if err := h.db.Where("user_id = ?", userID).Order("created_at DESC").Limit(50).Find(&items).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, items)
}

// MarkNotificationRead menandai notifikasi tertentu sebagai telah dibaca.
func (h *UserHandler) MarkNotificationRead(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	notificationID, err := parseUintParam(c, "notificationId")
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "invalid notification id")
		return
	}

	if err := h.db.Model(&domain.Notification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Update("is_read", true).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, gin.H{"message": "notification marked as read"})
}

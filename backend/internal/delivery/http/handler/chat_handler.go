package handler

import (
	"net/http"
	"strconv"

	"github.com/aku/mobile-airbnb/backend/internal/delivery/ws"
	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/helper"
	"github.com/aku/mobile-airbnb/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ChatHandler struct {
	uc  usecase.ChatUsecase
	hub *ws.Hub
	db  *gorm.DB
}

// NewChatHandler membuat handler chat berbasis REST + websocket hub.
func NewChatHandler(uc usecase.ChatUsecase, hub *ws.Hub, db *gorm.DB) *ChatHandler {
	return &ChatHandler{uc: uc, hub: hub, db: db}
}

type sendMessageRequest struct {
	ReceiverID uint   `json:"receiver_id" binding:"required"`
	BookingID  uint   `json:"booking_id"`
	Content    string `json:"content"`
	ImageURL   string `json:"image_url"`
}

// Send menyimpan pesan dan mengirimkannya realtime ke user penerima jika online.
func (h *ChatHandler) Send(c *gin.Context) {
	senderID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req sendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	msg := &domain.Message{
		SenderID:   senderID,
		ReceiverID: req.ReceiverID,
		BookingID:  req.BookingID,
		Content:    req.Content,
		ImageURL:   req.ImageURL,
	}
	if err := h.uc.SendMessage(msg); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	h.hub.SendToUser(req.ReceiverID, gin.H{
		"type":    "chat_message",
		"message": msg,
	})
	// Notifikasi in-app dibuat agar penerima bisa melihat pesan baru dari inbox.
	_ = h.db.Create(&domain.Notification{
		UserID: req.ReceiverID,
		Type:   "chat",
		Title:  "New Message",
		Body:   "Kamu menerima pesan baru.",
	}).Error
	helper.Success(c, http.StatusCreated, msg)
}

// GetConversation mengambil histori chat antara user login dan peer tertentu.
func (h *ChatHandler) GetConversation(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	peerIDRaw, err := strconv.Atoi(c.Query("peer_id"))
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "peer_id is required")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	items, err := h.uc.FindConversation(userID, uint(peerIDRaw), limit)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, items)
}

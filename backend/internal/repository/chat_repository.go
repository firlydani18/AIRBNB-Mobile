package repository

import (
	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"gorm.io/gorm"
)

type ChatRepository interface {
	CreateMessage(message *domain.Message) error
	FindConversation(userID, peerID uint, limit int) ([]domain.Message, error)
}

type chatRepository struct {
	db *gorm.DB
}

// NewChatRepository membuat implementasi repository chat.
func NewChatRepository(db *gorm.DB) ChatRepository {
	return &chatRepository{db: db}
}

// CreateMessage menyimpan pesan chat baru.
func (r *chatRepository) CreateMessage(message *domain.Message) error {
	return r.db.Create(message).Error
}

// FindConversation mengambil percakapan dua user dengan limit tertentu.
func (r *chatRepository) FindConversation(userID, peerID uint, limit int) ([]domain.Message, error) {
	var messages []domain.Message
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	err := r.db.
		Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)", userID, peerID, peerID, userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&messages).Error
	return messages, err
}

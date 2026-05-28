package usecase

import (
	"errors"

	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/repository"
)

type ChatUsecase interface {
	SendMessage(message *domain.Message) error
	FindConversation(userID, peerID uint, limit int) ([]domain.Message, error)
}

type chatUsecase struct {
	repo repository.ChatRepository
}

// NewChatUsecase membuat usecase chat.
func NewChatUsecase(repo repository.ChatRepository) ChatUsecase {
	return &chatUsecase{repo: repo}
}

// SendMessage memvalidasi bahwa pesan punya konten teks atau image.
func (u *chatUsecase) SendMessage(message *domain.Message) error {
	if message.Content == "" && message.ImageURL == "" {
		return errors.New("content or image_url is required")
	}
	return u.repo.CreateMessage(message)
}

// FindConversation mengambil histori percakapan dua user.
func (u *chatUsecase) FindConversation(userID, peerID uint, limit int) ([]domain.Message, error) {
	return u.repo.FindConversation(userID, peerID, limit)
}

package usecase

import (
	"errors"

	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserUsecase interface {
	GetMe(userID uint) (*domain.User, error)
	UpdateProfile(userID uint, input UpdateProfileInput) (*domain.User, error)
	ChangePassword(userID uint, currentPassword, newPassword string) error
	GetSettings(userID uint) (*domain.UserSetting, error)
	UpdateSettings(userID uint, input UpdateSettingInput) (*domain.UserSetting, error)
}

type UpdateProfileInput struct {
	FullName  string
	Phone     string
	AvatarURL string
}

type UpdateSettingInput struct {
	BookingNotif    bool
	PaymentNotif    bool
	ChatNotif       bool
	MarketingNotif  bool
	DarkModeEnabled bool
	PushToken       string
}

type userUsecase struct {
	userRepo repository.UserRepository
	db       *gorm.DB
}

// NewUserUsecase membuat usecase user/profile.
func NewUserUsecase(userRepo repository.UserRepository, db *gorm.DB) UserUsecase {
	return &userUsecase{
		userRepo: userRepo,
		db:       db,
	}
}

// GetMe mengambil profil user sekaligus memastikan user settings tersedia.
func (u *userUsecase) GetMe(userID uint) (*domain.User, error) {
	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	var settings domain.UserSetting
	if err := u.db.Where("user_id = ?", userID).First(&settings).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		settings = domain.UserSetting{
			UserID:          userID,
			BookingNotif:    true,
			PaymentNotif:    true,
			ChatNotif:       true,
			MarketingNotif:  false,
			DarkModeEnabled: false,
		}
		if err := u.db.Create(&settings).Error; err != nil {
			return nil, err
		}
	}
	user.Settings = settings
	return user, nil
}

// UpdateProfile memperbarui data profil dasar user.
func (u *userUsecase) UpdateProfile(userID uint, input UpdateProfileInput) (*domain.User, error) {
	user, err := u.GetMe(userID)
	if err != nil {
		return nil, err
	}

	user.FullName = input.FullName
	user.Phone = input.Phone
	user.AvatarURL = input.AvatarURL
	if err := u.userRepo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

// ChangePassword mengganti password setelah verifikasi password lama.
func (u *userUsecase) ChangePassword(userID uint, currentPassword, newPassword string) error {
	user, err := u.GetMe(userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		return errors.New("current password is invalid")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.PasswordHash = string(hash)
	return u.userRepo.Update(user)
}

// GetSettings mengambil konfigurasi notifikasi/preferensi user.
func (u *userUsecase) GetSettings(userID uint) (*domain.UserSetting, error) {
	_, err := u.GetMe(userID)
	if err != nil {
		return nil, err
	}

	var settings domain.UserSetting
	if err := u.db.Where("user_id = ?", userID).First(&settings).Error; err != nil {
		return nil, err
	}
	return &settings, nil
}

// UpdateSettings menyimpan perubahan preferensi notifikasi/dark mode/push token.
func (u *userUsecase) UpdateSettings(userID uint, input UpdateSettingInput) (*domain.UserSetting, error) {
	settings, err := u.GetSettings(userID)
	if err != nil {
		return nil, err
	}

	settings.BookingNotif = input.BookingNotif
	settings.PaymentNotif = input.PaymentNotif
	settings.ChatNotif = input.ChatNotif
	settings.MarketingNotif = input.MarketingNotif
	settings.DarkModeEnabled = input.DarkModeEnabled
	settings.PushToken = input.PushToken

	if err := u.db.Save(settings).Error; err != nil {
		return nil, err
	}
	return settings, nil
}

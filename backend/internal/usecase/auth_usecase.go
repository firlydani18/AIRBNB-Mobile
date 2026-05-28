package usecase

import (
	"errors"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/middleware"
	"github.com/aku/mobile-airbnb/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase interface {
	Register(input RegisterInput) (*domain.User, error)
	Login(email, password string) (*TokenPair, *domain.User, error)
	Refresh(refreshToken string) (*TokenPair, error)
}

type RegisterInput struct {
	FullName string
	Email    string
	Password string
	Role     domain.Role
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type authUsecase struct {
	userRepo       repository.UserRepository
	cfg            config.Config
	refreshToUser  map[string]uint
	refreshExpires map[string]time.Time
}

// NewAuthUsecase membuat usecase autentikasi.
func NewAuthUsecase(userRepo repository.UserRepository, cfg config.Config) AuthUsecase {
	return &authUsecase{
		userRepo:       userRepo,
		cfg:            cfg,
		refreshToUser:  map[string]uint{},
		refreshExpires: map[string]time.Time{},
	}
}

// Register mendaftarkan user baru dengan password ter-hash bcrypt.
func (u *authUsecase) Register(input RegisterInput) (*domain.User, error) {
	existing, err := u.userRepo.FindByEmail(input.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	if input.Role == "" {
		input.Role = domain.RoleGuest
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		FullName:     input.FullName,
		Email:        input.Email,
		PasswordHash: string(hash),
		Role:         input.Role,
	}
	if err := u.userRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

// Login memverifikasi kredensial dan menghasilkan token pair.
func (u *authUsecase) Login(email, password string) (*TokenPair, *domain.User, error) {
	user, err := u.userRepo.FindByEmail(email)
	if err != nil {
		return nil, nil, err
	}
	if user == nil {
		return nil, nil, errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	tokens, err := u.generateTokens(user.ID, string(user.Role))
	if err != nil {
		return nil, nil, err
	}
	return tokens, user, nil
}

// Refresh memvalidasi refresh token dan membuat token pair baru.
func (u *authUsecase) Refresh(refreshToken string) (*TokenPair, error) {
	userID, ok := u.refreshToUser[refreshToken]
	if !ok {
		return nil, errors.New("invalid refresh token")
	}
	if time.Now().After(u.refreshExpires[refreshToken]) {
		delete(u.refreshToUser, refreshToken)
		delete(u.refreshExpires, refreshToken)
		return nil, errors.New("expired refresh token")
	}

	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	delete(u.refreshToUser, refreshToken)
	delete(u.refreshExpires, refreshToken)
	return u.generateTokens(user.ID, string(user.Role))
}

// generateTokens membuat access + refresh token sekaligus menyimpan sesi refresh.
func (u *authUsecase) generateTokens(userID uint, role string) (*TokenPair, error) {
	accessToken, err := middleware.GenerateToken(u.cfg, userID, role, 15*time.Minute, false)
	if err != nil {
		return nil, err
	}
	refreshToken, err := middleware.GenerateToken(u.cfg, userID, role, 7*24*time.Hour, true)
	if err != nil {
		return nil, err
	}
	u.refreshToUser[refreshToken] = userID
	u.refreshExpires[refreshToken] = time.Now().Add(7 * 24 * time.Hour)

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

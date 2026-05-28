package handler

import (
	"net/http"
	"strings"

	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/helper"
	"github.com/aku/mobile-airbnb/backend/internal/usecase"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	uc usecase.AuthUsecase
}

// NewAuthHandler membuat instance handler auth.
func NewAuthHandler(uc usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

type registerRequest struct {
	FullName string `json:"full_name" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Role     string `json:"role"`
}

// Register menangani pembuatan akun baru.
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	role := domain.Role(strings.ToLower(req.Role))
	if role != domain.RoleGuest && role != domain.RoleHost && role != domain.RoleAdmin && role != domain.RoleSuperAdmin {
		role = domain.RoleGuest
	}

	user, err := h.uc.Register(usecase.RegisterInput{
		FullName: req.FullName,
		Email:    strings.ToLower(req.Email),
		Password: req.Password,
		Role:     role,
	})
	if err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	helper.Success(c, http.StatusCreated, user)
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Login memvalidasi kredensial lalu mengembalikan pasangan token.
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	tokens, user, err := h.uc.Login(strings.ToLower(req.Email), req.Password)
	if err != nil {
		helper.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, gin.H{
		"user":   user,
		"tokens": tokens,
	})
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Refresh menukar refresh token menjadi access token baru.
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	tokens, err := h.uc.Refresh(req.RefreshToken)
	if err != nil {
		helper.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, tokens)
}

// Logout placeholder untuk konsistensi endpoint auth.
func (h *AuthHandler) Logout(c *gin.Context) {
	helper.Success(c, http.StatusOK, gin.H{"message": "logged out"})
}

// ForgotPassword placeholder alur kirim OTP reset password.
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	helper.Success(c, http.StatusOK, gin.H{
		"message": "otp reset password has been sent (demo response)",
	})
}

// ResetPassword placeholder alur reset password.
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	helper.Success(c, http.StatusOK, gin.H{
		"message": "password reset success (demo response)",
	})
}

// VerifyOTP placeholder verifikasi OTP.
func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	helper.Success(c, http.StatusOK, gin.H{
		"message": "otp verified (demo response)",
	})
}

// GoogleLogin placeholder callback login Google OAuth.
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	helper.Success(c, http.StatusOK, gin.H{
		"message": "google login callback placeholder",
	})
}

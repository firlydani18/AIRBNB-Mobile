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

func NewAuthHandler(uc usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

type registerRequest struct {
	FullName string `json:"full_name" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Role     string `json:"role"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	role := domain.Role(strings.ToLower(req.Role))
	if role != domain.RoleGuest && role != domain.RoleHost && role != domain.RoleAdmin {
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

func (h *AuthHandler) Logout(c *gin.Context) {
	helper.Success(c, http.StatusOK, gin.H{"message": "logged out"})
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	helper.Success(c, http.StatusOK, gin.H{
		"message": "otp reset password has been sent (demo response)",
	})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	helper.Success(c, http.StatusOK, gin.H{
		"message": "password reset success (demo response)",
	})
}

func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	helper.Success(c, http.StatusOK, gin.H{
		"message": "otp verified (demo response)",
	})
}

func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	helper.Success(c, http.StatusOK, gin.H{
		"message": "google login callback placeholder",
	})
}

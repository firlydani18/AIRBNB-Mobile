package http

import (
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	"github.com/aku/mobile-airbnb/backend/internal/delivery/http/handler"
	"github.com/aku/mobile-airbnb/backend/internal/delivery/ws"
	"github.com/aku/mobile-airbnb/backend/internal/middleware"
	"github.com/aku/mobile-airbnb/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(
	router *gin.Engine,
	db *gorm.DB,
	cfg config.Config,
	authUC usecase.AuthUsecase,
	propertyUC usecase.PropertyUsecase,
	bookingUC usecase.BookingUsecase,
	chatUC usecase.ChatUsecase,
) {
	authHandler := handler.NewAuthHandler(authUC)
	propertyHandler := handler.NewPropertyHandler(propertyUC)
	bookingHandler := handler.NewBookingHandler(bookingUC)
	reviewHandler := handler.NewReviewHandler(db)
	hub := ws.NewHub()
	chatHandler := handler.NewChatHandler(chatUC, hub)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	router.GET("/ws", hub.Register)

	api := router.Group("/api/v1")
	api.Use(middleware.SimpleRateLimiter(120, time.Minute))

	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
		auth.POST("/logout", authHandler.Logout)
		auth.POST("/forgot-password", authHandler.ForgotPassword)
		auth.POST("/reset-password", authHandler.ResetPassword)
		auth.POST("/verify-otp", authHandler.VerifyOTP)
		auth.GET("/google", authHandler.GoogleLogin)
	}

	properties := api.Group("/properties")
	{
		properties.GET("", propertyHandler.FindAll)
		properties.GET("/:id", propertyHandler.FindByID)
		properties.POST("", middleware.RequireAuth(cfg), middleware.RequireRoles("host", "admin"), propertyHandler.Create)
		properties.PUT("/:id", middleware.RequireAuth(cfg), middleware.RequireRoles("host", "admin"), propertyHandler.Update)
		properties.DELETE("/:id", middleware.RequireAuth(cfg), middleware.RequireRoles("host", "admin"), propertyHandler.Delete)
	}

	bookings := api.Group("/bookings")
	bookings.Use(middleware.RequireAuth(cfg))
	{
		bookings.POST("", bookingHandler.Create)
		bookings.GET("", bookingHandler.FindMyBookings)
	}

	reviews := api.Group("/reviews")
	{
		reviews.GET("/:propertyId", reviewHandler.FindByProperty)
		reviews.POST("", middleware.RequireAuth(cfg), reviewHandler.Create)
	}

	chat := api.Group("/chat")
	chat.Use(middleware.RequireAuth(cfg))
	{
		chat.GET("", chatHandler.GetConversation)
		chat.POST("/send", chatHandler.Send)
	}
}

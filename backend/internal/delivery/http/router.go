package http

import (
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	"github.com/aku/mobile-airbnb/backend/internal/delivery/http/handler"
	"github.com/aku/mobile-airbnb/backend/internal/delivery/ws"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/storage"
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
	userUC usecase.UserUsecase,
	propertyUC usecase.PropertyUsecase,
	bookingUC usecase.BookingUsecase,
	chatUC usecase.ChatUsecase,
) {
	authHandler := handler.NewAuthHandler(authUC)
	userHandler := handler.NewUserHandler(userUC, db)
	propertyHandler := handler.NewPropertyHandler(propertyUC)
	bookingHandler := handler.NewBookingHandler(bookingUC, db)
	reviewHandler := handler.NewReviewHandler(db)
	paymentHandler := handler.NewPaymentHandler(db, cfg)
	fileHandler := handler.NewFileHandler(storage.NewImageUploader(cfg))
	hub := ws.NewHub()
	chatHandler := handler.NewChatHandler(chatUC, hub, db)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	router.Static("/uploads", "./uploads")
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

	users := api.Group("/users")
	users.Use(middleware.RequireAuth(cfg))
	{
		users.GET("/me", userHandler.Me)
		users.PUT("/me", userHandler.UpdateProfile)
		users.PUT("/me/password", userHandler.ChangePassword)
		users.GET("/me/settings", userHandler.GetSettings)
		users.PUT("/me/settings", userHandler.UpdateSettings)
		users.GET("/me/wishlist", userHandler.GetWishlist)
		users.POST("/me/wishlist/:propertyId", userHandler.AddWishlist)
		users.DELETE("/me/wishlist/:propertyId", userHandler.RemoveWishlist)
		users.GET("/me/notifications", userHandler.Notifications)
		users.PUT("/me/notifications/:notificationId/read", userHandler.MarkNotificationRead)
	}

	payments := api.Group("/payments")
	payments.Use(middleware.RequireAuth(cfg))
	{
		payments.POST("/checkout", paymentHandler.Checkout)
		payments.POST("/mock/pay", paymentHandler.MockPay)
		payments.GET("/history", paymentHandler.History)
		payments.GET("/invoice/:bookingId", paymentHandler.Invoice)
	}

	files := api.Group("/files")
	files.Use(middleware.RequireAuth(cfg))
	{
		files.POST("/upload/property-image", middleware.RequireRoles("host", "admin"), fileHandler.UploadPropertyImage)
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

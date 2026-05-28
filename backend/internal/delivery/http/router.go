package http

import (
	"context"
	"net/http"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	"github.com/aku/mobile-airbnb/backend/internal/delivery/http/handler"
	"github.com/aku/mobile-airbnb/backend/internal/delivery/ws"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/queue"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/storage"
	"github.com/aku/mobile-airbnb/backend/internal/middleware"
	"github.com/aku/mobile-airbnb/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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
	pub queue.Publisher,
) {
	router.Use(middleware.RequestContext(cfg.ServiceName))
	router.Use(middleware.PrometheusHTTPMetrics())

	// Inisialisasi handler HTTP per domain/module.
	authHandler := handler.NewAuthHandler(authUC)
	adminHandler := handler.NewAdminHandler(db, pub)
	userHandler := handler.NewUserHandler(userUC, db)
	propertyHandler := handler.NewPropertyHandler(propertyUC)
	bookingHandler := handler.NewBookingHandler(bookingUC, pub)
	reviewHandler := handler.NewReviewHandler(db)
	paymentHandler := handler.NewPaymentHandler(db, cfg, pub)
	fileHandler := handler.NewFileHandler(storage.NewImageUploader(cfg))
	hub := ws.NewHub()
	chatHandler := handler.NewChatHandler(chatUC, hub, db)

	// Endpoint health check untuk monitoring sederhana.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	router.GET("/ready", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unavailable", "error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unhealthy", "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	// Expose file upload lokal agar bisa diakses via URL.
	router.Static("/uploads", "./uploads")
	// WebSocket endpoint untuk realtime chat.
	router.GET("/ws", hub.Register)

	// Prefix versi API untuk menjaga kompatibilitas endpoint.
	api := router.Group("/api/v1")
	// Rate limit global sederhana per IP.
	api.Use(middleware.TrafficRateLimiter(cfg))

	auth := api.Group("/auth")
	{
		// Alur autentikasi user.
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
		// Discovery dan manajemen listing property.
		properties.GET("", propertyHandler.FindAll)
		properties.GET("/:id", propertyHandler.FindByID)
		properties.POST("", middleware.RequireAuth(cfg), middleware.RequireRoles("host", "admin", "superadmin"), propertyHandler.Create)
		properties.PUT("/:id", middleware.RequireAuth(cfg), middleware.RequireRoles("host", "admin", "superadmin"), propertyHandler.Update)
		properties.DELETE("/:id", middleware.RequireAuth(cfg), middleware.RequireRoles("host", "admin", "superadmin"), propertyHandler.Delete)
	}

	bookings := api.Group("/bookings")
	bookings.Use(middleware.RequireAuth(cfg))
	{
		// Booking wajib login.
		bookings.POST("", bookingHandler.Create)
		bookings.GET("", bookingHandler.FindMyBookings)
	}

	users := api.Group("/users")
	users.Use(middleware.RequireAuth(cfg))
	{
		// Endpoint profil, settings, wishlist, notifikasi user.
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
		// Checkout + riwayat transaksi.
		payments.POST("/checkout", paymentHandler.Checkout)
		payments.POST("/mock/pay", paymentHandler.MockPay)
		payments.GET("/history", paymentHandler.History)
		payments.GET("/invoice/:bookingId", paymentHandler.Invoice)
	}

	files := api.Group("/files")
	files.Use(middleware.RequireAuth(cfg))
	{
		// Upload image property (host/admin only).
		files.POST("/upload/property-image", middleware.RequireRoles("host", "admin", "superadmin"), fileHandler.UploadPropertyImage)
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

	admin := api.Group("/admin")
	admin.Use(middleware.RequireAuth(cfg), middleware.RequireRoles("admin", "superadmin"))
	{
		admin.GET("/queue-stats", adminHandler.QueueStats)
		admin.GET("/jobs", adminHandler.ListJobs)
		admin.GET("/jobs/:idempotencyKey", adminHandler.GetJob)
		admin.POST("/jobs/:idempotencyKey/retry", adminHandler.RetryJob)
	}
}

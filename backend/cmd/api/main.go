package main

import (
	"log"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	httpDelivery "github.com/aku/mobile-airbnb/backend/internal/delivery/http"
	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/database"
	"github.com/aku/mobile-airbnb/backend/internal/repository"
	"github.com/aku/mobile-airbnb/backend/internal/usecase"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Muat seluruh konfigurasi aplikasi dari environment variable.
	cfg := config.Load()

	// Inisialisasi koneksi PostgreSQL.
	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	// AutoMigrate menjaga skema DB sinkron dengan struct domain.
	if err := db.AutoMigrate(
		&domain.User{},
		&domain.UserSetting{},
		&domain.Property{},
		&domain.PropertyImage{},
		&domain.Amenity{},
		&domain.Booking{},
		&domain.Payment{},
		&domain.Review{},
		&domain.Message{},
		&domain.Notification{},
		&domain.Wishlist{},
	); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// Wiring repository -> usecase (dependency injection sederhana).
	userRepo := repository.NewUserRepository(db)
	propertyRepo := repository.NewPropertyRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	chatRepo := repository.NewChatRepository(db)

	// Inisialisasi business logic per modul.
	authUC := usecase.NewAuthUsecase(userRepo, cfg)
	userUC := usecase.NewUserUsecase(userRepo, db)
	propertyUC := usecase.NewPropertyUsecase(propertyRepo)
	bookingUC := usecase.NewBookingUsecase(bookingRepo, propertyRepo)
	chatUC := usecase.NewChatUsecase(chatRepo)

	router := gin.Default()
	// CORS wajib untuk komunikasi app mobile/web ke API.
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Daftarkan seluruh route API (auth, property, booking, chat, dll).
	httpDelivery.RegisterRoutes(router, db, cfg, authUC, userUC, propertyUC, bookingUC, chatUC)

	log.Printf("server running on %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	httpDelivery "github.com/aku/mobile-airbnb/backend/internal/delivery/http"
	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/database"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/idempotency"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/queue"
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
		&domain.BackgroundJob{},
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

	pub, err := queue.NewPublisher(cfg, db)
	if err != nil {
		log.Fatalf("failed to initialize queue publisher: %v", err)
	}
	defer pub.Close()

	guard := idempotency.NewGuard(cfg)
	defer guard.Close()

	workers, err := queue.NewWorkers(cfg, db, pub, guard)
	if err != nil {
		log.Fatalf("failed to initialize queue workers: %v", err)
	}
	defer workers.Close()

	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()
	if err := workers.Start(workerCtx); err != nil {
		log.Fatalf("failed to start queue workers: %v", err)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	// CORS wajib untuk komunikasi app mobile/web ke API.
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Daftarkan seluruh route API (auth, property, booking, chat, dll).
	httpDelivery.RegisterRoutes(router, db, cfg, authUC, userUC, propertyUC, bookingUC, chatUC, pub)

	addr := ":" + cfg.ServerPort
	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadTimeout:       time.Duration(cfg.HTTPReadTimeoutSec) * time.Second,
		WriteTimeout:      time.Duration(cfg.HTTPWriteTimeoutSec) * time.Second,
		IdleTimeout:       time.Duration(cfg.HTTPIdleTimeoutSec) * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("server running on %s", cfg.ServerPort)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server exited: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	workerCancel()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

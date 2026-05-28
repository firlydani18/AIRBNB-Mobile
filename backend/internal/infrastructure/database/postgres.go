package database

import (
	"github.com/aku/mobile-airbnb/backend/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewPostgres(cfg config.Config) (*gorm.DB, error) {
	// Inisialisasi GORM dengan Postgres driver.
	// Mode logger Warn menjaga log tetap ringkas saat development.
	return gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
}

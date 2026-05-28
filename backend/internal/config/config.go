package config

import (
	"os"
	"strings"
)

type Config struct {
	// Konfigurasi dasar API.
	ServerPort       string
	DatabaseURL      string
	JWTSecret        string
	JWTRefreshSecret string
	JWTIssuer        string
	CORSOrigins      []string
	AppBaseURL       string

	// Kredensial Midtrans (opsional, diisi manual).
	MidtransServerKey  string
	MidtransClientKey  string
	MidtransMerchantID string
	MidtransSnapURL    string

	// Kredensial Cloudinary (opsional, diisi manual).
	CloudinaryCloudName    string
	CloudinaryAPIKey       string
	CloudinaryAPISecret    string
	CloudinaryUploadPreset string

	// Kredensial Firebase (opsional, diisi manual).
	FirebaseProjectID string
	FirebaseApiKey    string
}

func Load() Config {
	// Seluruh nilai diberi fallback agar nyaman untuk development lokal.
	return Config{
		ServerPort:       getEnv("SERVER_PORT", "8080"),
		DatabaseURL:      getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/mobile_airbnb?sslmode=disable"),
		JWTSecret:        getEnv("JWT_SECRET", "dev-secret"),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", "dev-refresh-secret"),
		JWTIssuer:        getEnv("JWT_ISSUER", "mobile-airbnb"),
		CORSOrigins:      splitCSV(getEnv("CORS_ORIGINS", "*")),
		AppBaseURL:       getEnv("APP_BASE_URL", "http://localhost:8080"),

		MidtransServerKey:  getEnv("MIDTRANS_SERVER_KEY", ""),
		MidtransClientKey:  getEnv("MIDTRANS_CLIENT_KEY", ""),
		MidtransMerchantID: getEnv("MIDTRANS_MERCHANT_ID", ""),
		MidtransSnapURL:    getEnv("MIDTRANS_SNAP_URL", "https://app.sandbox.midtrans.com/snap/v2/vtweb"),

		CloudinaryCloudName:    getEnv("CLOUDINARY_CLOUD_NAME", ""),
		CloudinaryAPIKey:       getEnv("CLOUDINARY_API_KEY", ""),
		CloudinaryAPISecret:    getEnv("CLOUDINARY_API_SECRET", ""),
		CloudinaryUploadPreset: getEnv("CLOUDINARY_UPLOAD_PRESET", ""),

		FirebaseProjectID: getEnv("FIREBASE_PROJECT_ID", ""),
		FirebaseApiKey:    getEnv("FIREBASE_API_KEY", ""),
	}
}

func getEnv(key, fallback string) string {
	// Mengambil environment variable dengan fallback default.
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	return val
}

func splitCSV(value string) []string {
	// Parsing string CSV menjadi []string dan membuang elemen kosong.
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return []string{"*"}
	}
	return out
}

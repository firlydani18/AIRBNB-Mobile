package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
)

type ImageUploader interface {
	// Upload menerima nama file + stream file, lalu mengembalikan URL final.
	Upload(filename string, file io.Reader) (string, error)
}

type uploader struct {
	cfg config.Config
}

func NewImageUploader(cfg config.Config) ImageUploader {
	return &uploader{cfg: cfg}
}

func (u *uploader) Upload(filename string, file io.Reader) (string, error) {
	// Jika Cloudinary tersedia, gunakan Cloudinary.
	// Jika belum, fallback ke local storage agar flow tetap berjalan.
	if u.canUseCloudinary() {
		return u.uploadCloudinary(filename, file)
	}
	return u.uploadLocal(filename, file)
}

func (u *uploader) canUseCloudinary() bool {
	return strings.TrimSpace(u.cfg.CloudinaryCloudName) != "" && strings.TrimSpace(u.cfg.CloudinaryUploadPreset) != ""
}

func (u *uploader) uploadCloudinary(filename string, file io.Reader) (string, error) {
	// Bangun multipart form-data sesuai API Cloudinary.
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	if err := writer.WriteField("upload_preset", u.cfg.CloudinaryUploadPreset); err != nil {
		return "", err
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(part, file); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	url := fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/image/upload", u.cfg.CloudinaryCloudName)
	req, err := http.NewRequest(http.MethodPost, url, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		// Forward detail error agar mudah debug konfigurasi.
		raw, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("cloudinary upload failed: %s", string(raw))
	}

	var parsed struct {
		SecureURL string `json:"secure_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if strings.TrimSpace(parsed.SecureURL) == "" {
		return "", errors.New("cloudinary response missing secure_url")
	}
	return parsed.SecureURL, nil
}

func (u *uploader) uploadLocal(filename string, file io.Reader) (string, error) {
	// Pastikan direktori uploads ada sebelum menulis file.
	if err := os.MkdirAll("uploads", 0o755); err != nil {
		return "", err
	}

	ext := filepath.Ext(filename)
	if ext == "" {
		ext = ".jpg"
	}
	name := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	fullPath := filepath.Join("uploads", name)

	dst, err := os.Create(fullPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}
	// URL hasil upload lokal menggunakan APP_BASE_URL.
	return strings.TrimSuffix(u.cfg.AppBaseURL, "/") + "/uploads/" + name, nil
}

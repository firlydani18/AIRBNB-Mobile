package handler

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/aku/mobile-airbnb/backend/internal/helper"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/storage"
	"github.com/gin-gonic/gin"
)

type FileHandler struct {
	uploader storage.ImageUploader
}

func NewFileHandler(uploader storage.ImageUploader) *FileHandler {
	return &FileHandler{uploader: uploader}
}

func (h *FileHandler) UploadPropertyImage(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "file is required")
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	defer file.Close()

	filename := sanitizeFilename(fileHeader.Filename)
	url, err := h.uploader.Upload(filename, file)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	helper.Success(c, http.StatusCreated, gin.H{
		"file_name": filename,
		"url":       url,
	})
}

func sanitizeFilename(input string) string {
	base := filepath.Base(strings.TrimSpace(input))
	if base == "" || base == "." || base == "/" || base == "\\" {
		return "image.jpg"
	}
	return base
}

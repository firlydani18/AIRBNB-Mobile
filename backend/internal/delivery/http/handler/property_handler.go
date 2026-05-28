package handler

import (
	"net/http"
	"strconv"

	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/helper"
	"github.com/aku/mobile-airbnb/backend/internal/repository"
	"github.com/aku/mobile-airbnb/backend/internal/usecase"
	"github.com/gin-gonic/gin"
)

type PropertyHandler struct {
	uc usecase.PropertyUsecase
}

// NewPropertyHandler membuat handler property.
func NewPropertyHandler(uc usecase.PropertyUsecase) *PropertyHandler {
	return &PropertyHandler{uc: uc}
}

type createPropertyRequest struct {
	Title         string   `json:"title" binding:"required,min=3"`
	Description   string   `json:"description" binding:"required,min=10"`
	Location      string   `json:"location" binding:"required"`
	Category      string   `json:"category" binding:"required"`
	PricePerNight float64  `json:"price_per_night" binding:"required,gt=0"`
	MaxGuest      int      `json:"max_guest" binding:"required,gte=1"`
	BedroomCount  int      `json:"bedroom_count" binding:"required,gte=0"`
	BathroomCount int      `json:"bathroom_count" binding:"required,gte=0"`
	HouseRules    string   `json:"house_rules"`
	ImageURLs     []string `json:"image_urls"`
}

// Create membuat listing property baru milik host/admin.
func (h *PropertyHandler) Create(c *gin.Context) {
	var req createPropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	hostID, ok := getUserID(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	property := &domain.Property{
		HostID:        hostID,
		Title:         req.Title,
		Description:   req.Description,
		Location:      req.Location,
		Category:      req.Category,
		PricePerNight: req.PricePerNight,
		MaxGuest:      req.MaxGuest,
		BedroomCount:  req.BedroomCount,
		BathroomCount: req.BathroomCount,
		HouseRules:    req.HouseRules,
		Status:        "published",
	}
	// Simpan URL image yang sudah diunggah sebagai galeri property.
	for i, imageURL := range req.ImageURLs {
		property.Images = append(property.Images, domain.PropertyImage{
			ImageURL:  imageURL,
			SortOrder: i,
		})
	}
	if err := h.uc.Create(property); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	helper.Success(c, http.StatusCreated, property)
}

// FindAll mengambil listing property dengan filter dan pagination.
func (h *PropertyHandler) FindAll(c *gin.Context) {
	minPrice, _ := strconv.ParseFloat(c.Query("min_price"), 64)
	maxPrice, _ := strconv.ParseFloat(c.Query("max_price"), 64)
	guest, _ := strconv.Atoi(c.DefaultQuery("guest", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	filter := repository.PropertyFilter{
		Location: c.Query("location"),
		Category: c.Query("category"),
		MinPrice: minPrice,
		MaxPrice: maxPrice,
		Guest:    guest,
		SortBy:   c.Query("sort_by"),
		Limit:    limit,
		Offset:   offset,
	}
	items, err := h.uc.FindAll(filter)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, items)
}

// FindByID mengambil detail property tertentu.
func (h *PropertyHandler) FindByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	item, err := h.uc.FindByID(uint(id))
	if err != nil {
		helper.Error(c, http.StatusNotFound, "property not found")
		return
	}
	helper.Success(c, http.StatusOK, item)
}

// Update mengubah data property termasuk daftar image bila dikirim.
func (h *PropertyHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	existing, err := h.uc.FindByID(uint(id))
	if err != nil {
		helper.Error(c, http.StatusNotFound, "property not found")
		return
	}

	var req createPropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	existing.Title = req.Title
	existing.Description = req.Description
	existing.Location = req.Location
	existing.Category = req.Category
	existing.PricePerNight = req.PricePerNight
	existing.MaxGuest = req.MaxGuest
	existing.BedroomCount = req.BedroomCount
	existing.BathroomCount = req.BathroomCount
	existing.HouseRules = req.HouseRules
	if len(req.ImageURLs) > 0 {
		existing.Images = make([]domain.PropertyImage, 0, len(req.ImageURLs))
		for i, imageURL := range req.ImageURLs {
			existing.Images = append(existing.Images, domain.PropertyImage{
				PropertyID: existing.ID,
				ImageURL:   imageURL,
				SortOrder:  i,
			})
		}
	}

	if err := h.uc.Update(existing); err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, existing)
}

// Delete melakukan soft-delete property.
func (h *PropertyHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.uc.DeleteByID(uint(id)); err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, gin.H{"message": "property deleted"})
}

// getUserID membaca user_id dari context JWT middleware.
func getUserID(c *gin.Context) (uint, bool) {
	raw, ok := c.Get("user_id")
	if !ok {
		return 0, false
	}
	userID, ok := raw.(uint)
	return userID, ok
}

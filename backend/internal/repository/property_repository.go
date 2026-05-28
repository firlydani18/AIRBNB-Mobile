package repository

import (
	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"gorm.io/gorm"
)

type PropertyFilter struct {
	Location string
	Category string
	MinPrice float64
	MaxPrice float64
	Limit    int
	Offset   int
}

type PropertyRepository interface {
	Create(property *domain.Property) error
	Update(property *domain.Property) error
	DeleteByID(id uint) error
	FindByID(id uint) (*domain.Property, error)
	FindAll(filter PropertyFilter) ([]domain.Property, error)
}

type propertyRepository struct {
	db *gorm.DB
}

func NewPropertyRepository(db *gorm.DB) PropertyRepository {
	return &propertyRepository{db: db}
}

func (r *propertyRepository) Create(property *domain.Property) error {
	return r.db.Create(property).Error
}

func (r *propertyRepository) Update(property *domain.Property) error {
	return r.db.Save(property).Error
}

func (r *propertyRepository) DeleteByID(id uint) error {
	return r.db.Model(&domain.Property{}).Where("id = ?", id).Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *propertyRepository) FindByID(id uint) (*domain.Property, error) {
	var p domain.Property
	err := r.db.
		Preload("Images").
		Preload("Amenities").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *propertyRepository) FindAll(filter PropertyFilter) ([]domain.Property, error) {
	var properties []domain.Property
	q := r.db.
		Model(&domain.Property{}).
		Where("deleted_at IS NULL")

	if filter.Location != "" {
		q = q.Where("location ILIKE ?", "%"+filter.Location+"%")
	}
	if filter.Category != "" {
		q = q.Where("category = ?", filter.Category)
	}
	if filter.MinPrice > 0 {
		q = q.Where("price_per_night >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		q = q.Where("price_per_night <= ?", filter.MaxPrice)
	}
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	if err := q.
		Preload("Images").
		Order("created_at DESC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&properties).Error; err != nil {
		return nil, err
	}
	return properties, nil
}

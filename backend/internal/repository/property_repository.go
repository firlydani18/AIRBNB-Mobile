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
	Guest    int
	SortBy   string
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

// NewPropertyRepository membuat implementasi repository property.
func NewPropertyRepository(db *gorm.DB) PropertyRepository {
	return &propertyRepository{db: db}
}

// Create menyimpan property baru beserta relasi yang disertakan.
func (r *propertyRepository) Create(property *domain.Property) error {
	return r.db.Create(property).Error
}

// Update mengubah data property dan mengganti daftar image bila tersedia.
func (r *propertyRepository) Update(property *domain.Property) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(property).Error; err != nil {
			return err
		}
		if len(property.Images) > 0 {
			if err := tx.Where("property_id = ?", property.ID).Delete(&domain.PropertyImage{}).Error; err != nil {
				return err
			}
			for idx := range property.Images {
				property.Images[idx].PropertyID = property.ID
			}
			if err := tx.Create(&property.Images).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteByID melakukan soft-delete dengan mengisi deleted_at.
func (r *propertyRepository) DeleteByID(id uint) error {
	return r.db.Model(&domain.Property{}).Where("id = ?", id).Update("deleted_at", gorm.Expr("NOW()")).Error
}

// FindByID mengambil detail property lengkap dengan image dan amenity.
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

// FindAll mengambil listing property dengan filter/sort/pagination.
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
	if filter.Guest > 0 {
		q = q.Where("max_guest >= ?", filter.Guest)
	}
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	sortExpr := "created_at DESC"
	switch filter.SortBy {
	case "cheapest":
		sortExpr = "price_per_night ASC"
	case "highest_rating":
		sortExpr = "average_rating DESC"
	case "most_popular":
		sortExpr = "review_count DESC"
	}

	if err := q.
		Preload("Images").
		Order(sortExpr).
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&properties).Error; err != nil {
		return nil, err
	}
	return properties, nil
}

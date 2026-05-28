package usecase

import (
	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/repository"
)

type PropertyUsecase interface {
	Create(property *domain.Property) error
	Update(property *domain.Property) error
	DeleteByID(id uint) error
	FindByID(id uint) (*domain.Property, error)
	FindAll(filter repository.PropertyFilter) ([]domain.Property, error)
}

type propertyUsecase struct {
	repo repository.PropertyRepository
}

// NewPropertyUsecase membuat usecase property.
func NewPropertyUsecase(repo repository.PropertyRepository) PropertyUsecase {
	return &propertyUsecase{repo: repo}
}

// Create meneruskan proses create property ke repository.
func (u *propertyUsecase) Create(property *domain.Property) error {
	return u.repo.Create(property)
}

// Update meneruskan proses update property ke repository.
func (u *propertyUsecase) Update(property *domain.Property) error {
	return u.repo.Update(property)
}

// DeleteByID meneruskan proses soft-delete property ke repository.
func (u *propertyUsecase) DeleteByID(id uint) error {
	return u.repo.DeleteByID(id)
}

// FindByID mengambil detail property berdasarkan id.
func (u *propertyUsecase) FindByID(id uint) (*domain.Property, error) {
	return u.repo.FindByID(id)
}

// FindAll mengambil listing property berdasarkan filter.
func (u *propertyUsecase) FindAll(filter repository.PropertyFilter) ([]domain.Property, error) {
	return u.repo.FindAll(filter)
}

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

func NewPropertyUsecase(repo repository.PropertyRepository) PropertyUsecase {
	return &propertyUsecase{repo: repo}
}

func (u *propertyUsecase) Create(property *domain.Property) error {
	return u.repo.Create(property)
}

func (u *propertyUsecase) Update(property *domain.Property) error {
	return u.repo.Update(property)
}

func (u *propertyUsecase) DeleteByID(id uint) error {
	return u.repo.DeleteByID(id)
}

func (u *propertyUsecase) FindByID(id uint) (*domain.Property, error) {
	return u.repo.FindByID(id)
}

func (u *propertyUsecase) FindAll(filter repository.PropertyFilter) ([]domain.Property, error) {
	return u.repo.FindAll(filter)
}

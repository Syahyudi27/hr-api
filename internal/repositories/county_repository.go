package repositories

import (
	"context"

	"github.com/hr-api/internal/models"
	"gorm.io/gorm"
)

type CountryRepository interface {
	FindAll(ctx context.Context) ([]models.Country, error)
	FindByID(ctx context.Context, id string) (*models.Country, error)
	Create(ctx context.Context, country *models.Country) error
	Update(ctx context.Context, country *models.Country) error
	Delete(ctx context.Context, id string) error
}

type countryRepository struct {
	DB *gorm.DB
}

// Create implements [CountryRepository].
func (c *countryRepository) Create(ctx context.Context, country *models.Country) error {
	return c.DB.WithContext(ctx).Create(country).Error
}

// Delete implements [CountryRepository].
func (c *countryRepository) Delete(ctx context.Context, id string) error {
	var country models.Country
	return c.DB.WithContext(ctx).Delete(country, id).Error
}

// FindAll implements [CountryRepository].
func (c *countryRepository) FindAll(ctx context.Context) ([]models.Country, error) {
	var country []models.Country
	err := c.DB.WithContext(ctx).Preload("Region").Find(&country).Error
	return country, err
}

// FindByID implements [CountryRepository].
func (c *countryRepository) FindByID(ctx context.Context, id string) (*models.Country, error) {
	var country models.Country
	err := c.DB.WithContext(ctx).Preload("Region").Where("country_id = ?", id).First(&country).Error
	if err != nil{
		return nil, err
	}
	return &country, err
}

// Update implements [CountryRepository].
func (c *countryRepository) Update(ctx context.Context, country *models.Country) error {
	return c.DB.WithContext(ctx).Save(country).Error
}

func NewCountryRepository(DB *gorm.DB) CountryRepository {
	return &countryRepository{
		DB: DB,
	}
}

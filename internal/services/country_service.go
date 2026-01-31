package services

import (
	"context"
	"errors"

	"github.com/hr-api/internal/models"
	"github.com/hr-api/internal/repositories"
)

type CountryService interface {
	GetAllCountry(ctx context.Context) ([]models.Country, error)
	GetCountryByID(ctx context.Context, id string) (*models.Country, error)
	CreateCountry(ctx context.Context, country *models.Country) error
	UpdateCountry(ctx context.Context, country *models.Country) error
	DeleteCountry(ctx context.Context, id string) error
}

type countryService struct {
	countryRepo repositories.CountryRepository
}

// CreateCountry implements [CountryService].
func (c *countryService) CreateCountry(ctx context.Context, country *models.Country) error {
	if country.CountryName == ""{
		return errors.New("country name cannot be empty")
	}

	if len(country.CountryName) > 40 {
		return errors.New("region name cannot exceed 40 charactest")
	}
	return c.countryRepo.Create(ctx, country)
}

// DeleteCountry implements [CountryService].
func (c *countryService) DeleteCountry(ctx context.Context, id string) error {
	if id == ""{
		return  errors.New("region id cannot be emppty")
	}
	return c.countryRepo.Delete(ctx, id)
}

// GetAllCountry implements [CountryService].
func (c *countryService) GetAllCountry(ctx context.Context) ([]models.Country, error) {
	return c.countryRepo.FindAll(ctx)
}

// GetCountryByID implements [CountryService].
func (c *countryService) GetCountryByID(ctx context.Context, id string) (*models.Country, error) {
	if id == ""{
		return  nil,errors.New("region id cannot be emppty")
	}
	return c.countryRepo.FindByID(ctx, id)
}

// UpdateCountry implements [CountryService].
func (c *countryService) UpdateCountry(ctx context.Context, country *models.Country) error {
	if len(country.CountryID) == 0{
		return  errors.New("country id cannot be emptry")
	}
	if country.CountryName == ""{
		return errors.New("country name cannot be emptry")
	}
	if len(country.CountryName) > 40 {
		return errors.New("cannot name cannot exceed 40 characters")
	}
	return c.countryRepo.Update(ctx, country)
}

func NewCountryService(countryRepo repositories.CountryRepository) CountryService {
	return &countryService{
		countryRepo: countryRepo,
	}
}

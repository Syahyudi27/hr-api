package services

import (
	"context"
	"errors"

	"github.com/hr-api/internal/models"
	"github.com/hr-api/internal/repositories"
)

type RegionService interface {
	GetAllRegions(ctx context.Context) ([]models.Region, error)
	GetRegionByID(ctx context.Context, id uint) (*models.Region, error)
	GetAllRegionsWithCountry(ctx context.Context) ([]models.Region, error)
	CreateRegion(ctx context.Context, region *models.Region) error
	UpdateRegion(ctx context.Context, region *models.Region) error
	DeleteRegion(ctx context.Context, id uint) error
}

type regionService struct {
	regionRepo repositories.RegionRepository
}

// GetAllWithCountry implements [RegionService].
func (s *regionService) GetAllRegionsWithCountry(ctx context.Context) ([]models.Region, error) {
	return s.regionRepo.FindAllWithCountry(ctx)
}

// CreateRegion implements [RegionService].
func (s *regionService) CreateRegion(ctx context.Context, region *models.Region) error {
	if region.RegionName == "" {
		return errors.New("region name cannot be empty")
	}
	if len(region.RegionName) > 25 {
		return errors.New("region name cannot exceed 25 characters")
	}
	return s.regionRepo.Create(ctx, region)
}

// DeleteRegion implements [RegionService].
func (s *regionService) DeleteRegion(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("region id cannot be empty")
	}
	return s.regionRepo.Delete(ctx, id)
}

// GetAllRegions implements [RegionService].
func (s *regionService) GetAllRegions(ctx context.Context) ([]models.Region, error) {
	return s.regionRepo.FindAll(ctx)
}

// GetRegionByID implements [RegionService].
func (s *regionService) GetRegionByID(ctx context.Context, id uint) (*models.Region, error) {
	if id == 0 {
		return nil, errors.New("region ID cannot be empty")
	}
	return s.regionRepo.FindByID(ctx, id)
}

// UpdateRegion implements [RegionService].
func (s *regionService) UpdateRegion(ctx context.Context, region *models.Region) error {
	if region.RegionID == 0 {
		return errors.New("region id cannot be empty")
	}
	if region.RegionName == "" {
		return errors.New("region name cannot be empty")
	}
	if len(region.RegionName) > 25 {
		return errors.New("region name cannot exceed 25 characters")
	}
	return s.regionRepo.Update(ctx, region)
}

func NewRegionService(regionRepo repositories.RegionRepository) RegionService {
	return &regionService{
		regionRepo: regionRepo,
	}
}

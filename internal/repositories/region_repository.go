package repositories

import (
	"context"

	"github.com/hr-api/internal/models"
	"gorm.io/gorm"
)

type RegionRepository interface {
	FindAll(ctx context.Context) ([]models.Region, error)
	FindByID(ctx context.Context, id uint) (*models.Region, error)
	FindAllWithCountry(ctx context.Context) ([]models.Region, error)
	Create(ctx context.Context, region *models.Region) error
	Update(ctx context.Context, region *models.Region) error
	Delete(ctx context.Context, id uint) error
}

type regionReposiotry struct {
	dB *gorm.DB
}

// FindAllWithCountry implements [RegionRepository].
func (r *regionReposiotry) FindAllWithCountry(ctx context.Context) ([]models.Region, error) {
	var regions []models.Region
	err := r.dB.WithContext(ctx).Preload("countries").Find(&regions).Error
	return regions, err
}

// Create implements [RegionRepository].
func (r *regionReposiotry) Create(ctx context.Context, region *models.Region) error {
	return r.dB.WithContext(ctx).Create(region).Error
}

// Delete implements [RegionRepository].
func (r *regionReposiotry) Delete(ctx context.Context, id uint) error {
	var region models.Region
	return r.dB.WithContext(ctx).Delete(&region, id).Error
}

// FindAll implements [RegionRepository].
func (r *regionReposiotry) FindAll(ctx context.Context) ([]models.Region, error) {
	var regions []models.Region
	err := r.dB.WithContext(ctx).Find(&regions).Error
	return regions, err
}

// FindByID implements [RegionRepository].
func (r *regionReposiotry) FindByID(ctx context.Context, id uint) (*models.Region, error) {
	var region models.Region
	err := r.dB.WithContext(ctx).Find(&region, id).Error
	if err != nil {
		return nil, err
	}
	return &region, nil
}

// Update implements [RegionRepository].
func (r *regionReposiotry) Update(ctx context.Context, region *models.Region) error {
	return r.dB.WithContext(ctx).Save(region).Error
}

func NewRegionRepository(dB *gorm.DB) RegionRepository {
	return &regionReposiotry{
		dB: dB,
	}
}

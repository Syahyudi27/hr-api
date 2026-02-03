package repositories

import (
	"context"

	"github.com/hr-api/internal/domain/model"
	"gorm.io/gorm"
)

type EmployeeRepository interface {
	FindAll(ctx context.Context) ([]model.Employee, error)
	FindByID(ctx context.Context, id uint) (*model.Employee, error)
	Create(ctx context.Context, employee *model.Employee) error
	Update(ctx context.Context, employee *model.Employee) error
	Delete(ctx context.Context, id uint) error
	SearchLastName(ctx context.Context, lastName string) (*model.Employee, error)
}

type employeeRepository struct {
	db *gorm.DB
}

// Create implements [EmployeeRepository].
func (e *employeeRepository) Create(ctx context.Context, employee *model.Employee) error {
	return e.db.WithContext(ctx).Create(employee).Error
}

// Delete implements [EmployeeRepository].
func (e *employeeRepository) Delete(ctx context.Context, id uint) error {
	var employee model.Employee
	return e.db.WithContext(ctx).Delete(&employee, id).Error
}

// FindAll implements [EmployeeRepository].
func (e *employeeRepository) FindAll(ctx context.Context) ([]model.Employee, error) {
	var employees []model.Employee
	if err := e.db.WithContext(ctx).Find(&employees).Error; err != nil {
		return nil, err
	}
	return employees, nil
}

// FindByID implements [EmployeeRepository].
func (e *employeeRepository) FindByID(ctx context.Context, id uint) (*model.Employee, error) {
	var employee model.Employee
	if err := e.db.WithContext(ctx).Find(&employee, id).Error; err != nil {
		return nil, err
	}
	return &employee, nil
}

func (e *employeeRepository) SearchLastName(ctx context.Context, lastName string) (*model.Employee, error) {
	var employee model.Employee
	err := e.db.WithContext(ctx).Where("last_name ILIKE ?", "%"+lastName+"%").First(&employee).Error
	if err != nil {
		return nil, err
	}
	return &employee, nil
}

// Update implements [EmployeeRepository].
func (e *employeeRepository) Update(ctx context.Context, employee *model.Employee) error {
	return e.db.WithContext(ctx).Save(employee).Error
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepository{
		db: db,
	}
}

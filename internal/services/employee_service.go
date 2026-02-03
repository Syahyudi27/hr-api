package services

import (
	"context"
	"errors"

	"github.com/hr-api/internal/domain/model"
	"github.com/hr-api/internal/repositories"
)

type EmployeeService interface {
	GetAllEmployees(ctx context.Context) ([]model.Employee, error)
	GetEmployeeByID(ctx context.Context, id uint) (*model.Employee, error)
	CreateEmployee(ctx context.Context, Employee *model.Employee) error
	UpdateEmployee(ctx context.Context, Employee *model.Employee) error
	DeleteEmployee(ctx context.Context, id uint) error
	SearchLastName(ctx context.Context, lastName string) (*model.Employee, error)
}

type employeeService struct {
	EmployeeRepository repositories.EmployeeRepository
}

// SearchLastName implements [EmployeeService].
func (e *employeeService) SearchLastName(ctx context.Context, lastName string) (*model.Employee, error) {
    if lastName == "" {
        return nil, errors.New("last name cannot be empty")
    }
    // Hapus panic("unimplemented") dan ganti dengan ini:
    return e.EmployeeRepository.SearchLastName(ctx, lastName)
}

// CreateEmployee implements [EmployeeService].
func (e *employeeService) CreateEmployee(ctx context.Context, Employee *model.Employee) error {
	if Employee.LastName == "" {
		return errors.New("last name cannot be empty")
	}
	if len(Employee.LastName) > 25 {
		return errors.New("employee name cannot exceed 25 characters")
	}
	if Employee.Email == "" {
		return errors.New("email cannot be empty")
	}
	return e.EmployeeRepository.Create(ctx, Employee)
}

func (e *employeeService) SearchFirstNameAndLastName(ctx context.Context, lastName string) (*model.Employee, error) {
	if lastName == "" {
		return nil, errors.New("last name cannot be empty")
	}

	employee, err := e.EmployeeRepository.SearchLastName(ctx, lastName)
	if err != nil {
		return nil, err
	}

	return employee, nil
}

// DeleteEmployee implements [EmployeeService].
func (e *employeeService) DeleteEmployee(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("employee id cannot be empty")
	}
	return e.EmployeeRepository.Delete(ctx, id)
}

// GetAllEmployees implements [EmployeeService].
func (e *employeeService) GetAllEmployees(ctx context.Context) ([]model.Employee, error) {
	return e.EmployeeRepository.FindAll(ctx)
}

// GetEmployeeByID implements [EmployeeService].
func (e *employeeService) GetEmployeeByID(ctx context.Context, id uint) (*model.Employee, error) {
	return e.EmployeeRepository.FindByID(ctx, id)
}

// UpdateEmployee implements [EmployeeService].
func (e *employeeService) UpdateEmployee(ctx context.Context, Employee *model.Employee) error {
	if Employee.LastName == "" {
		return errors.New("last name cannot be empty")
	}
	if len(Employee.LastName) > 25 {
		return errors.New("last name cannot exceed 25 characters")
	}
	if Employee.Email == "" {
		return errors.New("email cannot be empty")
	}
	return e.EmployeeRepository.Update(ctx, Employee)
}

func NewEmployeeService(EmployeeRepository repositories.EmployeeRepository) EmployeeService {
	return &employeeService{
		EmployeeRepository: EmployeeRepository,
	}
}

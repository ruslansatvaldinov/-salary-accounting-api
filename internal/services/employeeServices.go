package services

import (
	"context"
	"errors"
	"finalProject/internal/models"
	"finalProject/internal/repository"
	"strings"
)

type EmployeeService interface {
	GetAllEmployees(ctx context.Context, page, limit int, search string, departmentID int) (models.PaginatedResponse, error)
	GetEmployee(ctx context.Context, id int) (models.Employee, error)
	CreateEmployee(ctx context.Context, emp models.Employee) (models.Employee, error)
	UpdateEmployeePUT(ctx context.Context, id int, emp models.Employee) (models.Employee, error)
	UpdateEmployee(ctx context.Context, id int, data map[string]interface{}) (models.Employee, error)
	DeleteEmployee(ctx context.Context, id int) error
}

type employeeService struct {
	repo           repository.EmployeeRepository
	departmentRepo repository.DepartmentRepository
}

func NewEmployeeService(repo repository.EmployeeRepository, departmentRepo repository.DepartmentRepository) EmployeeService {
	return &employeeService{repo: repo, departmentRepo: departmentRepo}
}

func (s *employeeService) GetAllEmployees(ctx context.Context, page, limit int, search string, departmentID int) (models.PaginatedResponse, error) {
	pagination := NewPagination(page, limit, 0)
	items, total, err := s.repo.GetAll(ctx, pagination.Limit, pagination.Offset, search, departmentID)
	if err != nil {
		return models.PaginatedResponse{}, err
	}
	pagination = NewPagination(page, limit, total)
	return models.PaginatedResponse{Items: items, Pagination: pagination}, nil
}

func (s *employeeService) GetEmployee(ctx context.Context, id int) (models.Employee, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *employeeService) CreateEmployee(ctx context.Context, emp models.Employee) (models.Employee, error) {
	if err := s.validateEmployee(ctx, emp); err != nil {
		return models.Employee{}, err
	}
	return s.repo.Create(ctx, emp)
}

func (s *employeeService) UpdateEmployeePUT(ctx context.Context, id int, emp models.Employee) (models.Employee, error) {
	if err := s.validateEmployee(ctx, emp); err != nil {
		return models.Employee{}, err
	}
	return s.repo.Update(ctx, id, emp)
}

func (s *employeeService) UpdateEmployee(ctx context.Context, id int, data map[string]interface{}) (models.Employee, error) {
	emp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.Employee{}, err
	}
	if name, ok := data["name"].(string); ok {
		emp.Name = name
	}
	if depID, ok := data["department_id"].(float64); ok {
		emp.DepartmentID = int(depID)
	}
	if salary, ok := data["salary"].(float64); ok {
		emp.Salary = salary
	}
	if err := s.validateEmployee(ctx, emp); err != nil {
		return models.Employee{}, err
	}
	return s.repo.Update(ctx, id, emp)
}

func (s *employeeService) DeleteEmployee(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *employeeService) validateEmployee(ctx context.Context, emp models.Employee) error {
	emp.Name = strings.TrimSpace(emp.Name)
	if emp.Name == "" {
		return errors.New("name is required")
	}
	if emp.DepartmentID <= 0 {
		return errors.New("department_id is required")
	}
	if emp.Salary <= 0 {
		return errors.New("salary must be > 0")
	}
	ok, err := s.departmentRepo.Exists(ctx, emp.DepartmentID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("department not found")
	}
	return nil
}

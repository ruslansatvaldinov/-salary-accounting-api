package services

import (
	"context"
	"errors"
	"finalProject/internal/models"
	"finalProject/internal/repository"
	"strings"
)

type DepartmentService interface {
	GetAllDepartments(ctx context.Context, page, limit int, search string) (models.PaginatedResponse, error)
	GetDepartment(ctx context.Context, id int) (models.Department, error)
	CreateDepartment(ctx context.Context, dep models.Department) (models.Department, error)
	UpdateDepartmentPUT(ctx context.Context, id int, dep models.Department) (models.Department, error)
	UpdateDepartment(ctx context.Context, id int, data map[string]interface{}) (models.Department, error)
	DeleteDepartment(ctx context.Context, id int) error
}

type departmentService struct {
	repo repository.DepartmentRepository
}

func NewDepartmentService(repo repository.DepartmentRepository) DepartmentService {
	return &departmentService{repo: repo}
}

func (s *departmentService) GetAllDepartments(ctx context.Context, page, limit int, search string) (models.PaginatedResponse, error) {
	pagination := NewPagination(page, limit, 0)
	items, total, err := s.repo.GetAll(ctx, pagination.Limit, pagination.Offset, search)
	if err != nil {
		return models.PaginatedResponse{}, err
	}
	pagination = NewPagination(page, limit, total)
	return models.PaginatedResponse{Items: items, Pagination: pagination}, nil
}

func (s *departmentService) GetDepartment(ctx context.Context, id int) (models.Department, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *departmentService) CreateDepartment(ctx context.Context, dep models.Department) (models.Department, error) {
	dep, err := validateDepartment(dep)
	if err != nil {
		return models.Department{}, err
	}
	return s.repo.Create(ctx, dep)
}

func (s *departmentService) UpdateDepartmentPUT(ctx context.Context, id int, dep models.Department) (models.Department, error) {
	dep, err := validateDepartment(dep)
	if err != nil {
		return models.Department{}, err
	}
	return s.repo.Update(ctx, id, dep)
}

func (s *departmentService) UpdateDepartment(ctx context.Context, id int, data map[string]interface{}) (models.Department, error) {
	dep, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.Department{}, err
	}
	if name, ok := data["name"].(string); ok {
		dep.Name = name
	}
	if floor, ok := data["floor"].(float64); ok {
		dep.Floor = int(floor)
	}
	dep, err = validateDepartment(dep)
	if err != nil {
		return models.Department{}, err
	}
	return s.repo.Update(ctx, id, dep)
}

func (s *departmentService) DeleteDepartment(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func validateDepartment(dep models.Department) (models.Department, error) {
	dep.Name = strings.TrimSpace(dep.Name)
	if dep.Name == "" {
		return models.Department{}, errors.New("name is required")
	}
	if dep.Floor < 0 {
		return models.Department{}, errors.New("floor must be >= 0")
	}
	return dep, nil
}



package services

import (
	"context"
	"errors"
	"finalProject/internal/models"
	"finalProject/internal/repository"
	"strings"
)

type AccrualService interface {
	GetAllAccruals(ctx context.Context, page, limit int, accrualType string) (models.PaginatedResponse, error)
	GetAccrual(ctx context.Context, id int) (models.Accrual, error)
	GetAccrualsByEmployee(ctx context.Context, employeeID int) ([]models.Accrual, error)
	CreateAccrual(ctx context.Context, accrual models.Accrual) (models.Accrual, error)
	UpdateAccrualPUT(ctx context.Context, id int, accrual models.Accrual) (models.Accrual, error)
	UpdateAccrual(ctx context.Context, id int, data map[string]interface{}) (models.Accrual, error)
	DeleteAccrual(ctx context.Context, id int) error
}

type accrualService struct {
	repo         repository.AccrualRepository
	employeeRepo repository.EmployeeRepository
}

func NewAccrualService(repo repository.AccrualRepository, employeeRepo repository.EmployeeRepository) AccrualService {
	return &accrualService{repo: repo, employeeRepo: employeeRepo}
}

func (s *accrualService) GetAllAccruals(ctx context.Context, page, limit int, accrualType string) (models.PaginatedResponse, error) {
	pagination := NewPagination(page, limit, 0)
	items, total, err := s.repo.GetAll(ctx, pagination.Limit, pagination.Offset, accrualType)
	if err != nil {
		return models.PaginatedResponse{}, err
	}
	pagination = NewPagination(page, limit, total)
	return models.PaginatedResponse{Items: items, Pagination: pagination}, nil
}

func (s *accrualService) GetAccrual(ctx context.Context, id int) (models.Accrual, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *accrualService) GetAccrualsByEmployee(ctx context.Context, employeeID int) ([]models.Accrual, error) {
	if err := s.ensureEmployeeExists(ctx, employeeID); err != nil {
		return nil, err
	}
	return s.repo.GetByEmployeeID(ctx, employeeID)
}

func (s *accrualService) CreateAccrual(ctx context.Context, accrual models.Accrual) (models.Accrual, error) {
	accrual, err := s.validateAccrual(ctx, accrual)
	if err != nil {
		return models.Accrual{}, err
	}
	return s.repo.Create(ctx, accrual)
}

func (s *accrualService) UpdateAccrualPUT(ctx context.Context, id int, accrual models.Accrual) (models.Accrual, error) {
	accrual, err := s.validateAccrual(ctx, accrual)
	if err != nil {
		return models.Accrual{}, err
	}
	return s.repo.Update(ctx, id, accrual)
}

func (s *accrualService) UpdateAccrual(ctx context.Context, id int, data map[string]interface{}) (models.Accrual, error) {
	accrual, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.Accrual{}, err
	}
	if empID, ok := data["employee_id"].(float64); ok {
		accrual.EmployeeID = int(empID)
	}
	if amount, ok := data["amount"].(float64); ok {
		accrual.Amount = amount
	}
	if accrualType, ok := data["type"].(string); ok {
		accrual.Type = accrualType
	}
	accrual, err = s.validateAccrual(ctx, accrual)
	if err != nil {
		return models.Accrual{}, err
	}
	return s.repo.Update(ctx, id, accrual)
}

func (s *accrualService) DeleteAccrual(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *accrualService) validateAccrual(ctx context.Context, accrual models.Accrual) (models.Accrual, error) {
	if accrual.EmployeeID <= 0 {
		return models.Accrual{}, errors.New("employee_id is required")
	}
	if accrual.Amount <= 0 {
		return models.Accrual{}, errors.New("amount must be > 0")
	}
	accrual.Type = strings.TrimSpace(strings.ToLower(accrual.Type))
	if accrual.Type == "" {
		return models.Accrual{}, errors.New("type is required")
	}
	if !isValidAccrualType(accrual.Type) {
		return models.Accrual{}, errors.New("invalid type")
	}
	if err := s.ensureEmployeeExists(ctx, accrual.EmployeeID); err != nil {
		return models.Accrual{}, err
	}
	return accrual, nil
}

func (s *accrualService) ensureEmployeeExists(ctx context.Context, employeeID int) error {
	ok, err := s.employeeRepo.Exists(ctx, employeeID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("employee not found")
	}
	return nil
}

func isValidAccrualType(accrualType string) bool {
	switch accrualType {
	case "salary", "bonus", "overtime", "other":
		return true
	default:
		return false
	}
}	

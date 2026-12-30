package services

import (
	"context"
	"errors"
	"finalProject/internal/models"
	"finalProject/internal/repository"
	"strings"
)

type PaymentService interface {
	GetAllPayments(ctx context.Context, page, limit int, method string) (models.PaginatedResponse, error)
	GetPayment(ctx context.Context, id int) (models.Payment, error)
	GetPaymentsByEmployee(ctx context.Context, employeeID int) ([]models.Payment, error)
	CreatePayment(ctx context.Context, payment models.Payment) (models.Payment, error)
	UpdatePaymentPUT(ctx context.Context, id int, payment models.Payment) (models.Payment, error)
	UpdatePayment(ctx context.Context, id int, data map[string]interface{}) (models.Payment, error)
	DeletePayment(ctx context.Context, id int) error
}

type paymentService struct {
	repo         repository.PaymentRepository
	employeeRepo repository.EmployeeRepository
}

func NewPaymentService(repo repository.PaymentRepository, employeeRepo repository.EmployeeRepository) PaymentService {
	return &paymentService{repo: repo, employeeRepo: employeeRepo}
}

func (s *paymentService) GetAllPayments(ctx context.Context, page, limit int, method string) (models.PaginatedResponse, error) {
	pagination := NewPagination(page, limit, 0)
	items, total, err := s.repo.GetAll(ctx, pagination.Limit, pagination.Offset, method)
	if err != nil {
		return models.PaginatedResponse{}, err
	}
	pagination = NewPagination(page, limit, total)
	return models.PaginatedResponse{Items: items, Pagination: pagination}, nil
}

func (s *paymentService) GetPayment(ctx context.Context, id int) (models.Payment, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *paymentService) GetPaymentsByEmployee(ctx context.Context, employeeID int) ([]models.Payment, error) {
	if err := s.ensureEmployeeExists(ctx, employeeID); err != nil {
		return nil, err
	}
	return s.repo.GetByEmployeeID(ctx, employeeID)
}

func (s *paymentService) CreatePayment(ctx context.Context, payment models.Payment) (models.Payment, error) {
	payment, err := s.validatePayment(ctx, payment)
	if err != nil {
		return models.Payment{}, err
	}
	return s.repo.Create(ctx, payment)
}

func (s *paymentService) UpdatePaymentPUT(ctx context.Context, id int, payment models.Payment) (models.Payment, error) {
	payment, err := s.validatePayment(ctx, payment)
	if err != nil {
		return models.Payment{}, err
	}
	return s.repo.Update(ctx, id, payment)
}

func (s *paymentService) UpdatePayment(ctx context.Context, id int, data map[string]interface{}) (models.Payment, error) {
	payment, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.Payment{}, err
	}
	if empID, ok := data["employee_id"].(float64); ok {
		payment.EmployeeID = int(empID)
	}
	if amount, ok := data["amount"].(float64); ok {
		payment.Amount = amount
	}
	if method, ok := data["method"].(string); ok {
		payment.Method = method
	}
	if dateStr, ok := data["payment_date"].(string); ok {
		parsed, err := parseDate(dateStr, "payment_date")
		if err != nil {
			return models.Payment{}, err
		}
		payment.PaymentDate = parsed
	}
	payment, err = s.validatePayment(ctx, payment)
	if err != nil {
		return models.Payment{}, err
	}
	return s.repo.Update(ctx, id, payment)
}

func (s *paymentService) DeletePayment(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *paymentService) validatePayment(ctx context.Context, payment models.Payment) (models.Payment, error) {
	if payment.EmployeeID <= 0 {
		return models.Payment{}, errors.New("employee_id is required")
	}
	if payment.Amount <= 0 {
		return models.Payment{}, errors.New("amount must be > 0")
	}
	if payment.PaymentDate.IsZero() {
		return models.Payment{}, errors.New("payment_date is required")
	}
	payment.Method = strings.TrimSpace(strings.ToLower(payment.Method))
	if payment.Method == "" {
		return models.Payment{}, errors.New("method is required")
	}
	if !isValidPaymentMethod(payment.Method) {
		return models.Payment{}, errors.New("invalid method")
	}
	if err := s.ensureEmployeeExists(ctx, payment.EmployeeID); err != nil {
		return models.Payment{}, err
	}
	return payment, nil
}

func (s *paymentService) ensureEmployeeExists(ctx context.Context, employeeID int) error {
	ok, err := s.employeeRepo.Exists(ctx, employeeID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("employee not found")
	}
	return nil
}

func isValidPaymentMethod(method string) bool {
	switch method {
	case "bank_transfer", "cash", "card":
		return true
	default:
		return false
	}
}

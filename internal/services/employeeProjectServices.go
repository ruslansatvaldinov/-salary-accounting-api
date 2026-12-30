
 package services

import (
	"context"
	"errors"
	"finalProject/internal/models"
	"finalProject/internal/repository"
	"strings"
)

type EmployeeProjectService interface {
	AddEmployeeToProject(ctx context.Context, ep models.EmployeeProject) (models.EmployeeProject, error)
	GetProjectsByEmployee(ctx context.Context, employeeID int) ([]models.EmployeeProject, error)
	GetEmployeesByProject(ctx context.Context, projectID int) ([]models.EmployeeProject, error)
	RemoveEmployeeFromProject(ctx context.Context, employeeID, projectID int) error
}

type employeeProjectService struct {
	repo         repository.EmployeeProjectRepository
	employeeRepo repository.EmployeeRepository
	projectRepo  repository.ProjectRepository
}

func NewEmployeeProjectService(repo repository.EmployeeProjectRepository, employeeRepo repository.EmployeeRepository, projectRepo repository.ProjectRepository) EmployeeProjectService {
	return &employeeProjectService{repo: repo, employeeRepo: employeeRepo, projectRepo: projectRepo}
}

func (s *employeeProjectService) AddEmployeeToProject(ctx context.Context, ep models.EmployeeProject) (models.EmployeeProject, error) {
	if ep.EmployeeID <= 0 {
		return models.EmployeeProject{}, errors.New("employee_id is required")
	}
	if ep.ProjectID <= 0 {
		return models.EmployeeProject{}, errors.New("project_id is required")
	}
	ep.Role = strings.TrimSpace(ep.Role)
	if ep.Role == "" {
		ep.Role = "employee"
	}
	if err := s.ensureEmployeeExists(ctx, ep.EmployeeID); err != nil {
		return models.EmployeeProject{}, err
	}
	if err := s.ensureProjectExists(ctx, ep.ProjectID); err != nil {
		return models.EmployeeProject{}, err
	}
	return s.repo.Create(ctx, ep)
}

func (s *employeeProjectService) GetProjectsByEmployee(ctx context.Context, employeeID int) ([]models.EmployeeProject, error) {
	if err := s.ensureEmployeeExists(ctx, employeeID); err != nil {
		return nil, err
	}
	return s.repo.GetByEmployeeID(ctx, employeeID)
}

func (s *employeeProjectService) GetEmployeesByProject(ctx context.Context, projectID int) ([]models.EmployeeProject, error) {
	if err := s.ensureProjectExists(ctx, projectID); err != nil {
		return nil, err
	}
	return s.repo.GetByProjectID(ctx, projectID)
}

func (s *employeeProjectService) RemoveEmployeeFromProject(ctx context.Context, employeeID, projectID int) error {
	return s.repo.Delete(ctx, employeeID, projectID)
}

func (s *employeeProjectService) ensureEmployeeExists(ctx context.Context, employeeID int) error {
	ok, err := s.employeeRepo.Exists(ctx, employeeID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("employee not found")
	}
	return nil
}

func (s *employeeProjectService) ensureProjectExists(ctx context.Context, projectID int) error {
	ok, err := s.projectRepo.Exists(ctx, projectID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("project not found")
	}
	return nil
}

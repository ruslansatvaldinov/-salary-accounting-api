package services

import (
	"context"
	"errors"
	"finalProject/internal/models"
	"finalProject/internal/repository"
	"strings"
	"time"
)

type ProjectService interface {
	GetAllProjects(ctx context.Context, page, limit int, search string) (models.PaginatedResponse, error)
	GetProject(ctx context.Context, id int) (models.Project, error)
	CreateProject(ctx context.Context, project models.Project) (models.Project, error)
	UpdateProjectPUT(ctx context.Context, id int, project models.Project) (models.Project, error)
	UpdateProject(ctx context.Context, id int, data map[string]interface{}) (models.Project, error)
	DeleteProject(ctx context.Context, id int) error
}

type projectService struct {
	repo repository.ProjectRepository
}

func NewProjectService(repo repository.ProjectRepository) ProjectService {
	return &projectService{repo: repo}
}

func (s *projectService) GetAllProjects(ctx context.Context, page, limit int, search string) (models.PaginatedResponse, error) {
	pagination := NewPagination(page, limit, 0)
	items, total, err := s.repo.GetAll(ctx, pagination.Limit, pagination.Offset, search)
	if err != nil {
		return models.PaginatedResponse{}, err
	}
	pagination = NewPagination(page, limit, total)
	return models.PaginatedResponse{Items: items, Pagination: pagination}, nil
}

func (s *projectService) GetProject(ctx context.Context, id int) (models.Project, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *projectService) CreateProject(ctx context.Context, project models.Project) (models.Project, error) {
	project, err := validateProject(project)
	if err != nil {
		return models.Project{}, err
	}
	return s.repo.Create(ctx, project)
}

func (s *projectService) UpdateProjectPUT(ctx context.Context, id int, project models.Project) (models.Project, error) {
	project, err := validateProject(project)
	if err != nil {
		return models.Project{}, err
	}
	return s.repo.Update(ctx, id, project)
}

func (s *projectService) UpdateProject(ctx context.Context, id int, data map[string]interface{}) (models.Project, error) {
	project, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.Project{}, err
	}
	if name, ok := data["name"].(string); ok {
		project.Name = name
	}
	if budget, ok := data["budget"].(float64); ok {
		project.Budget = budget
	}
	if startStr, ok := data["start_date"].(string); ok {
		t, err := time.Parse("2006-01-02", startStr)
		if err != nil {
			return models.Project{}, errors.New("invalid start_date format")
		}
		project.StartDate = t
	}
	if endStr, ok := data["end_date"].(string); ok {
		t, err := time.Parse("2006-01-02", endStr)
		if err != nil {
			return models.Project{}, errors.New("invalid end_date format")
		}
		project.EndDate = &t
	}
	project, err = validateProject(project)
	if err != nil {
		return models.Project{}, err
	}
	return s.repo.Update(ctx, id, project)
}

func (s *projectService) DeleteProject(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func validateProject(project models.Project) (models.Project, error) {
	project.Name = strings.TrimSpace(project.Name)
	if project.Name == "" {
		return models.Project{}, errors.New("name is required")
	}
	if project.Budget <= 0 {
		return models.Project{}, errors.New("budget must be > 0")
	}
	if project.StartDate.IsZero() {
		return models.Project{}, errors.New("start_date is required")
	}
	return project, nil
}

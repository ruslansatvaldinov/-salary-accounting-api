package repository

import (
	"context"
	"database/sql"
	"errors"
	"finalProject/internal/models"
)

type EmployeeProjectRepository interface {
	Create(ctx context.Context, ep models.EmployeeProject) (models.EmployeeProject, error)
	GetByEmployeeID(ctx context.Context, employeeID int) ([]models.EmployeeProject, error)
	GetByProjectID(ctx context.Context, projectID int) ([]models.EmployeeProject, error)
	Delete(ctx context.Context, employeeID, projectID int) error
}

type employeeProjectRepository struct {
	db *sql.DB
}

func NewEmployeeProjectRepository(db *sql.DB) EmployeeProjectRepository {
	return &employeeProjectRepository{db: db}
}

func (r *employeeProjectRepository) Create(ctx context.Context, ep models.EmployeeProject) (models.EmployeeProject, error) {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO employee_projects (employee_id, project_id, role)
		 VALUES ($1, $2, $3)`,
		ep.EmployeeID, ep.ProjectID, ep.Role,
	)
	if err != nil {
		return models.EmployeeProject{}, err
	}
	return ep, nil
}

func (r *employeeProjectRepository) GetByEmployeeID(ctx context.Context, employeeID int) ([]models.EmployeeProject, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT employee_id, project_id, role
		 FROM employee_projects
		 WHERE employee_id = $1
		 ORDER BY project_id DESC`,
		employeeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := []models.EmployeeProject{}
	for rows.Next() {
		var ep models.EmployeeProject
		if err := rows.Scan(&ep.EmployeeID, &ep.ProjectID, &ep.Role); err != nil {
			return nil, err
		}
		links = append(links, ep)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return links, nil
}

func (r *employeeProjectRepository) GetByProjectID(ctx context.Context, projectID int) ([]models.EmployeeProject, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT employee_id, project_id, role
		 FROM employee_projects
		 WHERE project_id = $1
		 ORDER BY employee_id DESC`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := []models.EmployeeProject{}
	for rows.Next() {
		var ep models.EmployeeProject
		if err := rows.Scan(&ep.EmployeeID, &ep.ProjectID, &ep.Role); err != nil {
			return nil, err
		}
		links = append(links, ep)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return links, nil
}

func (r *employeeProjectRepository) Delete(ctx context.Context, employeeID, projectID int) error {
	result, err := r.db.ExecContext(ctx,
		`DELETE FROM employee_projects WHERE employee_id = $1 AND project_id = $2`,
		employeeID, projectID,
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("employee-project relation not found")
	}
	return nil
}

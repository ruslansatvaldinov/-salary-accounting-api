package repository

import (
	"context"
	"database/sql"
	"errors"
	"finalProject/internal/models"
	"strconv"
	"strings"
)

type ProjectRepository interface {
	Create(ctx context.Context, project models.Project) (models.Project, error)
	GetAll(ctx context.Context, limit, offset int, search string) ([]models.Project, int, error)
	GetByID(ctx context.Context, id int) (models.Project, error)
	Update(ctx context.Context, id int, project models.Project) (models.Project, error)
	Delete(ctx context.Context, id int) error
	Exists(ctx context.Context, id int) (bool, error)
}

type projectRepository struct {
	db *sql.DB
}

func NewProjectRepository(db *sql.DB) ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) Create(ctx context.Context, project models.Project) (models.Project, error) {
	var created models.Project
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO projects (name, start_date, end_date, budget)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, name, start_date, end_date, budget`,
		project.Name, project.StartDate, project.EndDate, project.Budget,
	).Scan(&created.ID, &created.Name, &created.StartDate, &created.EndDate, &created.Budget)
	if err != nil {
		return models.Project{}, err
	}
	return created, nil
}

func (r *projectRepository) GetAll(ctx context.Context, limit, offset int, search string) ([]models.Project, int, error) {
	args := []interface{}{}
	where := " WHERE 1=1"

	search = strings.TrimSpace(search)
	if search != "" {
		args = append(args, "%"+search+"%")
		where += " AND name ILIKE $" + strconv.Itoa(len(args))
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	queryArgs := append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, start_date, end_date, budget
		 FROM projects`+where+`
		 ORDER BY id DESC
		 LIMIT $`+strconv.Itoa(len(args)+1)+` OFFSET $`+strconv.Itoa(len(args)+2),
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	projects := []models.Project{}
	for rows.Next() {
		var project models.Project
		if err := rows.Scan(&project.ID, &project.Name, &project.StartDate, &project.EndDate, &project.Budget); err != nil {
			return nil, 0, err
		}
		projects = append(projects, project)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return projects, total, nil
}

func (r *projectRepository) GetByID(ctx context.Context, id int) (models.Project, error) {
	var project models.Project
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, start_date, end_date, budget FROM projects WHERE id = $1`,
		id,
	).Scan(&project.ID, &project.Name, &project.StartDate, &project.EndDate, &project.Budget)
	if err == sql.ErrNoRows {
		return models.Project{}, errors.New("project not found")
	}
	if err != nil {
		return models.Project{}, err
	}
	return project, nil
}

func (r *projectRepository) Update(ctx context.Context, id int, project models.Project) (models.Project, error) {
	var updated models.Project
	err := r.db.QueryRowContext(ctx,
		`UPDATE projects
		 SET name = $1, start_date = $2, end_date = $3, budget = $4
		 WHERE id = $5
		 RETURNING id, name, start_date, end_date, budget`,
		project.Name, project.StartDate, project.EndDate, project.Budget, id,
	).Scan(&updated.ID, &updated.Name, &updated.StartDate, &updated.EndDate, &updated.Budget)
	if err == sql.ErrNoRows {
		return models.Project{}, errors.New("project not found")
	}
	if err != nil {
		return models.Project{}, err
	}
	return updated, nil
}

func (r *projectRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM projects WHERE id = $1`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("project not found")
	}
	return nil
}

func (r *projectRepository) Exists(ctx context.Context, id int) (bool, error) {
	var foundID int
	err := r.db.QueryRowContext(ctx, `SELECT id FROM projects WHERE id = $1`, id).Scan(&foundID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

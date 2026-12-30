package repository

import (
	"context"
	"database/sql"
	"errors"
	"finalProject/internal/models"
	"strconv"
	"strings"
)

type DepartmentRepository interface {
	Create(ctx context.Context, dep models.Department) (models.Department, error)
	GetAll(ctx context.Context, limit, offset int, search string) ([]models.Department, int, error)
	GetByID(ctx context.Context, id int) (models.Department, error)
	Update(ctx context.Context, id int, dep models.Department) (models.Department, error)
	Delete(ctx context.Context, id int) error
	Exists(ctx context.Context, id int) (bool, error)
}

type departmentRepository struct {
	db *sql.DB
}

func NewDepartmentRepository(db *sql.DB) DepartmentRepository {
	return &departmentRepository{db: db}
}

func (r *departmentRepository) Create(ctx context.Context, dep models.Department) (models.Department, error) {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO departments (name, floor) VALUES ($1, $2) RETURNING id`,
		dep.Name, dep.Floor,
	).Scan(&dep.ID)
	if err != nil {
		return models.Department{}, err
	}
	return dep, nil
}

func (r *departmentRepository) GetAll(ctx context.Context, limit, offset int, search string) ([]models.Department, int, error) {
	args := []interface{}{}
	where := " WHERE 1=1"

	search = strings.TrimSpace(search)
	if search != "" {
		args = append(args, "%"+search+"%")
		where += " AND name ILIKE $" + strconv.Itoa(len(args))
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM departments`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	queryArgs := append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, floor FROM departments`+where+`
		 ORDER BY id DESC
		 LIMIT $`+strconv.Itoa(len(args)+1)+` OFFSET $`+strconv.Itoa(len(args)+2),
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	departments := []models.Department{}
	for rows.Next() {
		var dep models.Department
		if err := rows.Scan(&dep.ID, &dep.Name, &dep.Floor); err != nil {
			return nil, 0, err
		}
		departments = append(departments, dep)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return departments, total, nil
}

func (r *departmentRepository) GetByID(ctx context.Context, id int) (models.Department, error) {
	var dep models.Department
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, floor FROM departments WHERE id = $1`,
		id,
	).Scan(&dep.ID, &dep.Name, &dep.Floor)
	if err == sql.ErrNoRows {
		return models.Department{}, errors.New("department not found")
	}
	if err != nil {
		return models.Department{}, err
	}
	return dep, nil
}

func (r *departmentRepository) Update(ctx context.Context, id int, dep models.Department) (models.Department, error) {
	var updated models.Department
	err := r.db.QueryRowContext(ctx,
		`UPDATE departments
		 SET name = $1, floor = $2
		 WHERE id = $3
		 RETURNING id, name, floor`,
		dep.Name, dep.Floor, id,
	).Scan(&updated.ID, &updated.Name, &updated.Floor)
	if err == sql.ErrNoRows {
		return models.Department{}, errors.New("department not found")
	}
	if err != nil {
		return models.Department{}, err
	}
	return updated, nil
}

func (r *departmentRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM departments WHERE id = $1`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("department not found")
	}
	return nil
}

func (r *departmentRepository) Exists(ctx context.Context, id int) (bool, error) {
	var foundID int
	err := r.db.QueryRowContext(ctx, `SELECT id FROM departments WHERE id = $1`, id).Scan(&foundID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

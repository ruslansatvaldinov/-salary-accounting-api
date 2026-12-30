package repository

import (
	"context"
	"database/sql"
	"errors"
	"finalProject/internal/models"
	"strconv"
	"strings"
)

type EmployeeRepository interface {
	Create(ctx context.Context, emp models.Employee) (models.Employee, error)
	GetAll(ctx context.Context, limit, offset int, search string, departmentID int) ([]models.Employee, int, error)
	GetByID(ctx context.Context, id int) (models.Employee, error)
	Update(ctx context.Context, id int, emp models.Employee) (models.Employee, error)
	Delete(ctx context.Context, id int) error
	Exists(ctx context.Context, id int) (bool, error)
}

type employeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

func (r *employeeRepository) Create(ctx context.Context, emp models.Employee) (models.Employee, error) {
	var created models.Employee
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO employees (name, department_id, salary)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, department_id, salary`,
		emp.Name, emp.DepartmentID, emp.Salary,
	).Scan(&created.ID, &created.Name, &created.DepartmentID, &created.Salary)
	if err != nil {
		return models.Employee{}, err
	}
	return created, nil
}

func (r *employeeRepository) GetAll(ctx context.Context, limit, offset int, search string, departmentID int) ([]models.Employee, int, error) {
	args := []interface{}{}
	where := " WHERE 1=1"

	search = strings.TrimSpace(search)
	if search != "" {
		args = append(args, "%"+search+"%")
		where += " AND name ILIKE $" + strconv.Itoa(len(args))
	}
	if departmentID > 0 {
		args = append(args, departmentID)
		where += " AND department_id = $" + strconv.Itoa(len(args))
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM employees`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	queryArgs := append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, department_id, salary
		 FROM employees`+where+`
		 ORDER BY id DESC
		 LIMIT $`+strconv.Itoa(len(args)+1)+` OFFSET $`+strconv.Itoa(len(args)+2),
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	employees := []models.Employee{}
	for rows.Next() {
		var emp models.Employee
		if err := rows.Scan(&emp.ID, &emp.Name, &emp.DepartmentID, &emp.Salary); err != nil {
			return nil, 0, err
		}
		employees = append(employees, emp)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return employees, total, nil
}

func (r *employeeRepository) GetByID(ctx context.Context, id int) (models.Employee, error) {
	var emp models.Employee
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, department_id, salary FROM employees WHERE id = $1`,
		id,
	).Scan(&emp.ID, &emp.Name, &emp.DepartmentID, &emp.Salary)
	if err == sql.ErrNoRows {
		return models.Employee{}, errors.New("employee not found")
	}
	if err != nil {
		return models.Employee{}, err
	}
	return emp, nil
}

func (r *employeeRepository) Update(ctx context.Context, id int, emp models.Employee) (models.Employee, error) {
	var updated models.Employee
	err := r.db.QueryRowContext(ctx,
		`UPDATE employees
		 SET name = $1, department_id = $2, salary = $3
		 WHERE id = $4
		 RETURNING id, name, department_id, salary`,
		emp.Name, emp.DepartmentID, emp.Salary, id,
	).Scan(&updated.ID, &updated.Name, &updated.DepartmentID, &updated.Salary)
	if err == sql.ErrNoRows {
		return models.Employee{}, errors.New("employee not found")
	}
	if err != nil {
		return models.Employee{}, err
	}
	return updated, nil
}

func (r *employeeRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM employees WHERE id = $1`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("employee not found")
	}
	return nil
}

func (r *employeeRepository) Exists(ctx context.Context, id int) (bool, error) {
	var foundID int
	err := r.db.QueryRowContext(ctx, `SELECT id FROM employees WHERE id = $1`, id).Scan(&foundID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

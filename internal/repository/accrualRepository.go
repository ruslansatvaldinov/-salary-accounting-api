package repository

import (
	"context"
	"database/sql"
	"errors"
	"finalProject/internal/models"
	"strconv"
)

type AccrualRepository interface {
	Create(ctx context.Context, accrual models.Accrual) (models.Accrual, error)
	GetAll(ctx context.Context, limit, offset int, accrualType string) ([]models.Accrual, int, error)
	GetByID(ctx context.Context, id int) (models.Accrual, error)
	GetByEmployeeID(ctx context.Context, employeeID int) ([]models.Accrual, error)
	Update(ctx context.Context, id int, accrual models.Accrual) (models.Accrual, error)
	Delete(ctx context.Context, id int) error
}

type accrualRepository struct {
	db *sql.DB
}

func NewAccrualRepository(db *sql.DB) AccrualRepository {
	return &accrualRepository{db: db}
}

func (r *accrualRepository) Create(ctx context.Context, accrual models.Accrual) (models.Accrual, error) {
	var created models.Accrual
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO accruals (employee_id, amount, accrual_type)
		 VALUES ($1, $2, $3)
		 RETURNING id, employee_id, amount, accrual_type`,
		accrual.EmployeeID, accrual.Amount, accrual.Type,
	).Scan(&created.ID, &created.EmployeeID, &created.Amount, &created.Type)
	if err != nil {
		return models.Accrual{}, err
	}
	return created, nil
}

func (r *accrualRepository) GetAll(ctx context.Context, limit, offset int, accrualType string) ([]models.Accrual, int, error) {
	query := `SELECT id, employee_id, amount, accrual_type FROM accruals`
	args := []interface{}{}
	where := " WHERE 1=1"

	if accrualType != "" {
		args = append(args, accrualType)
		where += " AND accrual_type = $" + strconv.Itoa(len(args))
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM accruals`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	queryArgs := append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx,
		query+where+" ORDER BY id DESC LIMIT $"+strconv.Itoa(len(args)+1)+" OFFSET $"+strconv.Itoa(len(args)+2),
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	accruals := []models.Accrual{}
	for rows.Next() {
		var accrual models.Accrual
		if err := rows.Scan(&accrual.ID, &accrual.EmployeeID, &accrual.Amount, &accrual.Type); err != nil {
			return nil, 0, err
		}
		accruals = append(accruals, accrual)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return accruals, total, nil
}

func (r *accrualRepository) GetByID(ctx context.Context, id int) (models.Accrual, error) {
	var accrual models.Accrual
	err := r.db.QueryRowContext(ctx,
		`SELECT id, employee_id, amount, accrual_type FROM accruals WHERE id = $1`,
		id,
	).Scan(&accrual.ID, &accrual.EmployeeID, &accrual.Amount, &accrual.Type)
	if err == sql.ErrNoRows {
		return models.Accrual{}, errors.New("accrual not found")
	}
	if err != nil {
		return models.Accrual{}, err
	}
	return accrual, nil
}

func (r *accrualRepository) GetByEmployeeID(ctx context.Context, employeeID int) ([]models.Accrual, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, employee_id, amount, accrual_type
		 FROM accruals
		 WHERE employee_id = $1
		 ORDER BY id DESC`,
		employeeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	accruals := []models.Accrual{}
	for rows.Next() {
		var accrual models.Accrual
		if err := rows.Scan(&accrual.ID, &accrual.EmployeeID, &accrual.Amount, &accrual.Type); err != nil {
			return nil, err
		}
		accruals = append(accruals, accrual)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return accruals, nil
}

func (r *accrualRepository) Update(ctx context.Context, id int, accrual models.Accrual) (models.Accrual, error) {
	var updated models.Accrual
	err := r.db.QueryRowContext(ctx,
		`UPDATE accruals
		 SET employee_id = $1, amount = $2, accrual_type = $3
		 WHERE id = $4
		 RETURNING id, employee_id, amount, accrual_type`,
		accrual.EmployeeID, accrual.Amount, accrual.Type, id,
	).Scan(&updated.ID, &updated.EmployeeID, &updated.Amount, &updated.Type)
	if err == sql.ErrNoRows {
		return models.Accrual{}, errors.New("accrual not found")
	}
	if err != nil {
		return models.Accrual{}, err
	}
	return updated, nil
}

func (r *accrualRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM accruals WHERE id = $1`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("accrual not found")
	}
	return nil
}

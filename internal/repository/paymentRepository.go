package repository

import (
	"context"
	"database/sql"
	"errors"
	"finalProject/internal/models"
	"strconv"
)

type PaymentRepository interface {
	Create(ctx context.Context, payment models.Payment) (models.Payment, error)
	GetAll(ctx context.Context, limit, offset int, method string) ([]models.Payment, int, error)
	GetByID(ctx context.Context, id int) (models.Payment, error)
	GetByEmployeeID(ctx context.Context, employeeID int) ([]models.Payment, error)
	Update(ctx context.Context, id int, payment models.Payment) (models.Payment, error)
	Delete(ctx context.Context, id int) error
}

type paymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) Create(ctx context.Context, payment models.Payment) (models.Payment, error) {
	var created models.Payment
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO payments (employee_id, payment_date, amount, method)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, employee_id, payment_date, amount, method`,
		payment.EmployeeID, payment.PaymentDate, payment.Amount, payment.Method,
	).Scan(&created.ID, &created.EmployeeID, &created.PaymentDate, &created.Amount, &created.Method)
	if err != nil {
		return models.Payment{}, err
	}
	return created, nil
}

func (r *paymentRepository) GetAll(ctx context.Context, limit, offset int, method string) ([]models.Payment, int, error) {
	query := `SELECT id, employee_id, payment_date, amount, method FROM payments`
	args := []interface{}{}
	where := " WHERE 1=1"

	if method != "" {
		args = append(args, method)
		where += " AND method = $" + strconv.Itoa(len(args))
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM payments`+where, args...).Scan(&total); err != nil {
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

	payments := []models.Payment{}
	for rows.Next() {
		var payment models.Payment
		if err := rows.Scan(&payment.ID, &payment.EmployeeID, &payment.PaymentDate, &payment.Amount, &payment.Method); err != nil {
			return nil, 0, err
		}
		payments = append(payments, payment)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return payments, total, nil
}

func (r *paymentRepository) GetByID(ctx context.Context, id int) (models.Payment, error) {
	var payment models.Payment
	err := r.db.QueryRowContext(ctx,
		`SELECT id, employee_id, payment_date, amount, method FROM payments WHERE id = $1`,
		id,
	).Scan(&payment.ID, &payment.EmployeeID, &payment.PaymentDate, &payment.Amount, &payment.Method)
	if err == sql.ErrNoRows {
		return models.Payment{}, errors.New("payment not found")
	}
	if err != nil {
		return models.Payment{}, err
	}
	return payment, nil
}

func (r *paymentRepository) GetByEmployeeID(ctx context.Context, employeeID int) ([]models.Payment, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, employee_id, payment_date, amount, method
		 FROM payments
		 WHERE employee_id = $1
		 ORDER BY id DESC`,
		employeeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	payments := []models.Payment{}
	for rows.Next() {
		var payment models.Payment
		if err := rows.Scan(&payment.ID, &payment.EmployeeID, &payment.PaymentDate, &payment.Amount, &payment.Method); err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return payments, nil
}

func (r *paymentRepository) Update(ctx context.Context, id int, payment models.Payment) (models.Payment, error) {
	var updated models.Payment
	err := r.db.QueryRowContext(ctx,
		`UPDATE payments
		 SET employee_id = $1, payment_date = $2, amount = $3, method = $4
		 WHERE id = $5
		 RETURNING id, employee_id, payment_date, amount, method`,
		payment.EmployeeID, payment.PaymentDate, payment.Amount, payment.Method, id,
	).Scan(&updated.ID, &updated.EmployeeID, &updated.PaymentDate, &updated.Amount, &updated.Method)
	if err == sql.ErrNoRows {
		return models.Payment{}, errors.New("payment not found")
	}
	if err != nil {
		return models.Payment{}, err
	}
	return updated, nil
}

func (r *paymentRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM payments WHERE id = $1`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("payment not found")
	}
	return nil
}

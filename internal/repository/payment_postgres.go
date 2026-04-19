package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"payments-api/internal/model"
	"payments-api/pkg/db"

	"go.uber.org/zap"
)

type paymentPostgres struct {
	db     db.DB
	logger *zap.SugaredLogger
}

func NewPaymentPostgres(database db.DB, logger *zap.SugaredLogger) PaymentRepository {
	return &paymentPostgres{
		db:     database,
		logger: logger,
	}
}

const defaultStatus = "pending"

func (r *paymentPostgres) GetByID(id int64) (*model.Payment, error) {
	var p model.Payment

	query := `
		SELECT id, user_id, amount, status, created_at
		FROM payments
		WHERE id=$1
	`

	err := r.db.Get(&p, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}

	return &p, nil
}

func (r *paymentPostgres) GetAll() ([]model.Payment, error) {
	var payments []model.Payment

	query := `
		SELECT id, user_id, amount, status, created_at
		FROM payments
	`

	err := r.db.Select(&payments, query)
	if err != nil {
		return nil, fmt.Errorf("get all payments: %w", err)
	}

	return payments, nil
}

func (r *paymentPostgres) Update(payment *model.Payment) error {
	query := `
		UPDATE payments
		SET user_id=$1, amount=$2, status=$3
		WHERE id=$4
	`

	result, err := r.db.Exec(
		query,
		payment.UserID,
		payment.Amount,
		payment.Status,
		payment.ID,
	)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("payment not found")
	}

	return nil
}

func (r *paymentPostgres) Delete(id int64) error {
	result, err := r.db.Exec(`DELETE FROM payments WHERE id=$1`, id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("payment not found")
	}

	return nil
}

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

const defaultStatus = "successful"

// CREATE
func (r *paymentPostgres) Create(payment *model.Payment) error {
	r.logger.Infow("repository: create payment started",
		"user_id", payment.UserID,
		"amount", payment.Amount,
	)

	query := `
		INSERT INTO payments (user_id, amount, status)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	payment.Status = defaultStatus

	err := r.db.QueryRow(
		query,
		payment.UserID,
		payment.Amount,
		payment.Status,
	).Scan(&payment.ID, &payment.CreatedAt)

	if err != nil {
		r.logger.Errorw("repository: failed to create payment",
			"user_id", payment.UserID,
			"error", err,
		)
		return err
	}

	r.logger.Infow("repository: payment created",
		"payment_id", payment.ID,
		"user_id", payment.UserID,
		"amount", payment.Amount,
	)

	return nil
}

// GET BY ID
func (r *paymentPostgres) GetByID(id int64) (*model.Payment, error) {
	r.logger.Infow("repository: get payment by id started", "id", id)

	var p model.Payment

	query := `
		SELECT id, user_id, amount, status, created_at
		FROM payments
		WHERE id=$1
	`

	err := r.db.Get(&p, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			r.logger.Warnw("repository: payment not found", "id", id)
			return nil, errors.New("payment not found")
		}

		r.logger.Errorw("repository: failed to get payment by id",
			"id", id,
			"error", err,
		)
		return nil, err
	}

	r.logger.Infow("repository: payment retrieved", "id", id)

	return &p, nil
}

// GET ALL
func (r *paymentPostgres) GetAll() ([]model.Payment, error) {
	r.logger.Infow("repository: get all payments started")

	var payments []model.Payment

	query := `
		SELECT id, user_id, amount, status, created_at
		FROM payments
	`

	err := r.db.Select(&payments, query)
	if err != nil {
		r.logger.Errorw("repository: failed to get all payments", "error", err)
		return nil, fmt.Errorf("get all payments: %w", err)
	}

	r.logger.Infow("repository: payments fetched", "count", len(payments))

	return payments, nil
}

// UPDATE
func (r *paymentPostgres) Update(payment *model.Payment) error {
	r.logger.Infow("repository: update payment started",
		"payment_id", payment.ID,
	)

	query := `
		UPDATE payments
		SET user_id=$1,
		    amount=$2,
		    status=$3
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
		r.logger.Errorw("repository: failed to update payment",
			"payment_id", payment.ID,
			"error", err,
		)
		return fmt.Errorf("update payment: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		r.logger.Errorw("repository: failed to get rows affected",
			"payment_id", payment.ID,
			"error", err,
		)
		return fmt.Errorf("rows affected: %w", err)
	}

	if rows == 0 {
		r.logger.Warnw("repository: payment not found for update",
			"payment_id", payment.ID,
		)
		return errors.New("payment not found")
	}

	r.logger.Infow("repository: payment updated",
		"payment_id", payment.ID,
	)

	return nil
}

// DELETE
func (r *paymentPostgres) Delete(id int64) error {
	r.logger.Infow("repository: delete payment started", "payment_id", id)

	query := `DELETE FROM payments WHERE id=$1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		r.logger.Errorw("repository: failed to delete payment",
			"payment_id", id,
			"error", err,
		)
		return fmt.Errorf("delete payment: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		r.logger.Errorw("repository: failed to get rows affected",
			"payment_id", id,
			"error", err,
		)
		return fmt.Errorf("rows affected: %w", err)
	}

	if rows == 0 {
		r.logger.Warnw("repository: payment not found for delete",
			"payment_id", id,
		)
		return errors.New("payment not found")
	}

	r.logger.Infow("repository: payment deleted", "payment_id", id)

	return nil
}

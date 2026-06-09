package repository

import (
	"time"

	"payments-api/internal/model"
)

func (r *paymentPostgres) CreatePaymentWithOutbox(p *model.Payment, payload []byte) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	err = tx.QueryRow(`
		INSERT INTO payments (user_id, amount, status)
		VALUES ($1, $2, 'pending')
		RETURNING id
	`, p.UserID, p.Amount).Scan(&p.ID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		INSERT INTO outbox_events (payment_id, topic, payload)
		VALUES ($1, $2, $3)
	`, p.ID, "payments", payload)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *paymentPostgres) LockPendingEvents(limit int) ([]model.OutboxEvent, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	rows, err := tx.Query(`
		UPDATE outbox_events
		SET status='processing'
		WHERE id IN (
			SELECT id
			FROM outbox_events
			WHERE status='pending'
			  AND next_retry_at <= NOW()
			ORDER BY id
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, payment_id, topic, payload, attempts
	`, limit)
	if err != nil {
		return nil, err
	}

	defer func() {
		_ = rows.Close()
	}()

	var events []model.OutboxEvent

	for rows.Next() {
		var e model.OutboxEvent
		if err := rows.Scan(&e.ID, &e.PaymentID, &e.Topic, &e.Payload, &e.Attempts); err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	return events, tx.Commit()
}

func (r *paymentPostgres) MarkEventSent(eventID, paymentID int64) error {
	_, err := r.db.Exec(`
		UPDATE outbox_events SET status='sent' WHERE id=$1
	`, eventID)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(`
		UPDATE payments SET status='processed' WHERE id=$1
	`, paymentID)

	return err
}

func (r *paymentPostgres) ScheduleRetry(eventID int64, attempts int, next time.Time) error {
	_, err := r.db.Exec(`
		UPDATE outbox_events
		SET status='pending',
		    attempts=$1,
		    next_retry_at=$2
		WHERE id=$3
	`, attempts, next, eventID)

	return err
}

func (r *paymentPostgres) MarkEventFailed(eventID, paymentID int64) error {
	_, err := r.db.Exec(`
		UPDATE outbox_events SET status='failed' WHERE id=$1
	`, eventID)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(`
		UPDATE payments SET status='failed' WHERE id=$1
	`, paymentID)

	return err
}

// Package repository for reposetory
package repository

import (
	"time"

	"payments-api/internal/model"
)

type PaymentRepository interface {
	GetByID(id int64) (*model.Payment, error)
	GetAll() ([]model.Payment, error)
	Update(payment *model.Payment) error
	Delete(id int64) error

	CreatePaymentWithOutbox(p *model.Payment, payload []byte) error
	LockPendingEvents(limit int) ([]model.OutboxEvent, error)
	MarkEventSent(eventID, paymentID int64) error
	ScheduleRetry(eventID int64, attempts int, next time.Time) error
	MarkEventFailed(eventID, paymentID int64) error
}

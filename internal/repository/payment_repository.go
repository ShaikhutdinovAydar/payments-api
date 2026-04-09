package repository

import "payments-api/internal/model"

type PaymentRepository interface {
	Create(payment *model.Payment) error
	GetByID(id int64) (*model.Payment, error)
	GetAll() ([]model.Payment, error)
	Update(payment *model.Payment) error
	Delete(id int64) error
}

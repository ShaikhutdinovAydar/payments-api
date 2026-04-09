package repository

import (
	"payments-api/pkg/db"

	"go.uber.org/zap"
)

type Repository struct {
	Payment PaymentRepository
}

func NewRepository(database db.DB, logger *zap.SugaredLogger) *Repository {
	return &Repository{
		Payment: NewPaymentPostgres(database, logger),
	}
}

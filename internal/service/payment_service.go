// Package service
package service

import (
	"payments-api/internal/model"
	"payments-api/internal/repository"
	"payments-api/internal/storage"
	"payments-api/pkg/currency"

	"go.uber.org/zap"
)

type PaymentService interface {
	CreatePayment(payment *model.Payment) error
	GetPayment(id int64) (*model.Payment, error)
	ListPayments() ([]model.Payment, error)
	UpdatePayment(payment *model.Payment) error
	DeletePayment(id int64) error
	GetPaymentInCurrency(id int64, currency string) (*model.Payment, float64, error)
}

type Service struct {
	PaymentService
}

func NewService(
	repos *repository.Repository,
	cache storage.PaymentCache,
	currencyClient currency.Client,
	logger *zap.SugaredLogger,
) *Service {
	return &Service{
		PaymentService: NewPaymentService(repos.Payment, cache, currencyClient, logger),
	}
}

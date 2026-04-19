package service

import (
	"payments-api/internal/model"
	"payments-api/internal/repository"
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

func NewService(repos *repository.Repository, currencyClient *currency.Client, logger *zap.SugaredLogger) *Service {
	return &Service{
		PaymentService: NewPaymentService(repos.Payment, currencyClient, logger),
	}
}

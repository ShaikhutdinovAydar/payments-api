package service

import (
	"payments-api/internal/model"
	"payments-api/internal/repository"
	"payments-api/pkg/currency"
)

type PaymentServiceImpl struct {
	repo           repository.PaymentRepository
	currencyClient *currency.Client
}

func NewPaymentService(repo repository.PaymentRepository, currencyClient *currency.Client) *PaymentServiceImpl {
	return &PaymentServiceImpl{
		repo:           repo,
		currencyClient: currencyClient,
	}
}

func (s *PaymentServiceImpl) CreatePayment(p *model.Payment) error {
	p.Status = "pending"

	return s.repo.Create(p)
}

func (s *PaymentServiceImpl) GetPayment(id int64) (*model.Payment, error) {
	return s.repo.GetByID(id)
}

func (s *PaymentServiceImpl) ListPayments() ([]model.Payment, error) {
	return s.repo.GetAll()
}

func (s *PaymentServiceImpl) UpdatePayment(p *model.Payment) error {
	return s.repo.Update(p)
}

func (s *PaymentServiceImpl) DeletePayment(id int64) error {
	return s.repo.Delete(id)
}

func (s *PaymentServiceImpl) GetPaymentInCurrency(id int64, currency string) (*model.Payment, float64, error) {
	payment, err := s.repo.GetByID(id)
	if err != nil {
		return nil, 0, err
	}

	rate, err := s.currencyClient.GetRate("RUB", currency)
	if err != nil {
		return nil, 0, err
	}

	converted := payment.Amount * rate

	return payment, converted, nil
}

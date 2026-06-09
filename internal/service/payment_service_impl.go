package service

import (
	"context"
	"encoding/json"

	"payments-api/internal/model"
	"payments-api/internal/repository"
	"payments-api/internal/storage"
	"payments-api/pkg/currency"

	"go.uber.org/zap"
)

type PaymentServiceImpl struct {
	repo           repository.PaymentRepository
	cache          storage.PaymentCache
	currencyClient currency.Client
	logger         *zap.SugaredLogger
}

func NewPaymentService(
	repo repository.PaymentRepository,
	cache storage.PaymentCache,
	currencyClient currency.Client,
	logger *zap.SugaredLogger,
) *PaymentServiceImpl {
	return &PaymentServiceImpl{
		repo:           repo,
		cache:          cache,
		currencyClient: currencyClient,
		logger:         logger,
	}
}

func (s *PaymentServiceImpl) CreatePayment(p *model.Payment) error {
	s.logger.Infow("creating payment",
		"user_id", p.UserID,
		"amount", p.Amount,
	)

	p.Status = "pending"

	payload, err := json.Marshal(map[string]interface{}{
		"user_id": p.UserID,
		"amount":  p.Amount,
		"status":  p.Status,
	})
	if err != nil {
		s.logger.Errorw("failed to marshal payment payload", "error", err)
		return err
	}

	err = s.repo.CreatePaymentWithOutbox(p, payload)
	if err != nil {
		s.logger.Errorw("failed to create payment with outbox",
			"user_id", p.UserID,
			"error", err,
		)
		return err
	}

	if err := s.cache.SetPayment(context.Background(), p); err != nil {
		s.logger.Warnw("failed to cache created payment", "payment_id", p.ID, "error", err)
	}

	s.logger.Infow("payment created successfully",
		"payment_id", p.ID,
	)

	return nil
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

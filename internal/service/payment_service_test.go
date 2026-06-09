package service

import (
	"errors"
	"testing"

	"payments-api/internal/mocks"
	"payments-api/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestCreatePayment_Success(t *testing.T) {
	repo := mocks.NewPaymentRepository(t)
	cache := mocks.NewPaymentCache(t)
	currencyClient := mocks.NewClient(t)

	logger := zap.NewNop().Sugar()

	svc := NewPaymentService(repo, cache, currencyClient, logger)

	payment := &model.Payment{
		ID:     1,
		UserID: 10,
		Amount: 100,
	}

	repo.EXPECT().
		CreatePaymentWithOutbox(payment, mock.Anything).
		Return(nil)

	cache.EXPECT().
		SetPayment(mock.Anything, mock.Anything).
		Return(nil)

	err := svc.CreatePayment(payment)

	assert.NoError(t, err)
	assert.Equal(t, "pending", payment.Status)

	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestCreatePayment_RepoError(t *testing.T) {
	repo := mocks.NewPaymentRepository(t)
	cache := mocks.NewPaymentCache(t)
	currencyClient := mocks.NewClient(t)

	logger := zap.NewNop().Sugar()

	svc := NewPaymentService(repo, cache, currencyClient, logger)

	payment := &model.Payment{
		UserID: 10,
		Amount: 100,
	}

	repo.EXPECT().
		CreatePaymentWithOutbox(payment, mock.Anything).
		Return(errors.New("db error"))

	err := svc.CreatePayment(payment)

	assert.Error(t, err)

	repo.AssertExpectations(t)
}

func TestGetPayment(t *testing.T) {
	repo := mocks.NewPaymentRepository(t)
	cache := mocks.NewPaymentCache(t)
	currencyClient := mocks.NewClient(t)

	logger := zap.NewNop().Sugar()

	svc := NewPaymentService(repo, cache, currencyClient, logger)

	expected := &model.Payment{ID: 1}

	repo.EXPECT().
		GetByID(int64(1)).
		Return(expected, nil)

	res, err := svc.GetPayment(1)

	assert.NoError(t, err)
	assert.Equal(t, expected, res)
}

func TestGetPaymentInCurrency(t *testing.T) {
	repo := mocks.NewPaymentRepository(t)
	cache := mocks.NewPaymentCache(t)
	currencyClient := mocks.NewClient(t)

	logger := zap.NewNop().Sugar()

	svc := NewPaymentService(repo, cache, currencyClient, logger)

	payment := &model.Payment{
		ID:     1,
		Amount: 100,
	}

	repo.EXPECT().
		GetByID(int64(1)).
		Return(payment, nil)

	currencyClient.EXPECT().
		GetRate("RUB", "USD").
		Return(2.0, nil)

	p, converted, err := svc.GetPaymentInCurrency(1, "USD")

	assert.NoError(t, err)
	assert.Equal(t, payment, p)
	assert.Equal(t, 200.0, converted)
}

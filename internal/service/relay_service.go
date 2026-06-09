package service

import (
	"context"
	"sync"
	"time"

	"payments-api/internal/repository"
	"payments-api/pkg/kafka"

	"go.uber.org/zap"
)

type RelayService struct {
	repo       repository.PaymentRepository
	producer   *kafka.Producer
	maxRetries int
	logger     *zap.SugaredLogger
}

func NewRelayService(
	repo repository.PaymentRepository,
	producer *kafka.Producer,
	maxRetries int,
	logger *zap.SugaredLogger,
) *RelayService {
	return &RelayService{
		repo:       repo,
		producer:   producer,
		maxRetries: maxRetries,
		logger:     logger,
	}
}

func (r *RelayService) StartWorkers(ctx context.Context, wg *sync.WaitGroup, count int) {
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			r.worker(ctx, id)
		}(i)
	}
}

func (r *RelayService) worker(ctx context.Context, id int) {
	r.logger.Infow("relay worker started", "worker_id", id)

	for {
		select {
		case <-ctx.Done():
			r.logger.Infow("relay worker stopped", "worker_id", id)
			return
		default:
		}

		events, err := r.repo.LockPendingEvents(10)
		if err != nil {
			r.logger.Errorw("failed to lock pending events", "worker_id", id, "error", err)
			if !sleepCtx(ctx, time.Second) {
				return
			}
			continue
		}

		if len(events) == 0 {
			if !sleepCtx(ctx, time.Second) {
				return
			}
			continue
		}

	}
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

package service

import (
	"math/rand"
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

func (r *RelayService) StartWorkers(count int) {
	for i := 0; i < count; i++ {
		go r.worker(i)
	}
}

func (r *RelayService) worker(id int) {
	r.logger.Infow("relay worker started", "worker_id", id)

	for {
		events, err := r.repo.LockPendingEvents(10)
		if err != nil {
			r.logger.Errorw("failed to lock pending events",
				"worker_id", id,
				"error", err,
			)
			time.Sleep(time.Second)
			continue
		}

		if len(events) == 0 {
			r.logger.Infow("no events found", "worker_id", id)
			time.Sleep(time.Second)
			continue
		}

		r.logger.Infow("events fetched",
			"worker_id", id,
			"count", len(events),
		)

		for _, event := range events {
			err := r.producer.SendRaw(event.Topic, event.Payload)

			if err != nil {
				attempts := event.Attempts + 1

				r.logger.Errorw("failed to send event",
					"worker_id", id,
					"event_id", event.ID,
					"payment_id", event.PaymentID,
					"attempt", attempts,
					"error", err,
				)

				if attempts > r.maxRetries {
					r.logger.Errorw("event marked as failed (max retries exceeded)",
						"worker_id", id,
						"event_id", event.ID,
						"payment_id", event.PaymentID,
					)

					_ = r.repo.MarkEventFailed(event.ID, event.PaymentID)
				} else {
					next := nextRetry(attempts)

					r.logger.Infow("event scheduled for retry",
						"worker_id", id,
						"event_id", event.ID,
						"next_retry", next,
						"attempt", attempts,
					)

					_ = r.repo.ScheduleRetry(event.ID, attempts, next)
				}

				continue
			}

			r.logger.Infow("event sent successfully",
				"worker_id", id,
				"event_id", event.ID,
				"payment_id", event.PaymentID,
			)

			_ = r.repo.MarkEventSent(event.ID, event.PaymentID)
		}
	}
}

func nextRetry(attempt int) time.Time {
	base := time.Second
	jitter := time.Duration(rand.Intn(1000)) * time.Millisecond
	delay := time.Duration(1<<attempt) * base

	return time.Now().Add(delay + jitter)
}

// Package storage
package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"payments-api/internal/model"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var ErrCacheMiss = errors.New("cache miss")

type PaymentCache interface {
	GetPayment(ctx context.Context, id int64) (*model.Payment, error)
	SetPayment(ctx context.Context, payment *model.Payment) error
	DeletePayment(ctx context.Context, id int64) error
	Close() error
}

func (c *redisPaymentCache) Close() error {
	return c.client.Close()
}

type redisPaymentCache struct {
	client *redis.Client
	ttl    time.Duration
	logger *zap.SugaredLogger
}

func NewRedisPaymentCache(
	addr string,
	password string,
	db int,
	ttl time.Duration,
	logger *zap.SugaredLogger,
) PaymentCache {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &redisPaymentCache{
		client: client,
		ttl:    ttl,
		logger: logger,
	}
}

func paymentKey(id int64) string {
	return fmt.Sprintf("payments:%d", id)
}

func (c *redisPaymentCache) GetPayment(ctx context.Context, id int64) (*model.Payment, error) {
	key := paymentKey(id)

	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			c.logger.Debugw("payment cache miss", "payment_id", id)
			return nil, ErrCacheMiss
		}

		c.logger.Errorw("payment cache get failed", "payment_id", id, "error", err)
		return nil, err
	}

	var payment model.Payment
	if err := json.Unmarshal(data, &payment); err != nil {
		c.logger.Errorw("payment cache unmarshal failed", "payment_id", id, "error", err)

		_ = c.client.Del(ctx, key).Err()

		return nil, err
	}

	c.logger.Debugw("payment cache hit", "payment_id", id)
	return &payment, nil
}

func (c *redisPaymentCache) SetPayment(ctx context.Context, payment *model.Payment) error {
	if payment == nil {
		return nil
	}
	data, err := json.Marshal(payment)
	if err != nil {
		return err
	}

	key := paymentKey(payment.ID)
	if err := c.client.Set(ctx, key, data, c.ttl).Err(); err != nil {
		c.logger.Errorw("payment cache set failed", "payment_id", payment.ID, "error", err)
		return err
	}

	c.logger.Debugw("payment cached", "payment_id", payment.ID, "ttl", c.ttl.String())

	return nil
}

func (c *redisPaymentCache) DeletePayment(ctx context.Context, id int64) error {
	key := paymentKey(id)

	if err := c.client.Del(ctx, key).Err(); err != nil {
		c.logger.Errorw("payment cache delete failed", "payment_id", id, "error", err)
		return err
	}

	c.logger.Debugw("payment cache deleted", "payment_id", id)

	return nil
}

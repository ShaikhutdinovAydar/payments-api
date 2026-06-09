// Package model содержит доменные модели платежей и outbox-событий.
package model

import "time"

type Payment struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Amount    float64   `json:"amount" db:"amount"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type OutboxEvent struct {
	ID          int64
	PaymentID   int64
	Topic       string
	Payload     []byte
	Status      string
	Attempts    int
	NextRetryAt time.Time
	CreatedAt   time.Time
}

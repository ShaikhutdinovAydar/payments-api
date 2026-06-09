// Package kafka
package kafka

import (
	"time"

	"github.com/IBM/sarama"
)

func NewKafkaConfig() *sarama.Config {
	cfg := sarama.NewConfig()

	cfg.Version = sarama.V2_5_0_0
	cfg.Producer.Return.Successes = true
	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Retry.Max = 3
	cfg.Producer.Retry.Backoff = 500 * time.Millisecond

	return cfg
}
